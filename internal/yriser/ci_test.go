package yriser

import (
	"bytes"
	"strings"
	"testing"
)

func TestFindingsAtOrAboveSeverity(t *testing.T) {
	issues := []ReportRow{
		{TagKey: "Critical", ResourceID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1"},
		{TagKey: "Low", ResourceID: "arn:aws:s3:::bucket"},
		{TagKey: "without tag", ResourceID: "arn:aws:ec2:us-east-1:123456789012:instance/i-2"},
	}
	rules := []TagRule{
		{Key: "Critical", Severity: "critical"},
		{Key: "Low", Severity: "low"},
		{Key: "Required", Severity: "high"},
	}
	if got := findingsAtOrAboveSeverity(issues, rules, "high"); got != 2 {
		t.Errorf("high-or-higher findings = %d, want 2", got)
	}
	if got := findingsAtOrAboveSeverity(issues, rules, "critical"); got != 2 {
		t.Errorf("critical findings = %d, want 2", got)
	}
}

func TestWriteGitHubAnnotationsEscapesFindingContent(t *testing.T) {
	var output bytes.Buffer
	assessment := Assessment{Issues: []ReportRow{{
		TagKey: "Owner", TagValue: "bad\n::warning", ResourceID: "resource%id",
		AccountID: "123456789012", Region: "us-east-1",
	}}}
	if err := writeGitHubAnnotations(&output, assessment, []TagRule{{Key: "Owner", Severity: "high"}}); err != nil {
		t.Fatal(err)
	}
	got := output.String()
	if !strings.HasPrefix(got, `::error title=Yriser high finding::Tag Owner has value bad%0A::warning on`) ||
		!strings.Contains(got, "resource%25id") || strings.Count(got, "\n") != 1 {
		t.Errorf("annotation output was not safely escaped: %q", got)
	}
}
