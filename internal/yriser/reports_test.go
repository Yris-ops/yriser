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
	config := Config{Rules: []TagRule{{Key: "Environment"}, {Key: "Date", Flexible: true}}}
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
		"Resources scanned",
		"Total tag checks",
		"Correctly tagged",
		"Value errors",
		"Other tags",
		"Resources without tags",
		"Report information",
		"Parameters used",
		"Tagging rules",
		"Unique tags",
		"Multiple-value tags",
		"Assessment identity",
		"AIDATESTUSER",
		"arn:aws:iam::123456789012:user/report-test",
		"Tag assessment details",
		"Filter findings",
		"id=\"themeToggle\"",
		"aria-pressed=\"false\"",
		"class=\"brand-logo\" src=\"data:image/png;base64,",
		"alt=\"Yriser\"",
		"Switch to dark theme",
		"localStorage.setItem(\"yriser-theme\"",
		"id=\"clearSearch\"",
		"href=\"#overview\"",
		"CSV details",
		"CSV multiple values",
		"JSON details",
		"JSON multiple values",
		"href=\"../csv/yriser-123456789012-20261203100000-us-east-1.csv\"",
		"href=\"../json/yriser-123456789012-20261203100000-us-east-1.json\"",
		"Invalid value",
		"Missing tags",
		"Assessment start time",
		"Resource ID",
		"aria-live=\"polite\"",
		"@media (max-width: 640px)",
		"Date_list:",
	} {
		if !strings.Contains(html, section) {
			t.Errorf("HTML report is missing original layout section %q", section)
		}
	}
	if tables := strings.Count(html, "<table"); tables != 2 {
		t.Errorf("HTML report has %d tables, want 2", tables)
	}
	if filepath.Base(files.JSON) != "yriser-123456789012-20261203100000-us-east-1.json" {
		t.Errorf("unexpected report file name: %s", files.JSON)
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
