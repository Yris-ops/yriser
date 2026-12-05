package yriser

import "testing"

func TestParseOptionsSupportsLegacyFlags(t *testing.T) {
	options, err := ParseOptions([]string{"-bot", "-r", "us-east-1 eu-west-1", "-p", "production", "-j"})
	if err != nil {
		t.Fatal(err)
	}
	if !options.HideBanner || !options.DisableHTML || !options.DisableJSON {
		t.Errorf("boolean options not preserved: %#v", options)
	}
	if !options.TestMode {
		t.Errorf("test mode flag was not parsed: %#v", options)
	}
	if len(options.Regions) != 2 || options.Regions[0] != "us-east-1" || options.Regions[1] != "eu-west-1" {
		t.Errorf("region list not parsed: %#v", options.Regions)
	}
	if options.Profile != "production" || options.S3Bucket != "" || options.SlackWebhook != "" {
		t.Errorf("value options not parsed: %#v", options)
	}
}

func TestParseOptionsDisablesExternalActionsInTestMode(t *testing.T) {
	for _, args := range [][]string{{"-t", "-s", "reports"}, {"-t", "-w", "https://hooks.example/abc"}} {
		if _, err := ParseOptions(args); err == nil {
			t.Errorf("expected ParseOptions(%v) to reject external actions in test mode", args)
		}
	}
}

func TestParseOptionsRequiresAllExportsDisabledWithoutCSV(t *testing.T) {
	if _, err := ParseOptions([]string{"-u"}); err == nil {
		t.Fatal("expected -u by itself to be rejected")
	}
	if _, err := ParseOptions([]string{"-u", "-o", "-j"}); err != nil {
		t.Fatalf("expected combined report suppression to be accepted: %v", err)
	}
}

func TestParseOptionsRejectsUnknownAndMissingValues(t *testing.T) {
	for _, args := range [][]string{{"-z"}, {"-p"}, {"-d"}, {"input.txt"}} {
		if _, err := ParseOptions(args); err == nil {
			t.Errorf("ParseOptions(%v) expected an error", args)
		}
	}
}

func TestParseOptionsAcceptsHistoryDatabasePath(t *testing.T) {
	options, err := ParseOptions([]string{"-d", "/tmp/yriser-history.db"})
	if err != nil {
		t.Fatal(err)
	}
	if options.HistoryDB != "/tmp/yriser-history.db" {
		t.Fatalf("HistoryDB = %q, want custom database path", options.HistoryDB)
	}
}

func TestParseOptionsAcceptsCIPolicyFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want Options
	}{
		{
			name: "findings flag",
			args: []string{"--fail-on-findings"},
			want: Options{FailOnFindings: true},
		},
		{
			name: "score separated",
			args: []string{"--min-score", "95.5"},
			want: Options{MinScore: 95.5, HasMinScore: true},
		},
		{
			name: "score equals",
			args: []string{"--min-score=80"},
			want: Options{MinScore: 80, HasMinScore: true},
		},
		{
			name: "new findings and severity",
			args: []string{"--fail-on-new-findings", "--fail-on-severity", "high"},
			want: Options{FailOnNewFindings: true, FailOnSeverity: "high"},
		},
		{
			name: "GitHub annotations",
			args: []string{"--github-annotations"},
			want: Options{GitHubAnnotations: true},
		},
		{
			name: "Config aggregator",
			args: []string{"--config-aggregator", "organization", "--config-region=us-east-1"},
			want: Options{InventorySource: "config-aggregator", ConfigAggregator: "organization", ConfigRegion: "us-east-1"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseOptions(test.args)
			if err != nil {
				t.Fatal(err)
			}
			if got.FailOnFindings != test.want.FailOnFindings || got.FailOnNewFindings != test.want.FailOnNewFindings ||
				got.FailOnSeverity != test.want.FailOnSeverity || got.MinScore != test.want.MinScore ||
				got.HasMinScore != test.want.HasMinScore || got.GitHubAnnotations != test.want.GitHubAnnotations ||
				got.InventorySource != test.want.InventorySource || got.ConfigAggregator != test.want.ConfigAggregator ||
				got.ConfigRegion != test.want.ConfigRegion {
				t.Errorf("ParseOptions(%v) = %#v, want CI policy %#v", test.args, got, test.want)
			}
		})
	}

}

func TestParseOptionsRejectsInvalidNewFeatures(t *testing.T) {
	for _, args := range [][]string{
		{"--fail-on-severity", "urgent"},
		{"--config-aggregator", "org", "--inventory-source", "tagging-api"},
		{"--inventory-source", "config-aggregator"},
		{"--config-region", "us-east-1"},
		{"-t", "--config-aggregator", "org"},
		{"--config-aggregator", "org", "--config-region="},
	} {
		if _, err := ParseOptions(args); err == nil {
			t.Errorf("ParseOptions(%v) expected an error", args)
		}
	}
}

func TestParseOptionsRejectsInvalidMinimumScore(t *testing.T) {
	for _, args := range [][]string{
		{"--min-score"},
		{"--min-score", "not-a-number"},
		{"--min-score", "-1"},
		{"--min-score=100.1"},
	} {
		if _, err := ParseOptions(args); err == nil {
			t.Errorf("ParseOptions(%v) expected an error", args)
		}
	}
}
