package yriser

import (
	"math"
	"sort"
	"time"
)

func Analyze(config Config, provider string, identity Identity, region string, resources []Resource, startedAt time.Time) Assessment {
	assessment := Assessment{
		Provider:       provider,
		AccountID:      identity.AccountID,
		UserID:         identity.UserID,
		ARN:            identity.ARN,
		Region:         region,
		StartedAt:      startedAt.UTC(),
		TotalResources: len(resources),
		TagRules:       len(config.Rules),
		CorrectTags:    1,
	}
	assessment.TotalTags = 1

	flexibleValues := make(map[string]map[string]int)
	for _, rule := range config.Rules {
		assessment.ConfiguredTagKeys = append(assessment.ConfiguredTagKeys, rule.Key)
		if rule.Flexible {
			assessment.FlexibleTagKeys = append(assessment.FlexibleTagKeys, rule.Key)
			flexibleValues[rule.Key] = make(map[string]int)
		} else {
			assessment.FixedTagKeys = append(assessment.FixedTagKeys, rule.Key)
		}
	}

	for _, resource := range resources {
		if len(resource.Tags) == 0 {
			assessment.WithoutTags++
			assessment.Issues = append(assessment.Issues, ReportRow{
				AssessmentStartTime: assessment.StartedAt.Format(time.RFC3339),
				TagKey:              "without tag",
				TagValue:            "none",
				ResourceID:          resource.ID,
				AccountID:           identity.AccountID,
				Region:              region,
			})
			continue
		}

		keys := make([]string, 0, len(resource.Tags))
		for key := range resource.Tags {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value := resource.Tags[key]
			assessment.TotalTags++
			rule, configured := findRule(config.Rules, key)
			if !configured {
				assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: key, Value: value, Valid: true})
				continue
			}
			if rule.Flexible {
				assessment.CorrectTags++
				flexibleValues[key][value]++
				assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: key, Value: value, Valid: true})
				continue
			}
			if contains(rule.AllowedValues, value) {
				assessment.CorrectTags++
				assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: key, Value: value, Valid: true})
				continue
			}
			assessment.TagErrors++
			assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: key, Value: value})
			assessment.Issues = append(assessment.Issues, ReportRow{
				AssessmentStartTime: assessment.StartedAt.Format(time.RFC3339),
				TagKey:              key,
				TagValue:            value,
				ResourceID:          resource.ID,
				AccountID:           identity.AccountID,
				Region:              region,
			})
		}
	}

	assessment.OtherTags = assessment.TotalTags - assessment.CorrectTags - assessment.TagErrors
	assessment.Score = math.Round(float64(assessment.CorrectTags)*10000/float64(assessment.TotalTags)) / 100
	for _, rule := range config.Rules {
		if !rule.Flexible {
			continue
		}
		values := flexibleValues[rule.Key]
		keys := make([]string, 0, len(values))
		for value := range values {
			keys = append(keys, value)
		}
		sort.Strings(keys)
		for _, value := range keys {
			assessment.MultiValueCounts = append(assessment.MultiValueCounts, MultiValueCount{
				Section: rule.Key + "_list:",
				Value:   value,
				Count:   values[value],
			})
		}
	}
	return assessment
}

func findRule(rules []TagRule, key string) (TagRule, bool) {
	for _, rule := range rules {
		if rule.Key == key {
			return rule, true
		}
	}
	return TagRule{}, false
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
