package yriser

import (
	"context"
	"fmt"
)

type simulatedAWSProvider struct {
	config Config
}

func newSimulatedAWSProvider(config Config) *simulatedAWSProvider {
	return &simulatedAWSProvider{config: config}
}

func (provider *simulatedAWSProvider) Name() string { return "AWS (simulation)" }

func (provider *simulatedAWSProvider) InventoryMetadata() InventoryMetadata {
	return InventoryMetadata{
		Source: "Yriser simulated AWS inventory",
		Status: "complete",
	}
}

func (provider *simulatedAWSProvider) Identity(context.Context) (Identity, error) {
	return Identity{
		AccountID: "000000000000",
		UserID:    "AIDATESTACCOUNT",
		ARN:       "arn:aws:iam::000000000000:user/yriser-test",
	}, nil
}

func (provider *simulatedAWSProvider) ListResources(_ context.Context, region string) ([]Resource, error) {
	validTags := make(map[string]string, len(provider.config.Rules)+1)
	for _, rule := range provider.config.Rules {
		if rule.Flexible {
			validTags[rule.Key] = "simulated-value"
			continue
		}
		if len(rule.AllowedValues) > 0 {
			validTags[rule.Key] = rule.AllowedValues[0]
		} else {
			validTags[rule.Key] = "simulated-value"
		}
	}

	invalidS3Tags := cloneTags(validTags)
	for _, rule := range provider.config.Rules {
		if !rule.Flexible {
			invalidS3Tags[rule.Key] = invalidTestValue(provider.config, rule.Key)
		}
	}
	if len(provider.config.Rules) == 0 {
		invalidS3Tags["UnconfiguredTestTag"] = "simulated-value"
	}
	invalidDynamoTags := cloneTags(validTags)
	for _, rule := range provider.config.Rules {
		if !rule.Flexible {
			invalidDynamoTags[rule.Key] = invalidTestValue(provider.config, rule.Key) + "_second"
		}
	}
	if len(provider.config.Rules) == 0 {
		invalidDynamoTags["UnconfiguredTestTag"] = "simulated-value-second"
	}
	flexibleTags := cloneTags(validTags)
	for _, rule := range provider.config.Rules {
		if rule.Flexible {
			flexibleTags[rule.Key] = "simulated-alternate-value"
		}
	}
	rdsTags := cloneTags(validTags)
	delete(rdsTags, "Date")
	rdsTags["Project"] = "yriser"
	resources := []Resource{
		{ID: fmt.Sprintf("arn:aws:ec2:%s:000000000000:instance/i-yriser-test-valid", region), Tags: validTags},
		{ID: "arn:aws:s3:::yriser-test-assets", Tags: invalidS3Tags},
		{ID: fmt.Sprintf("arn:aws:lambda:%s:000000000000:function:yriser-test-handler", region), Tags: flexibleTags},
		{ID: fmt.Sprintf("arn:aws:rds:%s:000000000000:db:yriser-test-db", region), Tags: rdsTags},
		{ID: fmt.Sprintf("arn:aws:dynamodb:%s:000000000000:table/yriser-test-table", region), Tags: invalidDynamoTags},
		{ID: fmt.Sprintf("arn:aws:logs:%s:000000000000:log-group:/yriser/test:*", region), Tags: map[string]string{}},
	}
	return resources, nil
}

func cloneTags(tags map[string]string) map[string]string {
	cloned := make(map[string]string, len(tags))
	for key, value := range tags {
		cloned[key] = value
	}
	return cloned
}

func invalidTestValue(config Config, key string) string {
	value := "__yriser_test_invalid_value__"
	for {
		if rule, ok := findRule(config.Rules, key); !ok || !contains(rule.AllowedValues, value) {
			return value
		}
		value += "_"
	}
}
