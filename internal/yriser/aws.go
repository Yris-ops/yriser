package yriser

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/configservice"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroupstaggingapi"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type AWSProvider struct {
	config           aws.Config
	endpoint         string
	inventorySource  string
	aggregatorName   string
	aggregatorRegion string
}

func NewAWSProvider(ctx context.Context, profile string) (*AWSProvider, error) {
	return NewAWSProviderWithInventory(ctx, profile, "tagging-api", "", "")
}

func NewAWSProviderWithInventory(ctx context.Context, profile, inventorySource, aggregatorName, aggregatorRegion string) (*AWSProvider, error) {
	options := []func(*awsconfig.LoadOptions) error{}
	if profile != "" {
		options = append(options, awsconfig.WithSharedConfigProfile(profile))
	}
	config, err := awsconfig.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return nil, fmt.Errorf("could not load AWS configuration: %w", err)
	}
	if config.Region == "" {
		config.Region = "us-east-1"
	}
	if aggregatorRegion == "" {
		aggregatorRegion = config.Region
	}
	return &AWSProvider{
		config: config, inventorySource: inventorySource,
		aggregatorName: aggregatorName, aggregatorRegion: aggregatorRegion,
	}, nil
}

func (provider *AWSProvider) Name() string { return "AWS" }

func (provider *AWSProvider) InventoryMetadata() InventoryMetadata {
	if provider.inventorySource == "config-aggregator" {
		return InventoryMetadata{
			Source: "AWS Config Aggregator " + provider.aggregatorName,
			Status: "AWS Config recorded resources",
			Limitations: []string{
				"Only supported resource types recorded by AWS Config and included in the aggregator are visible; advanced queries omit discovered resources that are not recorded.",
				"Configuration aggregator data can be delayed.",
				"Some resource types may not expose an ARN or tags in their recorded configuration.",
			},
		}
	}
	return InventoryMetadata{
		Source: "AWS Resource Groups Tagging API GetResources",
		Status: "tagged resources only",
		Limitations: []string{
			"Resources without tags and resource types not supported by GetResources may not appear in the inventory.",
		},
	}
}

func (provider *AWSProvider) Identity(ctx context.Context) (Identity, error) {
	client := sts.NewFromConfig(provider.config, func(options *sts.Options) {
		if provider.endpoint != "" {
			options.BaseEndpoint = aws.String(provider.endpoint)
		}
	})
	result, err := client.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return Identity{}, fmt.Errorf("AWS identity lookup failed: %w", err)
	}
	return Identity{
		AccountID: aws.ToString(result.Account),
		UserID:    aws.ToString(result.UserId),
		ARN:       aws.ToString(result.Arn),
	}, nil
}

func (provider *AWSProvider) ListResources(ctx context.Context, region string) ([]Resource, error) {
	if provider.inventorySource == "config-aggregator" {
		return provider.listConfigAggregatorResources(ctx, region)
	}
	client := resourcegroupstaggingapi.NewFromConfig(provider.config, func(options *resourcegroupstaggingapi.Options) {
		options.Region = region
		if provider.endpoint != "" {
			options.BaseEndpoint = aws.String(provider.endpoint)
		}
	})
	paginator := resourcegroupstaggingapi.NewGetResourcesPaginator(client, &resourcegroupstaggingapi.GetResourcesInput{
		ResourcesPerPage: aws.Int32(100),
	})
	resources := []Resource{}
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("AWS inventory in %s failed: %w", region, err)
		}
		for _, mapping := range page.ResourceTagMappingList {
			resource := Resource{ID: aws.ToString(mapping.ResourceARN), Region: region, Tags: make(map[string]string, len(mapping.Tags))}
			for _, tag := range mapping.Tags {
				resource.Tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
			}
			resources = append(resources, resource)
		}
	}
	return resources, nil
}

func (provider *AWSProvider) listConfigAggregatorResources(ctx context.Context, region string) ([]Resource, error) {
	client := configservice.NewFromConfig(provider.config, func(options *configservice.Options) {
		options.Region = provider.aggregatorRegion
		if provider.endpoint != "" {
			options.BaseEndpoint = aws.String(provider.endpoint)
		}
	})
	expression := "SELECT resourceId, resourceType, accountId, awsRegion, arn, configuration WHERE awsRegion = '" + strings.ReplaceAll(region, "'", "''") + "'"
	input := &configservice.SelectAggregateResourceConfigInput{
		ConfigurationAggregatorName: aws.String(provider.aggregatorName),
		Expression:                  aws.String(expression),
		Limit:                       100,
	}
	resources := make([]Resource, 0)
	for {
		page, err := client.SelectAggregateResourceConfig(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("AWS Config aggregator inventory in %s: %w", region, err)
		}
		for _, result := range page.Results {
			var record struct {
				ResourceID    string          `json:"resourceId"`
				ResourceType  string          `json:"resourceType"`
				AccountID     string          `json:"accountId"`
				Region        string          `json:"awsRegion"`
				ARN           string          `json:"arn"`
				Configuration json.RawMessage `json:"configuration"`
			}
			if err := json.Unmarshal([]byte(result), &record); err != nil {
				return nil, fmt.Errorf("could not decode AWS Config resource result: %w", err)
			}
			if record.ResourceID == "" || record.ResourceType == "" || record.AccountID == "" || record.Region == "" {
				return nil, fmt.Errorf("AWS Config returned a resource without its ID, type, account, or region")
			}
			if record.Region != region {
				return nil, fmt.Errorf("AWS Config returned resource %s from unexpected region %s while querying %s", record.ResourceID, record.Region, region)
			}
			tags, err := decodeConfigConfigurationTags(record.Configuration)
			if err != nil {
				return nil, fmt.Errorf("could not decode tags for AWS Config resource %s: %w", record.ResourceID, err)
			}
			resourceID := record.ARN
			if resourceID == "" {
				resourceID = record.ResourceType + "/" + record.ResourceID
			}
			resources = append(resources, Resource{
				ID:        resourceID,
				AccountID: record.AccountID, Region: record.Region,
				Service: configResourceService(record.ResourceType), Tags: tags,
			})
		}
		if aws.ToString(page.NextToken) == "" {
			break
		}
		input.NextToken = page.NextToken
	}
	return resources, nil
}

func decodeConfigConfigurationTags(raw json.RawMessage) (map[string]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return map[string]string{}, nil
	}
	var configuration string
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &configuration); err != nil {
			return nil, err
		}
		raw = json.RawMessage(configuration)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	tags, ok := fields["tags"]
	if !ok {
		tags, ok = fields["Tags"]
	}
	if !ok {
		tags, ok = fields["tagList"]
	}
	if !ok {
		return map[string]string{}, nil
	}
	return decodeConfigTags(tags)
}

func decodeConfigTags(raw json.RawMessage) (map[string]string, error) {
	tags := make(map[string]string)
	if len(raw) == 0 || string(raw) == "null" {
		return tags, nil
	}
	if err := json.Unmarshal(raw, &tags); err == nil {
		return tags, nil
	}
	var entries []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}
	for _, entry := range entries {
		tags[entry.Key] = entry.Value
	}
	return tags, nil
}

func configResourceService(resourceType string) string {
	parts := strings.Split(resourceType, "::")
	if len(parts) >= 3 {
		return strings.ToLower(parts[1])
	}
	return "unknown"
}

func (provider *AWSProvider) UploadDirectory(ctx context.Context, bucket, directory string) error {
	client := s3.NewFromConfig(provider.config, func(options *s3.Options) {
		if provider.endpoint != "" {
			options.BaseEndpoint = aws.String(provider.endpoint)
			options.UsePathStyle = true
		}
	})
	return filepath.WalkDir(directory, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		key, err := filepath.Rel(directory, path)
		if err != nil {
			file.Close()
			return err
		}
		_, putErr := client.PutObject(ctx, &s3.PutObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(strings.ReplaceAll(key, string(filepath.Separator), "/")),
			Body:   file,
		})
		closeErr := file.Close()
		if putErr != nil {
			return fmt.Errorf("could not upload %s to s3://%s: %w", key, bucket, putErr)
		}
		if closeErr != nil {
			return closeErr
		}
		return nil
	})
}
