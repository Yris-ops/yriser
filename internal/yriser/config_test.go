package yriser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseYAMLConfig(t *testing.T) {
	yamlContent := strings.Join([]string{
		"version: 1", "tags:",
		"  - key: Environment", "    description: Deployment stage", "    severity: high", "    remediation_value: production", "    allowed_values:", "      - development", "      - test", "      - production",
		"  - key: Cost-Center:Name", "    allowed_values:", "      - \"finance team\"", "      - research",
		"  - key: Date", "    flexible: true", "    remediation_value: 2026-12-04",
		"exceptions:", "  - resource_arn: arn:aws:ec2:us-east-1:123456789012:instance/i-1", "    tag_key: Environment", "    reason: Temporary migration", "    expires_on: \"2026-12-31\"", "",
	}, "\n")
	config, err := ParseYAMLConfig(strings.NewReader(yamlContent))
	if err != nil {
		t.Fatal(err)
	}
	if len(config.Rules) != 3 {
		t.Fatalf("got %d rules, want 3", len(config.Rules))
	}
	if config.Rules[0].Description != "Deployment stage" || config.Rules[0].Severity != "high" {
		t.Errorf("rule metadata was not parsed: %#v", config.Rules[0])
	}
	if config.Rules[0].RemediationValue != "production" {
		t.Errorf("remediation value = %q, want production", config.Rules[0].RemediationValue)
	}
	if got := strings.Join(config.Rules[0].AllowedValues, ","); got != "development,test,production" {
		t.Errorf("unexpected fixed values: %q", got)
	}
	if got := strings.Join(config.Rules[1].AllowedValues, ","); got != "finance team,research" {
		t.Errorf("quoted value with spaces was not preserved: %q", got)
	}
	if !config.Rules[2].Flexible || len(config.Rules[2].AllowedValues) != 0 {
		t.Errorf("flexible rule was not parsed: %#v", config.Rules[2])
	}
	if config.Rules[2].RemediationValue != "2026-12-04" {
		t.Errorf("flexible rule remediation value = %q", config.Rules[2].RemediationValue)
	}
	if len(config.Exceptions) != 1 || config.Exceptions[0] != (TagException{
		ResourceARN: "arn:aws:ec2:us-east-1:123456789012:instance/i-1",
		TagKey:      "Environment",
		Reason:      "Temporary migration",
		ExpiresOn:   "2026-12-31",
	}) {
		t.Errorf("exception was not parsed: %#v", config.Exceptions)
	}
}

func TestParseYAMLConfigRejectsInvalidRules(t *testing.T) {
	validRule := "tags:\n  - key: Environment\n    allowed_values: [production]\n"
	for name, contents := range map[string]string{
		"unsupported version":           "version: 2\n" + validRule,
		"unknown field":                 "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production]\n    unexpected: true\n",
		"missing policy":                "version: 1\ntags:\n  - key: Environment\n",
		"conflicting policy":            "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production]\n    flexible: true\n",
		"invalid severity":              "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production]\n    severity: urgent\n",
		"remediation value not allowed": "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production, staging]\n    remediation_value: development\n",
		"empty remediation value":       "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production]\n    remediation_value: '  '\n",
		"duplicate excluded service":    "version: 1\ntags:\n  - key: Date\n    flexible: true\n    excluded_services: [s3, s3]\n",
		"duplicate key":                 "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production]\n  - key: Environment\n    flexible: true\n",
		"invalid pattern":               "version: 1\ntags:\n  - key: Project\n    flexible: true\n    pattern: '['\n",
		"invalid length range":          "version: 1\ntags:\n  - key: Project\n    flexible: true\n    min_length: 10\n    max_length: 5\n",
		"invalid case":                  "version: 1\ntags:\n  - key: Project\n    flexible: true\n    case: titlecase\n",
		"fixed value violates pattern":  "version: 1\ntags:\n  - key: Project\n    allowed_values: [Invalid]\n    pattern: '^[a-z]+$'\n",
		"invalid date layout":           "version: 1\ntags:\n  - key: Date\n    flexible: true\n    date_format: nonsense\n",
		"exception unknown tag":         "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production]\nexceptions:\n  - resource_arn: arn:aws:ec2:us-east-1:123456789012:instance/i-1\n    tag_key: Owner\n    reason: Approved\n    expires_on: '2026-12-31'\n",
		"exception invalid date":        "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production]\nexceptions:\n  - resource_arn: arn:aws:ec2:us-east-1:123456789012:instance/i-1\n    tag_key: Environment\n    reason: Approved\n    expires_on: '12/31/2026'\n",
		"exception missing reason":      "version: 1\ntags:\n  - key: Environment\n    allowed_values: [production]\nexceptions:\n  - resource_arn: arn:aws:ec2:us-east-1:123456789012:instance/i-1\n    tag_key: Environment\n    expires_on: '2026-12-31'\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseYAMLConfig(strings.NewReader(contents)); err == nil {
				t.Fatal("expected invalid YAML configuration to be rejected")
			}
		})
	}
}

func TestParseYAMLConfigLoadsValueValidation(t *testing.T) {
	config, err := ParseYAMLConfig(strings.NewReader(`version: 1
tags:
  - key: Project
    flexible: true
    pattern: "^[a-z][a-z0-9-]+$"
    min_length: 3
    max_length: 20
    case: lowercase
  - key: Date
    flexible: true
    date_format: "2006-01-02"
`))
	if err != nil {
		t.Fatal(err)
	}
	if config.Rules[0].Pattern != "^[a-z][a-z0-9-]+$" || config.Rules[0].MinLength != 3 ||
		config.Rules[0].MaxLength != 20 || config.Rules[0].Case != "lowercase" ||
		config.Rules[1].DateFormat != "2006-01-02" {
		t.Errorf("value validation constraints were not parsed: %#v", config.Rules)
	}
}

func TestResolveConfigPathPrefersYAML(t *testing.T) {
	directory := t.TempDir()
	ymlPath := filepath.Join(directory, "config.yml")
	if err := os.WriteFile(ymlPath, []byte("version: 1\ntags: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path, err := ResolveConfigPath(directory)
	if err != nil || path != ymlPath {
		t.Fatalf("config.yml path = %q, err = %v", path, err)
	}

	yamlPath := filepath.Join(directory, "config.yaml")
	if err := os.WriteFile(yamlPath, []byte("version: 1\ntags: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path, err = ResolveConfigPath(directory)
	if err != nil || path != yamlPath {
		t.Fatalf("config.yaml priority path = %q, err = %v", path, err)
	}
}
