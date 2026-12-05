package yriser

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExecuteFailsOnlyOnNewFindingsAndConfiguredSeverity(t *testing.T) {
	now := func() time.Time { return time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC) }
	config := Config{Rules: []TagRule{{Key: "Environment", AllowedValues: []string{"production"}, Severity: "high"}}}
	resource := Resource{ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", Tags: map[string]string{"Environment": "staging"}}

	t.Run("new finding fails", func(t *testing.T) {
		historyPath := filepath.Join(t.TempDir(), "history.db")
		baseline := Assessment{Provider: "AWS", AccountID: "123456789012", Region: "us-east-1", StartedAt: now(), Score: 100}
		if err := SaveAssessmentHistory(context.Background(), historyPath, &baseline, config); err != nil {
			t.Fatal(err)
		}
		provider := &fakeProvider{identity: Identity{AccountID: "123456789012"}, resources: map[string][]Resource{"us-east-1": {resource}}}
		err := Execute(context.Background(), Options{Regions: []string{"us-east-1"}, HistoryDB: historyPath, FailOnNewFindings: true},
			config, provider, filepath.Join(t.TempDir(), "output"), &bytes.Buffer{}, &bytes.Buffer{}, now)
		if err == nil || !strings.Contains(err.Error(), "1 new tagging findings") {
			t.Fatalf("Execute() error = %v, want new-finding threshold error", err)
		}
	})

	t.Run("existing finding does not fail new finding gate", func(t *testing.T) {
		historyPath := filepath.Join(t.TempDir(), "history.db")
		baseline := Assessment{
			Provider: "AWS", AccountID: "123456789012", Region: "us-east-1", StartedAt: now(), Score: 0,
			Issues: []ReportRow{{ResourceID: resource.ID, TagKey: "Environment", TagValue: "staging"}},
		}
		if err := SaveAssessmentHistory(context.Background(), historyPath, &baseline, config); err != nil {
			t.Fatal(err)
		}
		provider := &fakeProvider{identity: Identity{AccountID: "123456789012"}, resources: map[string][]Resource{"us-east-1": {resource}}}
		err := Execute(context.Background(), Options{Regions: []string{"us-east-1"}, HistoryDB: historyPath, FailOnNewFindings: true},
			config, provider, filepath.Join(t.TempDir(), "output"), &bytes.Buffer{}, &bytes.Buffer{}, now)
		if err != nil {
			t.Fatalf("Execute() error = %v, want nil for a persistent finding", err)
		}
	})

	t.Run("severity threshold and annotations", func(t *testing.T) {
		provider := &fakeProvider{identity: Identity{AccountID: "123456789012"}, resources: map[string][]Resource{"us-east-1": {resource}}}
		var stderr bytes.Buffer
		err := Execute(context.Background(), Options{Regions: []string{"us-east-1"}, FailOnSeverity: "high", GitHubAnnotations: true},
			config, provider, filepath.Join(t.TempDir(), "output"), &bytes.Buffer{}, &stderr, now)
		if err == nil || !strings.Contains(err.Error(), "at or above high severity") {
			t.Fatalf("Execute() error = %v, want severity threshold error", err)
		}
		if !strings.Contains(stderr.String(), "::error title=Yriser high finding::") {
			t.Errorf("missing GitHub Actions annotation: %q", stderr.String())
		}
	})

	t.Run("severity threshold below finding severity", func(t *testing.T) {
		provider := &fakeProvider{identity: Identity{AccountID: "123456789012"}, resources: map[string][]Resource{"us-east-1": {resource}}}
		err := Execute(context.Background(), Options{Regions: []string{"us-east-1"}, FailOnSeverity: "critical"},
			config, provider, filepath.Join(t.TempDir(), "output"), &bytes.Buffer{}, &bytes.Buffer{}, now)
		if err != nil {
			t.Fatalf("Execute() error = %v, want nil when no critical findings exist", err)
		}
	})
}

func TestExecuteWritesConsolidatedReportsForMultipleScopes(t *testing.T) {
	provider := &fakeProvider{
		identity: Identity{AccountID: "123456789012"},
		resources: map[string][]Resource{"us-east-1": {
			{ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", AccountID: "123456789012", Region: "us-east-1", Tags: map[string]string{"Environment": "production"}},
			{ID: "arn:aws:ec2:eu-west-1:210987654321:instance/i-2", AccountID: "210987654321", Region: "eu-west-1", Tags: map[string]string{"Environment": "staging"}},
		}},
	}
	outputDirectory := filepath.Join(t.TempDir(), "output")
	var stdout bytes.Buffer
	err := Execute(context.Background(), Options{Regions: []string{"us-east-1"}}, Config{
		Rules: []TagRule{{Key: "Environment", AllowedValues: []string{"production"}}},
	}, provider, outputDirectory, &stdout, &bytes.Buffer{}, func() time.Time {
		return time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		filepath.Join(outputDirectory, "html", "yriser-123456789012-20261204120000-us-east-1.html"),
		filepath.Join(outputDirectory, "html", "yriser-210987654321-20261204120000-eu-west-1.html"),
		filepath.Join(outputDirectory, "html", "consolidated-20261204120000.html"),
		filepath.Join(outputDirectory, "json", "consolidated-20261204120000.json"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected report %s: %v", path, err)
		}
	}
	data, err := os.ReadFile(filepath.Join(outputDirectory, "json", "consolidated-20261204120000.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report consolidatedReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Accounts != 2 || report.Regions != 2 || report.Resources != 2 || report.Findings != 1 || report.Score == nil || *report.Score != 50 {
		t.Errorf("unexpected consolidated summary: %#v", report)
	}
	if !strings.Contains(stdout.String(), "Consolidated report:") {
		t.Error("consolidated report paths were not printed")
	}
}

func TestConsolidatedScoreUnavailableWhenAnyInventoryFails(t *testing.T) {
	directory := t.TempDir()
	_, err := WriteConsolidatedReports(directory, "run", []Assessment{
		{AccountID: "123456789012", Region: "us-east-1", Coverage: AssessmentCoverage{InventorySucceeded: true}, Score: 90},
		{AccountID: "210987654321", Region: "eu-west-1", Coverage: AssessmentCoverage{InventorySucceeded: false}, Score: 0},
	}, ReportOptions{JSON: true})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(directory, "json", "consolidated-run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report consolidatedReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Score != nil || report.Complete {
		t.Errorf("failed scope must suppress the consolidated score: %#v", report)
	}
}

func TestValueValidationConstraintsAppearInReports(t *testing.T) {
	directory := t.TempDir()
	config := Config{Rules: []TagRule{{
		Key: "Project", Flexible: true, Pattern: "[a-z]+", MinLength: 3, MaxLength: 20,
		Case: "lowercase", Severity: "high",
	}}}
	assessment := Analyze(config, "AWS", Identity{AccountID: "123456789012"}, "us-east-1", []Resource{{
		ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", Tags: map[string]string{"Project": "team"},
	}}, time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC))
	files, err := WriteReports(directory, "run", assessment, config, ReportOptions{HTML: true, JSON: true})
	if err != nil {
		t.Fatal(err)
	}
	html, err := os.ReadFile(files.HTML)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"pattern [a-z]&#43;", "3-20 characters", "lowercase"} {
		if !strings.Contains(string(html), expected) {
			t.Errorf("HTML report missing validation constraint %q", expected)
		}
	}
	summaryData, err := os.ReadFile(files.SummaryJSON)
	if err != nil {
		t.Fatal(err)
	}
	var summary assessmentSummaryJSON
	if err := json.Unmarshal(summaryData, &summary); err != nil {
		t.Fatal(err)
	}
	if len(summary.RuleCoverage) != 1 || summary.RuleCoverage[0].Pattern != "[a-z]+" ||
		summary.RuleCoverage[0].MinLength != 3 || summary.RuleCoverage[0].MaxLength != 20 ||
		summary.RuleCoverage[0].Case != "lowercase" {
		t.Errorf("JSON summary omitted value constraints: %#v", summary.RuleCoverage)
	}
}
