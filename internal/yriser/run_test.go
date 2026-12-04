package yriser

import (
	"bytes"
	"context"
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

func TestRunTestModeGeneratesReportsWithoutAWS(t *testing.T) {
	workingDirectory := t.TempDir()
	config := "## TAG KEY\nEnvironment\nDate\n## TAG VALUE\n(\"development\" \"test\" \"production\")\n()\n## END\n"
	if err := os.WriteFile(filepath.Join(workingDirectory, "config.txt"), []byte(config), 0o600); err != nil {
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
	if err := Run(context.Background(), []string{"-t", "-r", "us-east-1", "-b"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if stderr.Len() != 0 || !strings.Contains(stdout.String(), "TEST MODE: simulated AWS data; no AWS calls") || !strings.Contains(stdout.String(), "analysis: 6 resources") || strings.Contains(stdout.String(), "Resources with other tags: -") {
		t.Fatalf("test mode should identify itself and avoid errors; stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	for _, pattern := range []string{
		"output/csv/yriser-000000000000-*-us-east-1.csv",
		"output/html/yriser-000000000000-*-us-east-1.html",
		"output/json/yriser-000000000000-*-us-east-1.json",
	} {
		matches, err := filepath.Glob(pattern)
		if err != nil || len(matches) != 1 {
			t.Errorf("expected one report matching %q, got %v (err %v)", pattern, matches, err)
		}
	}
}

func TestSimulatedAWSProviderCoversMultipleServicesAndTagCases(t *testing.T) {
	config := Config{Rules: []TagRule{
		{Key: "Environment", AllowedValues: []string{"development", "test", "production"}},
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
	if assessment.TagErrors != 2 || assessment.WithoutTags != 1 || assessment.OtherTags != 1 || assessment.Score != 75 {
		t.Errorf("unexpected simulated assessment counters: %#v", assessment)
	}
	if len(assessment.MultiValueCounts) != 2 || assessment.MultiValueCounts[0] != (MultiValueCount{Section: "Date_list:", Value: "simulated-alternate-value", Count: 1}) || assessment.MultiValueCounts[1] != (MultiValueCount{Section: "Date_list:", Value: "simulated-value", Count: 4}) {
		t.Errorf("unexpected simulated flexible tag values: %#v", assessment.MultiValueCounts)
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
