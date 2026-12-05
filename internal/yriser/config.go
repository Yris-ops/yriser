package yriser

import (
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type TagRule struct {
	Key              string
	AllowedValues    []string
	RemediationValue string
	Flexible         bool
	Description      string
	Severity         string
	ExcludedServices []string
	Pattern          string
	MinLength        int
	MaxLength        int
	Case             string
	DateFormat       string
}

type Config struct {
	Rules      []TagRule
	Exceptions []TagException
}

type TagException struct {
	ResourceARN string
	TagKey      string
	Reason      string
	ExpiresOn   string
}

type yamlConfig struct {
	Version    int                `yaml:"version"`
	Tags       []yamlTagRule      `yaml:"tags"`
	Exceptions []yamlTagException `yaml:"exceptions"`
}

type yamlTagRule struct {
	Key              string   `yaml:"key"`
	AllowedValues    []string `yaml:"allowed_values"`
	RemediationValue string   `yaml:"remediation_value"`
	Flexible         bool     `yaml:"flexible"`
	Description      string   `yaml:"description"`
	Severity         string   `yaml:"severity"`
	ExcludedServices []string `yaml:"excluded_services"`
	Pattern          string   `yaml:"pattern"`
	MinLength        int      `yaml:"min_length"`
	MaxLength        int      `yaml:"max_length"`
	Case             string   `yaml:"case"`
	DateFormat       string   `yaml:"date_format"`
}

type yamlTagException struct {
	ResourceARN string `yaml:"resource_arn"`
	TagKey      string `yaml:"tag_key"`
	Reason      string `yaml:"reason"`
	ExpiresOn   string `yaml:"expires_on"`
}

func ParseYAMLConfig(reader io.Reader) (Config, error) {
	decoder := yaml.NewDecoder(reader)
	decoder.KnownFields(true)
	var document yamlConfig
	if err := decoder.Decode(&document); err != nil {
		return Config{}, fmt.Errorf("could not read config.yaml: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return Config{}, fmt.Errorf("could not read config.yaml: %w", err)
		}
		return Config{}, fmt.Errorf("config.yaml must contain exactly one document")
	}
	if document.Version != 1 {
		return Config{}, fmt.Errorf("unsupported YAML configuration version: %d (expected: 1)", document.Version)
	}
	if len(document.Tags) == 0 {
		return Config{}, fmt.Errorf("config.yaml contains no tag rules")
	}

	config := Config{Rules: make([]TagRule, 0, len(document.Tags)), Exceptions: make([]TagException, 0, len(document.Exceptions))}
	seen := make(map[string]bool, len(document.Tags))
	for index, rule := range document.Tags {
		key := strings.TrimSpace(rule.Key)
		if key == "" {
			return Config{}, fmt.Errorf("rule %d: tag key cannot be empty", index+1)
		}
		if seen[key] {
			return Config{}, fmt.Errorf("duplicate tag key: %q", key)
		}
		seen[key] = true
		if rule.Flexible && len(rule.AllowedValues) > 0 {
			return Config{}, fmt.Errorf("rule %q: choose allowed_values or flexible: true, not both", key)
		}
		if !rule.Flexible && len(rule.AllowedValues) == 0 {
			return Config{}, fmt.Errorf("rule %q: define allowed_values or flexible: true", key)
		}
		for _, value := range rule.AllowedValues {
			if strings.TrimSpace(value) == "" {
				return Config{}, fmt.Errorf("rule %q: allowed values cannot be empty", key)
			}
		}
		remediationValue := strings.TrimSpace(rule.RemediationValue)
		if rule.RemediationValue != "" && remediationValue == "" {
			return Config{}, fmt.Errorf("rule %q: remediation_value cannot be empty", key)
		}
		if remediationValue != "" && !rule.Flexible && !contains(rule.AllowedValues, remediationValue) {
			return Config{}, fmt.Errorf("rule %q: remediation_value must be one of allowed_values", key)
		}
		severity := strings.ToLower(strings.TrimSpace(rule.Severity))
		if severity == "" {
			severity = "medium"
		}
		if severity != "critical" && severity != "high" && severity != "medium" && severity != "low" {
			return Config{}, fmt.Errorf("rule %q: severity must be one of critical, high, medium or low", key)
		}
		pattern := strings.TrimSpace(rule.Pattern)
		if pattern != "" {
			if _, err := regexp.Compile("^(" + pattern + ")$"); err != nil {
				return Config{}, fmt.Errorf("rule %q: invalid pattern: %w", key, err)
			}
		}
		if rule.MinLength < 0 || rule.MaxLength < 0 || (rule.MaxLength > 0 && rule.MinLength > rule.MaxLength) {
			return Config{}, fmt.Errorf("rule %q: min_length and max_length must be non-negative and min_length cannot exceed max_length", key)
		}
		valueCase := strings.ToLower(strings.TrimSpace(rule.Case))
		if valueCase != "" && valueCase != "lowercase" && valueCase != "uppercase" {
			return Config{}, fmt.Errorf("rule %q: case must be lowercase or uppercase", key)
		}
		dateFormat := strings.TrimSpace(rule.DateFormat)
		if dateFormat != "" && !validDateLayout(dateFormat) {
			return Config{}, fmt.Errorf("rule %q: date_format must describe a complete, parseable date layout", key)
		}
		validators := TagRule{Pattern: pattern, MinLength: rule.MinLength, MaxLength: rule.MaxLength, Case: valueCase, DateFormat: dateFormat}
		for _, value := range rule.AllowedValues {
			if !tagValueMatches(validators, value) {
				return Config{}, fmt.Errorf("rule %q: allowed value %q does not satisfy its validation constraints", key, value)
			}
		}
		if remediationValue != "" && !tagValueMatches(validators, remediationValue) {
			return Config{}, fmt.Errorf("rule %q: remediation_value does not satisfy its validation constraints", key)
		}
		excludedServices := make([]string, 0, len(rule.ExcludedServices))
		seenServices := make(map[string]bool)
		for _, service := range rule.ExcludedServices {
			service = strings.ToLower(strings.TrimSpace(service))
			if service == "" {
				return Config{}, fmt.Errorf("rule %q: excluded services cannot contain empty values", key)
			}
			if seenServices[service] {
				return Config{}, fmt.Errorf("rule %q: duplicate excluded service %q", key, service)
			}
			seenServices[service] = true
			excludedServices = append(excludedServices, service)
		}
		config.Rules = append(config.Rules, TagRule{
			Key:              key,
			AllowedValues:    rule.AllowedValues,
			RemediationValue: remediationValue,
			Flexible:         rule.Flexible,
			Description:      strings.TrimSpace(rule.Description),
			Severity:         severity,
			ExcludedServices: excludedServices,
			Pattern:          pattern,
			MinLength:        rule.MinLength,
			MaxLength:        rule.MaxLength,
			Case:             valueCase,
			DateFormat:       dateFormat,
		})
	}

	seenExceptions := make(map[string]bool, len(document.Exceptions))
	for index, exception := range document.Exceptions {
		resourceARN := strings.TrimSpace(exception.ResourceARN)
		tagKey := strings.TrimSpace(exception.TagKey)
		reason := strings.TrimSpace(exception.Reason)
		expiresOn := strings.TrimSpace(exception.ExpiresOn)
		if resourceARN == "" || tagKey == "" || reason == "" || expiresOn == "" {
			return Config{}, fmt.Errorf("exception %d: resource_arn, tag_key, reason and expires_on are required", index+1)
		}
		if !strings.HasPrefix(resourceARN, "arn:") || strings.ContainsAny(resourceARN, "*?") {
			return Config{}, fmt.Errorf("exception %d: resource_arn must be an exact AWS ARN", index+1)
		}
		if !seen[tagKey] {
			return Config{}, fmt.Errorf("exception %d: tag_key %q does not match a configured tag rule", index+1, tagKey)
		}
		if _, err := time.Parse("2006-01-02", expiresOn); err != nil {
			return Config{}, fmt.Errorf("exception %d: expires_on must use YYYY-MM-DD format", index+1)
		}
		identity := resourceARN + "\x00" + tagKey
		if seenExceptions[identity] {
			return Config{}, fmt.Errorf("exception %d: duplicate exception for resource_arn %q and tag_key %q", index+1, resourceARN, tagKey)
		}
		seenExceptions[identity] = true
		config.Exceptions = append(config.Exceptions, TagException{
			ResourceARN: resourceARN,
			TagKey:      tagKey,
			Reason:      reason,
			ExpiresOn:   expiresOn,
		})
	}
	return config, nil
}

func tagValueMatches(rule TagRule, value string) bool {
	length := utf8.RuneCountInString(value)
	if rule.MinLength > 0 && length < rule.MinLength {
		return false
	}
	if rule.MaxLength > 0 && length > rule.MaxLength {
		return false
	}
	if rule.Pattern != "" {
		matched, err := regexp.MatchString("^("+rule.Pattern+")$", value)
		if err != nil || !matched {
			return false
		}

	}
	switch rule.Case {
	case "lowercase":
		if value != strings.ToLower(value) {
			return false
		}
	case "uppercase":
		if value != strings.ToUpper(value) {
			return false
		}
	}
	if rule.DateFormat != "" {
		parsed, err := time.Parse(rule.DateFormat, value)
		if err != nil || parsed.Format(rule.DateFormat) != value {
			return false
		}
	}
	return true
}

func validDateLayout(layout string) bool {
	reference := time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)
	formatted := reference.Format(layout)
	parsed, err := time.Parse(layout, formatted)
	return err == nil && parsed.Year() == reference.Year() &&
		parsed.Month() == reference.Month() && parsed.Day() == reference.Day()
}

func ResolveConfigPath(directory string) (string, error) {
	for _, name := range []string{"config.yaml", "config.yml"} {
		path := filepath.Join(directory, name)
		info, err := os.Stat(path)
		if err == nil {
			if info.IsDir() {
				return "", fmt.Errorf("%s is a directory, not a configuration file", path)
			}
			return path, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("could not inspect %s: %w", path, err)
		}
	}
	return "", fmt.Errorf("configuration file not found (expected config.yaml or config.yml)")
}

func ParseConfigFile(path string, reader io.Reader) (Config, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml":
		return ParseYAMLConfig(reader)
	default:
		return Config{}, fmt.Errorf("unsupported configuration format: %s", filepath.Ext(path))
	}
}
