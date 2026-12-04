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

	if assessment.TotalResources != 3 || assessment.TotalTags != 5 {
		t.Fatalf("unexpected resource/tag totals: resources=%d tags=%d", assessment.TotalResources, assessment.TotalTags)
	}
	if assessment.CorrectTags != 3 || assessment.TagErrors != 1 || assessment.WithoutTags != 1 || assessment.OtherTags != 1 {
		t.Fatalf("unexpected scoring counters: %#v", assessment)
	}
	if assessment.Score != 60 {
		t.Errorf("score = %v, want 60", assessment.Score)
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
	if len(assessment.Issues) != 2 || assessment.Issues[0].TagKey != "Environment" || assessment.Issues[1].TagKey != "without tag" {
		t.Errorf("unexpected issue rows: %#v", assessment.Issues)
	}
	if len(assessment.MultiValueCounts) != 1 || assessment.MultiValueCounts[0] != (MultiValueCount{Section: "Date_list:", Value: "today", Count: 1}) {
		t.Errorf("unexpected flexible tag counts: %#v", assessment.MultiValueCounts)
	}
}

func TestAnalyzeEmptyInventoryMatchesLegacyBaseline(t *testing.T) {
	assessment := Analyze(Config{Rules: []TagRule{{Key: "Environment", AllowedValues: []string{"production"}}}}, "AWS", Identity{}, "us-east-1", nil, time.Time{})
	if assessment.Score != 100 || assessment.TotalTags != 1 || assessment.CorrectTags != 1 {
		t.Errorf("empty scan should preserve the legacy baseline: %#v", assessment)
	}
}
