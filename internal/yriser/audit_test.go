package yriser

import (
	"testing"
	"time"
)

func TestAnalyzePreservesTagAssessmentAndFlexibleCounts(t *testing.T) {
	config := Config{Rules: []TagRule{
		{Key: "Environment", AllowedValues: []string{"production", "test"}},
		{Key: "Date", Flexible: true},
	}}
	resources := []Resource{
		{ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", Tags: map[string]string{"Environment": "production", "Date": "today", "Extra": "ignored"}},
		{ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-2", Tags: map[string]string{"Environment": "staging"}},
		{ID: "arn:aws:s3:::untagged", Tags: map[string]string{}},
	}
	startedAt := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	assessment := Analyze(config, "AWS", Identity{AccountID: "123456789012"}, "us-east-1", resources, startedAt)

	if assessment.TotalResources != 3 || assessment.TotalTags != 7 {
		t.Fatalf("unexpected resource/tag totals: resources=%d tags=%d", assessment.TotalResources, assessment.TotalTags)
	}
	if assessment.CorrectTags != 2 || assessment.TagErrors != 1 || assessment.MissingTags != 3 || assessment.WithoutTags != 1 || assessment.OtherTags != 1 {
		t.Fatalf("unexpected scoring counters: %#v", assessment)
	}
	if assessment.Score != 28.57 {
		t.Errorf("score = %v, want 28.57", assessment.Score)
	}
	validCheck, invalidCheck := false, false
	for _, check := range assessment.TagChecks {
		if check.Key == "Environment" && check.Value == "production" && check.Valid {
			validCheck = true
		}
		if check.Key == "Environment" && check.Value == "staging" && !check.Valid {
			invalidCheck = true
		}
	}
	if !validCheck || !invalidCheck {
		t.Errorf("CLI tag checks should include valid and invalid tag values: %#v", assessment.TagChecks)
	}
	if len(assessment.Issues) != 5 || assessment.Issues[0].TagKey != "Environment" || assessment.Issues[2].TagKey != "without tag" {
		t.Errorf("unexpected issue rows: %#v", assessment.Issues)
	}
	if len(assessment.MultiValueCounts) != 1 || assessment.MultiValueCounts[0] != (MultiValueCount{Section: "Date_list:", Value: "today", Count: 1}) {
		t.Errorf("unexpected flexible tag counts: %#v", assessment.MultiValueCounts)
	}
}

func TestAnalyzeProducesRuleAndServiceBreakdowns(t *testing.T) {
	config := Config{Rules: []TagRule{
		{Key: "Environment", AllowedValues: []string{"production"}, Severity: "high", Description: "Deployment stage"},
		{Key: "Date", Flexible: true, Severity: "low", ExcludedServices: []string{"s3"}},
	}}
	resources := []Resource{
		{ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", Tags: map[string]string{"Environment": "production", "Date": "today"}},
		{ID: "arn:aws:s3:::example", Tags: map[string]string{"Environment": "staging"}},
	}
	assessment := Analyze(config, "AWS", Identity{AccountID: "123456789012"}, "us-east-1", resources, time.Time{})
	if len(assessment.RuleSummary) != 2 {
		t.Fatalf("got %d rule summaries, want 2", len(assessment.RuleSummary))
	}
	if assessment.RuleSummary[0].Key != "Environment" || assessment.RuleSummary[0].Description != "Deployment stage" || assessment.RuleSummary[0].Severity != "high" {
		t.Errorf("unexpected rule summary: %#v", assessment.RuleSummary[0])
	}
	if len(assessment.ServiceSummary) != 2 {
		t.Fatalf("got %d service summaries, want 2", len(assessment.ServiceSummary))
	}
	s3Found := false
	for _, summary := range assessment.ServiceSummary {
		if summary.Service == "s3" {
			s3Found = true
			if summary.Violations != 1 || summary.Missing != 0 {
				t.Errorf("unexpected S3 summary: %#v", summary)
			}
		}
	}
	if !s3Found {
		t.Error("missing S3 service summary")
	}
}

func TestAnalyzeEmptyInventoryMatchesLegacyBaseline(t *testing.T) {
	assessment := Analyze(Config{Rules: []TagRule{{Key: "Environment", AllowedValues: []string{"production"}}}}, "AWS", Identity{}, "us-east-1", nil, time.Time{})
	if assessment.Score != 100 || assessment.TotalTags != 0 || assessment.CorrectTags != 0 {
		t.Errorf("empty scan should preserve the legacy baseline: %#v", assessment)
	}
}

func TestAnalyzeAppliesOnlyUnexpiredResourceTagExceptions(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	resourceARN := "arn:aws:ec2:us-east-1:123456789012:instance/i-1"
	config := Config{
		Rules: []TagRule{
			{Key: "Environment", AllowedValues: []string{"production"}},
			{Key: "Owner", Flexible: true},
			{Key: "CostCenter", Flexible: true, ExcludedServices: []string{"ec2"}},
		},
		Exceptions: []TagException{
			{ResourceARN: resourceARN, TagKey: "Environment", Reason: "Migration in progress", ExpiresOn: "2026-12-04"},
			{ResourceARN: resourceARN, TagKey: "Owner", Reason: "Expired exception", ExpiresOn: "2026-12-03"},
			{ResourceARN: "arn:aws:ec2:us-east-1:123456789012:instance/i-2", TagKey: "Owner", Reason: "Not present", ExpiresOn: "2026-12-31"},
			{ResourceARN: resourceARN, TagKey: "CostCenter", Reason: "Not applicable", ExpiresOn: "2026-12-31"},
		},
	}

	assessment := Analyze(config, "AWS", Identity{AccountID: "123456789012"}, "us-east-1", []Resource{
		{ID: resourceARN, Tags: map[string]string{"Environment": "invalid"}},
	}, now)
	if assessment.ExemptedChecks != 1 || assessment.TagErrors != 0 || assessment.MissingTags != 1 {
		t.Errorf("unexpected exception effect on metrics: %#v", assessment)
	}
	if len(assessment.Exceptions) != 4 ||
		assessment.Exceptions[0].Status != "active" || assessment.Exceptions[0].AppliedTo != 1 ||
		assessment.Exceptions[1].Status != "expired" || assessment.Exceptions[1].AppliedTo != 0 ||
		assessment.Exceptions[2].Status != "resource not discovered" ||
		assessment.Exceptions[3].Status != "not applicable" {
		t.Errorf("unexpected exception report status: %#v", assessment.Exceptions)
	}
}

func TestAnalyzeAppliesFlexibleValueConstraints(t *testing.T) {
	config := Config{Rules: []TagRule{
		{Key: "Project", Flexible: true, Pattern: "^[a-z][a-z0-9-]+$", MinLength: 3, MaxLength: 20, Case: "lowercase"},
		{Key: "Date", Flexible: true, DateFormat: "2006-01-02"},
	}}
	assessment := Analyze(config, "AWS", Identity{AccountID: "123456789012"}, "us-east-1", []Resource{
		{ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", Tags: map[string]string{
			"Project": "valid-project", "Date": "2026-12-04",
		}},
		{ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-2", Tags: map[string]string{
			"Project": "Invalid", "Date": "2026-02-31",
		}},
	}, time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC))
	if assessment.CorrectTags != 2 || assessment.TagErrors != 2 || len(assessment.Issues) != 2 {
		t.Errorf("value validation results = correct:%d errors:%d issues:%d, want 2/2/2", assessment.CorrectTags, assessment.TagErrors, len(assessment.Issues))
	}
}
