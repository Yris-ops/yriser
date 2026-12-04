package yriser

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroupstaggingapi"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type AWSProvider struct {
	config   aws.Config
	endpoint string
}

func NewAWSProvider(ctx context.Context, profile string) (*AWSProvider, error) {
	options := []func(*awsconfig.LoadOptions) error{}
	if profile != "" {
		options = append(options, awsconfig.WithSharedConfigProfile(profile))
	}
	config, err := awsconfig.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return nil, fmt.Errorf("chargement de la configuration AWS : %w", err)
	}
	if config.Region == "" {
		config.Region = "us-east-1"
	}
	return &AWSProvider{config: config}, nil
}

func (provider *AWSProvider) Name() string { return "AWS" }

func (provider *AWSProvider) Identity(ctx context.Context) (Identity, error) {
	client := sts.NewFromConfig(provider.config, func(options *sts.Options) {
		if provider.endpoint != "" {
			options.BaseEndpoint = aws.String(provider.endpoint)
		}
	})
	result, err := client.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return Identity{}, fmt.Errorf("identification AWS : %w", err)
	}
	return Identity{
		AccountID: aws.ToString(result.Account),
		UserID:    aws.ToString(result.UserId),
		ARN:       aws.ToString(result.Arn),
	}, nil
}

func (provider *AWSProvider) ListResources(ctx context.Context, region string) ([]Resource, error) {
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
			return nil, fmt.Errorf("inventaire AWS dans %s : %w", region, err)
		}
		for _, mapping := range page.ResourceTagMappingList {
			resource := Resource{ID: aws.ToString(mapping.ResourceARN), Tags: make(map[string]string, len(mapping.Tags))}
			for _, tag := range mapping.Tags {
				resource.Tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
			}
			resources = append(resources, resource)
		}
	}
	return resources, nil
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
			return fmt.Errorf("envoi de %s vers s3://%s : %w", key, bucket, putErr)
		}
		if closeErr != nil {
			return closeErr
		}
		return nil
	})
}
