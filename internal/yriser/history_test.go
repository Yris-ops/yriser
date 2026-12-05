package yriser

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestSaveAssessmentHistoryComparesRuns(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "history", "yriser.db")
	config := Config{Rules: []TagRule{{Key: "Environment", AllowedValues: []string{"production"}}}}
	first := Assessment{
		Provider: "AWS", AccountID: "123456789012", Region: "us-east-1",
		StartedAt: time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC),
		Score:     50,
		Issues: []ReportRow{
			{ResourceID: "resource-1", TagKey: "Environment", TagValue: "staging"},
			{ResourceID: "resource-2", TagKey: "Owner", TagValue: "missing"},
		},
	}
	if err := SaveAssessmentHistory(context.Background(), databasePath, &first, config); err != nil {
		t.Fatal(err)
	}
	if first.History == nil || first.History.HasPrevious {
		t.Fatalf("first run should not have a previous comparison: %#v", first.History)
	}

	second := Assessment{
		Provider: "AWS", AccountID: "123456789012", Region: "us-east-1",
		StartedAt: time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC),
		Score:     65,
		Issues: []ReportRow{
			{ResourceID: "resource-1", TagKey: "Environment", TagValue: "test"},
			{ResourceID: "resource-3", TagKey: "Cost-Center", TagValue: "missing"},
		},
	}
	if err := SaveAssessmentHistory(context.Background(), databasePath, &second, config); err != nil {
		t.Fatal(err)
	}
	want := HistoryComparison{
		HasPrevious:        true,
		PreviousAt:         first.StartedAt,
		PreviousScore:      50,
		ScoreDelta:         15,
		NewFindings:        1,
		PersistentFindings: 1,
		ResolvedFindings:   1,
		Trend: []HistoryTrendPoint{
			{At: first.StartedAt, Score: 50, Findings: 2},
			{At: second.StartedAt, Score: 65, Findings: 2},
		},
	}
	if !reflect.DeepEqual(*second.History, want) {
		t.Errorf("history comparison = %#v, want %#v", *second.History, want)
	}
}
