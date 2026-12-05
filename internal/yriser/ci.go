package yriser

import (
	"fmt"
	"io"
	"strings"
)

type inventoryGroup struct {
	identity  Identity
	region    string
	resources []Resource
}

var severityRanks = map[string]int{"low": 1, "medium": 2, "high": 3, "critical": 4}

func groupInventoryResources(resources []Resource, defaultIdentity Identity, defaultRegion string) map[string]inventoryGroup {
	groups := make(map[string]inventoryGroup)
	if len(resources) == 0 {
		key := defaultIdentity.AccountID + "\x00" + defaultRegion
		groups[key] = inventoryGroup{identity: defaultIdentity, region: defaultRegion}
		return groups
	}
	for _, resource := range resources {
		accountID := resource.AccountID
		if accountID == "" {
			accountID = defaultIdentity.AccountID
		}
		region := resource.Region
		if region == "" {
			region = defaultRegion
		}
		key := accountID + "\x00" + region
		group := groups[key]
		group.identity = defaultIdentity
		group.identity.AccountID = accountID
		group.region = region
		group.resources = append(group.resources, resource)
		groups[key] = group
	}
	return groups
}

func findingsAtOrAboveSeverity(issues []ReportRow, rules []TagRule, threshold string) int {
	thresholdRank := severityRanks[threshold]
	count := 0
	for _, issue := range issues {
		if severityRanks[findingSeverity(issue, rules)] >= thresholdRank {
			count++
		}
	}
	return count
}

func findingSeverity(issue ReportRow, rules []TagRule) string {
	if issue.TagKey != "without tag" {
		if rule, found := findRule(rules, issue.TagKey); found {
			return normalizedSeverity(rule.Severity)
		}
		return "medium"
	}
	severity := "medium"
	foundRule := false
	for _, rule := range rules {
		if !ruleAppliesToService(rule, resourceService(issue.ResourceID)) {
			continue
		}
		candidate := normalizedSeverity(rule.Severity)
		if !foundRule || severityRanks[candidate] > severityRanks[severity] {
			severity = candidate
		}
		foundRule = true
	}
	return severity
}

func normalizedSeverity(severity string) string {
	severity = strings.ToLower(strings.TrimSpace(severity))
	if severity == "" {
		return "medium"
	}
	return severity
}

func writeGitHubAnnotations(writer io.Writer, assessment Assessment, rules []TagRule) error {
	for _, issue := range assessment.Issues {
		severity := findingSeverity(issue, rules)
		annotationLevel := "warning"
		if severity == "critical" || severity == "high" {
			annotationLevel = "error"
		}
		message := fmt.Sprintf("Tag %s has value %s on %s (account %s, region %s)", issue.TagKey, issue.TagValue, issue.ResourceID, issue.AccountID, issue.Region)
		if _, err := fmt.Fprintf(writer, "::%s title=Yriser %s finding::%s\n", annotationLevel, severity, escapeWorkflowData(message)); err != nil {
			return fmt.Errorf("could not write GitHub Actions annotation: %w", err)
		}
	}
	return nil
}

func escapeWorkflowData(value string) string {
	replacer := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	return replacer.Replace(value)
}
