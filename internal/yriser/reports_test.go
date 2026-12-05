package yriser

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteReports(t *testing.T) {
	directory := t.TempDir()
	assessment := Assessment{
		Provider:        "AWS",
		AccountID:       "123456789012",
		UserID:          "AIDATESTUSER",
		ARN:             "arn:aws:iam::123456789012:user/report-test",
		Region:          "us-east-1",
		StartedAt:       time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC),
		TotalResources:  1,
		TotalTags:       10,
		TagRules:        2,
		CorrectTags:     6,
		TagErrors:       1,
		WithoutTags:     2,
		OtherTags:       1,
		Score:           50,
		FixedTagKeys:    []string{"Environment"},
		FlexibleTagKeys: []string{"Date"},
		TagChecks: []TagCheck{
			{ResourceID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1", Key: "Environment", Value: "bad, <script>"},
			{ResourceID: "arn:aws:ec2:us-east-1:123456789012:instance/i-2", Key: "Environment", Value: "production", Valid: true},
		},
		History: &HistoryComparison{
			HasPrevious:        true,
			PreviousAt:         time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
			PreviousScore:      45,
			ScoreDelta:         5,
			NewFindings:        1,
			PersistentFindings: 1,
			ResolvedFindings:   2,
		},
		Issues: []ReportRow{{
			AssessmentStartTime: "2026-12-03T10:00:00Z",
			TagKey:              "Environment",
			TagValue:            "bad, <script>",
			ResourceID:          "arn:aws:ec2:us-east-1:123456789012:instance/i-1",
			AccountID:           "123456789012",
			Region:              "us-east-1",
		}, {
			AssessmentStartTime: "2026-12-03T10:00:00Z",
			TagKey:              "without tag",
			TagValue:            "none",
			ResourceID:          "arn:aws:ec2:us-east-1:123456789012:instance/i-2",
			AccountID:           "123456789012",
			Region:              "us-east-1",
		}},
		MultiValueCounts: []MultiValueCount{{Section: "Date_list:", Value: "today", Count: 2}},
	}
	config := Config{Rules: []TagRule{{Key: "Environment", AllowedValues: []string{"production"}, RemediationValue: "production", Severity: "high"}, {Key: "Date", Flexible: true}}}
	files, err := WriteReports(directory, "20261203100000", assessment, config, ReportOptions{CSV: true, HTML: true, JSON: true})
	if err != nil {
		t.Fatal(err)
	}

	csvFile, err := os.Open(files.CSV)
	if err != nil {
		t.Fatal(err)
	}
	csvRows, err := csv.NewReader(csvFile).ReadAll()
	csvFile.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(csvRows) != 2 || len(csvRows[0]) != 6 || csvRows[0][2] != "bad, <script>" {
		t.Errorf("unexpected detail CSV: %#v", csvRows)
	}

	multiFile, err := os.Open(files.MultiCSV)
	if err != nil {
		t.Fatal(err)
	}
	multiCSVReader := csv.NewReader(multiFile)
	multiCSVReader.FieldsPerRecord = -1
	multiRows, err := multiCSVReader.ReadAll()
	multiFile.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(multiRows) != 2 || multiRows[0][0] != "Date_list:" || multiRows[1][0] != "today" || multiRows[1][1] != "2" {
		t.Errorf("unexpected multi-value CSV: %#v", multiRows)
	}

	jsonData, err := os.ReadFile(files.JSON)
	if err != nil {
		t.Fatal(err)
	}
	var jsonRows []ReportRow
	if err := json.Unmarshal(jsonData, &jsonRows); err != nil {
		t.Fatal(err)
	}
	if len(jsonRows) != 2 || jsonRows[0].TagValue != "bad, <script>" {
		t.Errorf("unexpected detail JSON: %#v", jsonRows)
	}

	multiJSONData, err := os.ReadFile(files.MultiJSON)
	if err != nil {
		t.Fatal(err)
	}
	var multiJSONRows []multiJSONRow
	if err := json.Unmarshal(multiJSONData, &multiJSONRows); err != nil {
		t.Fatal(err)
	}
	if len(multiJSONRows) != 2 || multiJSONRows[0].Number != nil || multiJSONRows[1].Number == nil || *multiJSONRows[1].Number != 2 {
		t.Errorf("unexpected multi-value JSON: %#v", multiJSONRows)
	}
	summaryData, err := os.ReadFile(files.SummaryJSON)
	if err != nil {
		t.Fatal(err)
	}
	var summary assessmentSummaryJSON
	if err := json.Unmarshal(summaryData, &summary); err != nil {
		t.Fatal(err)
	}
	if summary.SchemaVersion != 1 || summary.Assessment.AccountID != "123456789012" || summary.Coverage.Status != "complete" || summary.Metrics.Score == nil || *summary.Metrics.Score != 50 {
		t.Errorf("unexpected versioned assessment summary: %#v", summary)
	}

	htmlData, err := os.ReadFile(files.HTML)
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	if !strings.Contains(html, "bad, &lt;script&gt;") || strings.Contains(html, "bad, <script>") {
		t.Error("HTML report did not escape untrusted tag values")
	}
	for _, section := range []string{
		"Tag assessment report",
		"Yriser score",
		"How the Yriser score is calculated",
		"compliant configured tag checks",
		"Resources scanned",
		"grid-template-columns: repeat(4, minmax(0, 1fr))",
		"min-height: 68px",
		"align-items: center",
		"Total tag checks",
		"Correctly tagged",
		"Findings and correctly tagged resources",
		"<option value=\"finding\" selected>Findings only</option>",
		"<option value=\"compliant\">Correctly tagged</option>",
		"data-type=\"compliant\"",
		">Correctly tagged</span>",
		"row.dataset.type !== \"compliant\"",
		"No assessment results match these filters.",
		"Value errors",
		"Other tags",
		"Missing required tags",
		"Resources without tags",
		"Executive summary",
		"Tag rule coverage",
		"Compliance by AWS service",
		"Remediation plan",
		"Replace invalid Environment values",
		"Use only these allowed values: production.",
		"View remediation steps and AWS CLI commands",
		"The configured remediation_value is selected by default.",
		"Tag value for this resource",
		"<option value=\"production\" selected>production</option>",
		"aws resourcegroupstaggingapi tag-resources",
		"--resource-arn-list &#39;arn:aws:ec2:us-east-1:123456789012:instance/i-1&#39;",
		"--tags &#39;{&#34;Environment&#34;:&#34;production&#34;}&#39;",
		"--region &#39;us-east-1&#39;",
		"data-copy-target=\"remediation-command-1-1\"",
		"Copy command",
		"Command copied to clipboard.",
		"Copy failed. Select the command and copy it manually.",
		"Choose an allowed value...",
		"__YRISER_TAGS_ARGUMENT__",
		"updateRemediationCommand",
		"copyButton.disabled = value.trim() === \"\"",
		"white-space: pre-wrap",
		"Verify:</strong> rerun the assessment and confirm that Environment has no findings",
		"These commands modify AWS resource tags; they are examples only and are never run by Yriser.",
		"Comparison with previous assessment",
		"Resolved findings",
		"Download filtered CSV",
		"Download filtered JSON",
		"id=\"typeFilter\"",
		"id=\"tagFilter\"",
		"id=\"serviceFilter\"",
		"data-sort-index=\"4\"",
		"Severity",
		"Report information",
		"Parameters used",
		"Tagging rules",
		"Unique tags",
		"Multiple-value tags",
		"Assessment identity",
		"AIDATESTUSER",
		"arn:aws:iam::123456789012:user/report-test",
		"Tag assessment details",
		"Filter tag checks",
		"id=\"themeToggle\"",
		"aria-pressed=\"false\"",
		"class=\"brand-logo\" src=\"data:image/png;base64,",
		"alt=\"Yriser\"",
		"Switch to dark theme",
		"localStorage.setItem(\"yriser-theme\"",
		"id=\"clearSearch\"",
		"href=\"#overview\"",
		"class=\"menu-group\"",
		"<summary>Jump to section</summary>",
		"<summary>Downloads <span class=\"menu-count\">5</span></summary>",
		"aria-label=\"Report sections\"",
		"aria-label=\"Download report exports\"",
		"document.addEventListener(\"click\", function (event)",
		"target.closest(\"a\")",
		"document.addEventListener(\"keydown\", function (event)",
		"event.key !== \"Escape\"",
		"id=\"issuePagination\"",
		"const pageSize = 25",
		"Page \" + currentPage + \" of \" + pageCount",
		"filteredRows.map(function (row)",
		"Exports include all matching rows.",
		"CSV details",
		"CSV multiple values",
		"JSON details",
		"JSON multiple values",
		"href=\"../csv/yriser-123456789012-20261203100000-us-east-1.csv\"",
		"href=\"../json/yriser-123456789012-20261203100000-us-east-1.json\"",
		"Invalid value",
		"Untagged resource",
		"Assessment time",
		"Resource ID",
		"aria-live=\"polite\"",
		"@media (max-width: 640px)",
		"Date_list:",
	} {
		if !strings.Contains(html, section) {
			t.Errorf("HTML report is missing original layout section %q", section)
		}
	}
	if tables := strings.Count(html, "<table"); tables != 4 {
		t.Errorf("HTML report has %d tables, want 4", tables)
	}
	if filepath.Base(files.JSON) != "yriser-123456789012-20261203100000-us-east-1.json" {
		t.Errorf("unexpected report file name: %s", files.JSON)
	}
}

func TestAWSTagResourceCommandQuotesArgumentsAndRequiresARN(t *testing.T) {
	command, ok := awsTagResourceCommand(
		"arn:aws:ec2:us-east-1:123456789012:instance/i-1'; echo unexpected",
		"us-east-1",
		"Owner'$(echo unexpected)",
		"REPLACE_WITH_MEANINGFUL_VALUE",
	)
	if !ok {
		t.Fatal("expected an AWS ARN to produce a command")
	}
	want := `aws resourcegroupstaggingapi tag-resources \
  --resource-arn-list 'arn:aws:ec2:us-east-1:123456789012:instance/i-1'"'"'; echo unexpected' \
  --tags '{"Owner'"'"'$(echo unexpected)":"REPLACE_WITH_MEANINGFUL_VALUE"}' \
  --region 'us-east-1'`
	if command != want {
		t.Errorf("command arguments were not safely quoted: %s", command)
	}
	if _, ok := awsTagResourceCommand("resource-without-arn", "us-east-1", "Owner", "team"); ok {
		t.Error("expected a non-ARN resource identifier to be rejected")
	}
}

func TestFlexibleRemediationRequiresResourceSpecificValue(t *testing.T) {
	files, err := WriteReports(t.TempDir(), "20261203100000", Assessment{
		AccountID: "123456789012",
		Region:    "us-east-1",
		Issues: []ReportRow{{
			TagKey: "Owner", TagValue: "missing",
			ResourceID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1",
		}},
	}, Config{Rules: []TagRule{{Key: "Owner", Flexible: true}}}, ReportOptions{HTML: true})
	if err != nil {
		t.Fatal(err)
	}
	htmlData, err := os.ReadFile(files.HTML)
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, expected := range []string{
		`<input class="remediation-value"`,
		`placeholder="Enter the correct value for this resource"`,
		`<button class="copy-command" type="button" data-copy-target="remediation-command-1-1" disabled>`,
		`REPLACE_WITH_MEANINGFUL_VALUE`,
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("flexible remediation command is missing %q", expected)
		}
	}
}

func TestRemediationPlanIncludesEveryFindingRuleInPriorityOrder(t *testing.T) {
	directory := t.TempDir()
	rules := []TagRule{
		{Key: "LowTag", AllowedValues: []string{"ok"}, Severity: "low"},
		{Key: "MediumTag", AllowedValues: []string{"ok"}, Severity: "medium"},
		{Key: "HighTag", AllowedValues: []string{"ok"}, Severity: "high"},
		{Key: "CriticalTag", AllowedValues: []string{"ok"}, Severity: "critical"},
	}
	assessment := Assessment{
		AccountID: "123456789012",
		Region:    "us-east-1",
		Issues: []ReportRow{
			{TagKey: "LowTag", TagValue: "bad", ResourceID: "arn:aws:ec2:us-east-1:123456789012:instance/i-1"},
			{TagKey: "MediumTag", TagValue: "bad", ResourceID: "arn:aws:ec2:us-east-1:123456789012:instance/i-2"},
			{TagKey: "HighTag", TagValue: "bad", ResourceID: "arn:aws:s3:::bucket"},
			{TagKey: "CriticalTag", TagValue: "missing", ResourceID: "arn:aws:rds:us-east-1:123456789012:db:database"},
		},
		TagChecks: []TagCheck{
			{Key: "LowTag", Valid: false},
			{Key: "MediumTag", Valid: false},
			{Key: "HighTag", Valid: false},
		},
	}
	files, err := WriteReports(directory, "20261203100000", assessment, Config{Rules: rules}, ReportOptions{HTML: true})
	if err != nil {
		t.Fatal(err)
	}
	htmlData, err := os.ReadFile(files.HTML)
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	planStart := strings.Index(html, `id="remediationPlan"`)
	if planStart < 0 {
		t.Fatal("HTML report is missing the remediation plan")
	}
	plan := html[planStart:]
	if count := strings.Count(plan, `class="remediation-item"`); count != len(rules) {
		t.Fatalf("remediation plan contains %d actions, want all %d finding rules", count, len(rules))
	}
	previousPosition := -1
	for _, key := range []string{"CriticalTag", "HighTag", "MediumTag", "LowTag"} {
		position := strings.Index(plan, "<span>"+key+"</span>")
		if position < 0 {
			t.Errorf("remediation plan is missing action for %s", key)
			continue
		}
		if position <= previousPosition {
			t.Errorf("%s is not ordered by severity", key)
		}
		previousPosition = position
	}
}

func TestHTMLOnlyOmitsUnavailableExportLinks(t *testing.T) {
	assessment := Assessment{AccountID: "123456789012", Region: "us-east-1", StartedAt: time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)}
	files, err := WriteReports(t.TempDir(), "20261203100000", assessment, Config{}, ReportOptions{HTML: true})
	if err != nil {
		t.Fatal(err)
	}
	htmlData, err := os.ReadFile(files.HTML)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(htmlData), "href=\"../csv/") || strings.Contains(string(htmlData), "href=\"../json/") {
		t.Error("HTML-only report should not link to exports that were not generated")
	}
}
