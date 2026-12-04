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
	for _, args := range [][]string{{"-z"}, {"-p"}, {"input.txt"}} {
		if _, err := ParseOptions(args); err == nil {
			t.Errorf("ParseOptions(%v) expected an error", args)
		}
	}
}
