package yriser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeProvider struct {
	identity  Identity
	resources map[string][]Resource
	listError error
	regions   []string
}

func (provider *fakeProvider) Name() string { return "AWS" }

func (provider *fakeProvider) Identity(context.Context) (Identity, error) {
	return provider.identity, nil
}

func (provider *fakeProvider) ListResources(_ context.Context, region string) ([]Resource, error) {
	provider.regions = append(provider.regions, region)
	return provider.resources[region], provider.listError
}

func TestExecuteUsesProviderAndWritesReports(t *testing.T) {
	provider := &fakeProvider{
		identity: Identity{AccountID: "123456789012", UserID: "AIDATEST", ARN: "arn:aws:iam::123456789012:user/test"},
		resources: map[string][]Resource{
			"us-east-1": {{ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", Tags: map[string]string{"Environment": "production", "Date": "today"}}},
		},
	}

	var stdout, stderr bytes.Buffer
	now := func() time.Time { return time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC) }
	outputDirectory := filepath.Join(t.TempDir(), "output")
	err := Execute(context.Background(), Options{Regions: []string{"us-east-1"}}, Config{Rules: []TagRule{
		{Key: "Environment", AllowedValues: []string{"production"}},
		{Key: "Date", Flexible: true},
	}}, provider, outputDirectory, &stdout, &stderr, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(provider.regions) != 1 || provider.regions[0] != "us-east-1" {
		t.Errorf("unexpected provider regions: %#v", provider.regions)
	}
	if stderr.Len() != 0 || !strings.Contains(stdout.String(), "Yris score: 100.00%") || !strings.Contains(stdout.String(), "OK    | TAG  Date today") || !strings.Contains(stdout.String(), "Environment -> 0") || !strings.Contains(stdout.String(), "Date:") {
		t.Errorf("unexpected command output; stderr=%q stdout=%q", stderr.String(), stdout.String())
	}
	for _, path := range []string{
		filepath.Join(outputDirectory, "csv", "yriser-123456789012-20261203100000-us-east-1.csv"),
		filepath.Join(outputDirectory, "csv", "mul-yriser-123456789012-20261203100000-us-east-1.csv"),
		filepath.Join(outputDirectory, "html", "yriser-123456789012-20261203100000-us-east-1.html"),
		filepath.Join(outputDirectory, "json", "yriser-123456789012-20261203100000-us-east-1.json"),
		filepath.Join(outputDirectory, "json", "mul-yriser-123456789012-20261203100000-us-east-1.json"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected report %s: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(outputDirectory, "txt")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("temporary text output directory should be removed, got err=%v", err)
	}
}

func TestExecuteFailsCIThresholdsAfterWritingReports(t *testing.T) {
	tests := []struct {
		name        string
		options     Options
		wantMessage string
	}{
		{name: "findings", options: Options{Regions: []string{"us-east-1"}, FailOnFindings: true}, wantMessage: "found 1 tagging findings"},
		{name: "minimum score", options: Options{Regions: []string{"us-east-1"}, HasMinScore: true, MinScore: 90}, wantMessage: "score 0.00 is below minimum 90.00"},
		{name: "threshold met", options: Options{Regions: []string{"us-east-1"}, HasMinScore: true, MinScore: 0}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			provider := &fakeProvider{
				identity: Identity{AccountID: "123456789012"},
				resources: map[string][]Resource{
					"us-east-1": {{ID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", Tags: map[string]string{"Environment": "invalid"}}},
				},
			}
			var stdout, stderr bytes.Buffer
			outputDirectory := filepath.Join(t.TempDir(), "output")
			err := Execute(context.Background(), test.options, Config{Rules: []TagRule{{Key: "Environment", AllowedValues: []string{"production"}}}}, provider, outputDirectory, &stdout, &stderr, time.Now)
			if test.wantMessage == "" {
				if err != nil {
					t.Fatalf("Execute() error = %v, want nil", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantMessage) {
				t.Fatalf("Execute() error = %v, want message containing %q", err, test.wantMessage)
			}
			reports, globErr := filepath.Glob(filepath.Join(outputDirectory, "html", "*.html"))
			if globErr != nil || len(reports) != 1 {
				t.Errorf("expected report despite threshold result, got reports=%v err=%v", reports, globErr)
			}
		})
	}
}

func TestExecuteMarksFailedInventoryAndDoesNotSaveItAsHistory(t *testing.T) {
	provider := &fakeProvider{
		identity:  Identity{AccountID: "123456789012"},
		listError: errors.New("access denied"),
	}
	outputDirectory := filepath.Join(t.TempDir(), "output")
	historyPath := filepath.Join(t.TempDir(), "history.db")
	var stdout, stderr bytes.Buffer
	err := Execute(
		context.Background(),
		Options{Regions: []string{"us-east-1"}, HistoryDB: historyPath},
		Config{
			Rules:      []TagRule{{Key: "Environment", AllowedValues: []string{"production"}}},
			Exceptions: []TagException{{ResourceARN: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", TagKey: "Environment", Reason: "Temporary exception", ExpiresOn: "2026-12-31"}},
		},
		provider, outputDirectory, &stdout, &stderr, time.Now,
	)
	if err == nil || !strings.Contains(err.Error(), "access denied") {
		t.Fatalf("Execute() error = %v, want inventory failure", err)
	}
	reports, globErr := filepath.Glob(filepath.Join(outputDirectory, "html", "*.html"))
	if globErr != nil || len(reports) != 1 {
		t.Fatalf("expected failed coverage report, reports=%v err=%v", reports, globErr)
	}
	html, readErr := os.ReadFile(reports[0])
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !strings.Contains(string(html), "Inventory failed") || !strings.Contains(string(html), "N/A") ||
		!strings.Contains(string(html), "Assessment incomplete") ||
		!strings.Contains(string(html), "Not assessed") ||
		!strings.Contains(string(html), "not evaluated") ||
		strings.Contains(string(html), "resource not discovered") {
		t.Errorf("failed inventory report should identify missing score and coverage failure: %s", html)
	}
	summaryFiles, globErr := filepath.Glob(filepath.Join(outputDirectory, "json", "summary-*.json"))
	if globErr != nil || len(summaryFiles) != 1 {
		t.Fatalf("expected versioned JSON summary, files=%v err=%v", summaryFiles, globErr)
	}
	summaryData, readErr := os.ReadFile(summaryFiles[0])
	if readErr != nil {
		t.Fatal(readErr)
	}
	var summary assessmentSummaryJSON
	if err := json.Unmarshal(summaryData, &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Metrics.Score != nil || len(summary.RuleCoverage) != 1 || summary.RuleCoverage[0].Score != nil ||
		len(summary.Exceptions) != 1 || summary.Exceptions[0].Status != "not evaluated" {
		t.Errorf("failed inventory must not imply scores or exception discovery: %#v", summary)
	}
	if _, statErr := os.Stat(historyPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("failed inventory should not be stored in history, stat err=%v", statErr)
	}
}

func TestRunHelpAndVersionDoNotRequireAWS(t *testing.T) {
	if Version != "1.0.0-Hurricane" {
		t.Fatalf("Version = %q, want 1.0.0-Hurricane", Version)
	}
	for _, test := range []struct {
		args []string
		want string
	}{
		{args: []string{"-h"}, want: "show general help"},
		{args: []string{"-a"}, want: "AWS command line options"},
		{args: []string{"-v"}, want: Version},
	} {
		var stdout, stderr bytes.Buffer
		if err := Run(context.Background(), test.args, &stdout, &stderr); err != nil {
			t.Fatalf("Run(%v): %v", test.args, err)
		}
		if !strings.Contains(stdout.String(), test.want) || stderr.Len() != 0 {
			t.Errorf("Run(%v) output = %q, stderr = %q", test.args, stdout.String(), stderr.String())
		}
	}
}

func TestRunShowsYAMLConfig(t *testing.T) {
	workingDirectory := t.TempDir()
	yamlConfig := "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production]\n"
	if err := os.WriteFile(filepath.Join(workingDirectory, "config.yaml"), []byte(yamlConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	originalDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workingDirectory); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalDirectory); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	var stdout, stderr bytes.Buffer
	if err := Run(context.Background(), []string{"-c"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != yamlConfig || stderr.Len() != 0 {
		t.Errorf("-c should display config.yaml; stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestRunTestModeGeneratesReportsWithoutAWS(t *testing.T) {
	workingDirectory := t.TempDir()
	config := "version: 1\ntags:\n  - key: Environment\n    allowed_values: [development, test, staging, production]\n  - key: Owner\n    flexible: true\n  - key: Cost-Center\n    allowed_values: [engineering, finance, operations]\n  - key: Date\n    flexible: true\n"
	if err := os.WriteFile(filepath.Join(workingDirectory, "config.yaml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	originalDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workingDirectory); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalDirectory); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	var stdout, stderr bytes.Buffer
	historyPath := filepath.Join(workingDirectory, "history.db")
	if err := Run(context.Background(), []string{"-t", "-r", "us-east-1", "-b", "-d", historyPath}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if stderr.Len() != 0 || !strings.Contains(stdout.String(), "TEST MODE: simulated AWS data; no AWS calls") || !strings.Contains(stdout.String(), "analysis: 6 resources") || strings.Contains(stdout.String(), "Resources with other tags: -") {
		t.Fatalf("test mode should identify itself and avoid errors; stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	reports := map[string][]string{}
	for _, pattern := range []string{
		"output/csv/yriser-000000000000-*-us-east-1.csv",
		"output/html/yriser-000000000000-*-us-east-1.html",
		"output/json/yriser-000000000000-*-us-east-1.json",
	} {
		matches, err := filepath.Glob(pattern)
		if err != nil || len(matches) != 1 {
			t.Errorf("expected one report matching %q, got %v (err %v)", pattern, matches, err)
		}
		reports[pattern] = matches
	}

	for _, htmlPath := range reports["output/html/yriser-000000000000-*-us-east-1.html"] {
		htmlReport, err := os.ReadFile(htmlPath)
		if err != nil {
			t.Fatal(err)
		}
		content := string(htmlReport)
		for _, expected := range []string{"<style>", "<script>", "Owner", "Cost-Center", "Date", "Tagging rules", "typeFilter", "tagFilter", "serviceFilter", "Download filtered CSV", "Download filtered JSON", "sort-button", "first stored assessment"} {
			if !strings.Contains(content, expected) {
				t.Errorf("HTML report is missing %q", expected)
			}
		}
	}
	if _, err := os.Stat(historyPath); err != nil {
		t.Errorf("expected SQLite history database at %s: %v", historyPath, err)
	}
}

func TestSimulatedAWSProviderCoversMultipleServicesAndTagCases(t *testing.T) {
	config := Config{Rules: []TagRule{
		{Key: "Environment", AllowedValues: []string{"development", "test", "staging", "production"}},
		{Key: "Owner", Flexible: true},
		{Key: "Cost-Center", AllowedValues: []string{"engineering", "finance", "operations"}},
		{Key: "Date", Flexible: true},
	}}
	provider := newSimulatedAWSProvider(config)
	resources, err := provider.ListResources(context.Background(), "us-east-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(resources) != 6 {
		t.Fatalf("got %d simulated resources, want 6", len(resources))
	}
	for _, service := range []string{"ec2", "s3", "lambda", "rds", "dynamodb", "logs"} {
		found := false
		for _, resource := range resources {
			if strings.Contains(resource.ID, "arn:aws:"+service+":") || (service == "s3" && strings.HasPrefix(resource.ID, "arn:aws:s3:::")) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("simulation is missing an AWS %s resource", service)
		}
	}

	assessment := Analyze(config, provider.Name(), Identity{AccountID: "000000000000"}, "us-east-1", resources, time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC))
	if assessment.TagErrors != 4 || assessment.MissingTags != 5 || assessment.WithoutTags != 1 || assessment.OtherTags != 1 || assessment.Score != 60 {
		t.Errorf("unexpected simulated assessment counters: %#v", assessment)
	}
	if len(assessment.FixedTagKeys) != 2 || assessment.FixedTagKeys[0] != "Environment" || assessment.FixedTagKeys[1] != "Cost-Center" {
		t.Errorf("unexpected simulated fixed tag rules: %#v", assessment.FixedTagKeys)
	}
	if len(assessment.FlexibleTagKeys) != 2 || assessment.FlexibleTagKeys[0] != "Owner" || assessment.FlexibleTagKeys[1] != "Date" {
		t.Errorf("unexpected simulated flexible tag rules: %#v", assessment.FlexibleTagKeys)
	}
	if len(assessment.MultiValueCounts) != 4 {
		t.Errorf("unexpected simulated flexible tag values: %#v", assessment.MultiValueCounts)
	}
	for _, expected := range []MultiValueCount{
		{Section: "Owner_list:", Value: "simulated-alternate-value", Count: 1},
		{Section: "Owner_list:", Value: "simulated-value", Count: 4},
		{Section: "Date_list:", Value: "simulated-alternate-value", Count: 1},
		{Section: "Date_list:", Value: "simulated-value", Count: 3},
	} {
		found := false
		for _, actual := range assessment.MultiValueCounts {
			if actual == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing flexible value count %#v in %#v", expected, assessment.MultiValueCounts)
		}
	}
}

func TestExecuteContinuesAfterRegionalInventoryError(t *testing.T) {
	provider := &fakeProvider{identity: Identity{AccountID: "123456789012"}, listError: errors.New("region unavailable")}
	var stdout, stderr bytes.Buffer
	now := func() time.Time { return time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC) }
	outputDirectory := filepath.Join(t.TempDir(), "output")
	err := Execute(context.Background(), Options{Regions: []string{"eu-west-1", "us-east-1"}}, Config{Rules: []TagRule{{Key: "Environment"}}}, provider, outputDirectory, &stdout, &stderr, now)
	if err == nil || !strings.Contains(stderr.String(), "region unavailable") {
		t.Fatalf("regional failures should be reported after continuing, err=%v stderr=%q", err, stderr.String())
	}
	if len(provider.regions) != 2 {
		t.Errorf("expected both regions to be attempted, got %#v", provider.regions)
	}
	for _, region := range provider.regions {
		path := filepath.Join(outputDirectory, "html", "yriser-123456789012-20261203100000-"+region+".html")
		if _, statErr := os.Stat(path); statErr != nil {
			t.Errorf("expected an empty-scan report for failed region %s: %v", region, statErr)
		}
	}
}
