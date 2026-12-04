package yriser

import (
	"strings"
	"testing"
)

func TestParseConfig(t *testing.T) {
	config, err := ParseConfig(strings.NewReader(`## TAG KEY
Environment
Cost-Center:Name
Date
## TAG VALUE
("development" "test" "production")
("finance team" "research")
()
## END
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(config.Rules) != 3 {
		t.Fatalf("got %d rules, want 3", len(config.Rules))
	}
	if got := strings.Join(config.Rules[0].AllowedValues, ","); got != "development,test,production" {
		t.Errorf("unexpected fixed values: %q", got)
	}
	if got := strings.Join(config.Rules[1].AllowedValues, ","); got != "finance team,research" {
		t.Errorf("quoted value with spaces was not preserved: %q", got)
	}
	if !config.Rules[2].Flexible || len(config.Rules[2].AllowedValues) != 0 {
		t.Errorf("empty value list should mean a flexible required tag: %#v", config.Rules[2])
	}
}

func TestParseConfigRejectsMismatchedKeysAndValues(t *testing.T) {
	_, err := ParseConfig(strings.NewReader("## TAG KEY\nEnvironment\n## TAG VALUE\n()\nOther\n## END\n"))
	if err == nil {
		t.Fatal("expected an error for mismatched keys and values")
	}
}
