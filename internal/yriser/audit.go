package yriser

import (
	"math"
	"sort"
	"strings"
	"time"
)

func Analyze(config Config, provider string, identity Identity, region string, resources []Resource, startedAt time.Time) Assessment {
	assessment := Assessment{
		Provider:       provider,
		AccountID:      identity.AccountID,
		UserID:         identity.UserID,
		ARN:            identity.ARN,
		Region:         region,
		StartedAt:      startedAt.UTC(),
		TotalResources: len(resources),
		TagRules:       len(config.Rules),
		Coverage: AssessmentCoverage{
			Status:             "complete",
			InventorySucceeded: true,
			ResourcesReturned:  len(resources),
			ResourcesEvaluated: len(resources),
		},
	}

	flexibleValues := make(map[string]map[string]int)
	ruleBreakdown := make(map[string]*RuleAssessmentSummary)
	for _, rule := range config.Rules {
		assessment.ConfiguredTagKeys = append(assessment.ConfiguredTagKeys, rule.Key)
		if rule.Flexible {
			assessment.FlexibleTagKeys = append(assessment.FlexibleTagKeys, rule.Key)
			flexibleValues[rule.Key] = make(map[string]int)
		} else {
			assessment.FixedTagKeys = append(assessment.FixedTagKeys, rule.Key)
		}
		policy := "Fixed values"
		if rule.Flexible {
			policy = "Flexible values"
		}
		severity := rule.Severity
		if severity == "" {
			severity = "medium"
		}
		ruleBreakdown[rule.Key] = &RuleAssessmentSummary{
			Key:           rule.Key,
			Description:   rule.Description,
			Severity:      severity,
			Policy:        policy,
			AllowedValues: append([]string(nil), rule.AllowedValues...),
			Pattern:       rule.Pattern,
			MinLength:     rule.MinLength,
			MaxLength:     rule.MaxLength,
			Case:          rule.Case,
			DateFormat:    rule.DateFormat,
		}
	}

	serviceBreakdown := make(map[string]*ServiceAssessmentSummary)
	activeExceptions := make(map[string]int, len(config.Exceptions))
	scanDate := assessment.StartedAt.Format("2006-01-02")
	resourcesByID := make(map[string]Resource, len(resources))
	for _, resource := range resources {
		resourcesByID[resource.ID] = resource
	}
	for _, exception := range config.Exceptions {
		status := "resource not discovered"
		if exception.ExpiresOn < scanDate {
			status = "expired"
		} else if resource, found := resourcesByID[exception.ResourceARN]; found {
			status = "not applicable"
			if rule, configured := findRule(config.Rules, exception.TagKey); configured && ruleAppliesToService(rule, resourceServiceForResource(resource)) {
				status = "active"
				activeExceptions[exceptionIdentity(exception.ResourceARN, exception.TagKey)] = len(assessment.Exceptions)
			}
		}
		assessment.Exceptions = append(assessment.Exceptions, ExceptionResult{
			ResourceARN: exception.ResourceARN,
			TagKey:      exception.TagKey,
			Reason:      exception.Reason,
			ExpiresOn:   exception.ExpiresOn,
			Status:      status,
		})
	}

	for _, resource := range resources {
		service := resourceServiceForResource(resource)
		serviceSummary := serviceBreakdown[service]
		if serviceSummary == nil {
			serviceSummary = &ServiceAssessmentSummary{Service: service}
			serviceBreakdown[service] = serviceSummary
		}
		serviceSummary.Resources++
		for _, rule := range config.Rules {
			if !ruleAppliesToService(rule, service) {
				assessment.Coverage.ExcludedChecks++
			}
		}

		if len(resource.Tags) == 0 {
			assessment.WithoutTags++
			assessment.Issues = append(assessment.Issues, ReportRow{
				AssessmentStartTime: assessment.StartedAt.Format(time.RFC3339),
				TagKey:              "without tag",
				TagValue:            "none",
				ResourceID:          resource.ID,
				AccountID:           identity.AccountID,
				Region:              region,
			})
		}

		keys := make([]string, 0, len(resource.Tags))
		for key := range resource.Tags {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value := resource.Tags[key]
			if exceptionIndex, exempted := activeExceptions[exceptionIdentity(resource.ID, key)]; exempted {
				recordAppliedException(&assessment, serviceSummary, ruleBreakdown[key], exceptionIndex)
				assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: key, Value: value, Exempted: true})
				continue
			}
			assessment.TotalTags++
			rule, configured := findRule(config.Rules, key)
			if !configured || ruleAppliesToService(rule, service) == false {
				assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: key, Value: value, Valid: true})
				serviceSummary.Other++
				continue
			}
			ruleSummary := ruleBreakdown[rule.Key]
			ruleSummary.Observed++
			validValue := tagValueMatches(rule, value)
			if rule.Flexible && validValue {
				assessment.CorrectTags++
				ruleSummary.Compliant++
				serviceSummary.Compliant++
				flexibleValues[key][value]++
				assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: key, Value: value, Valid: true})
				continue
			}
			if !rule.Flexible && validValue && contains(rule.AllowedValues, value) {
				assessment.CorrectTags++
				ruleSummary.Compliant++
				serviceSummary.Compliant++
				assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: key, Value: value, Valid: true})
				continue
			}
			assessment.TagErrors++
			ruleSummary.Violations++
			serviceSummary.Violations++
			assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: key, Value: value})
			assessment.Issues = append(assessment.Issues, ReportRow{
				AssessmentStartTime: assessment.StartedAt.Format(time.RFC3339),
				TagKey:              key,
				TagValue:            value,
				ResourceID:          resource.ID,
				AccountID:           identity.AccountID,
				Region:              region,
			})
		}

		for _, rule := range config.Rules {
			if _, exists := resource.Tags[rule.Key]; exists {
				continue
			}
			if !ruleAppliesToService(rule, service) {
				continue
			}
			if exceptionIndex, exempted := activeExceptions[exceptionIdentity(resource.ID, rule.Key)]; exempted {
				recordAppliedException(&assessment, serviceSummary, ruleBreakdown[rule.Key], exceptionIndex)
				assessment.TagChecks = append(assessment.TagChecks, TagCheck{ResourceID: resource.ID, Key: rule.Key, Exempted: true})
				continue
			}
			assessment.MissingTags++
			assessment.TotalTags++
			ruleSummary := ruleBreakdown[rule.Key]
			ruleSummary.Missing++
			serviceSummary.Missing++
			assessment.Issues = append(assessment.Issues, ReportRow{
				AssessmentStartTime: assessment.StartedAt.Format(time.RFC3339),
				TagKey:              rule.Key,
				TagValue:            "missing",
				ResourceID:          resource.ID,
				AccountID:           identity.AccountID,
				Region:              region,
			})
		}
	}

	assessment.OtherTags = assessment.TotalTags - assessment.CorrectTags - assessment.TagErrors - assessment.MissingTags
	if assessment.TotalTags == 0 {
		assessment.Score = 100
	} else {
		assessment.Score = math.Round(float64(assessment.CorrectTags)*10000/float64(assessment.TotalTags)) / 100
	}
	for _, rule := range config.Rules {
		if summary := ruleBreakdown[rule.Key]; summary != nil {
			total := summary.Compliant + summary.Violations + summary.Missing
			if total == 0 {
				summary.Score = 100
			} else {
				summary.Score = math.Round(float64(summary.Compliant)*10000/float64(total)) / 100
			}
			assessment.RuleSummary = append(assessment.RuleSummary, *summary)
		}
		if !rule.Flexible {
			continue
		}
		values := flexibleValues[rule.Key]
		keys := make([]string, 0, len(values))
		for value := range values {
			keys = append(keys, value)
		}
		sort.Strings(keys)
		for _, value := range keys {
			assessment.MultiValueCounts = append(assessment.MultiValueCounts, MultiValueCount{
				Section: rule.Key + "_list:",
				Value:   value,
				Count:   values[value],
			})
		}
	}
	serviceNames := make([]string, 0, len(serviceBreakdown))
	for name := range serviceBreakdown {
		serviceNames = append(serviceNames, name)
	}
	sort.Strings(serviceNames)
	for _, name := range serviceNames {
		summary := serviceBreakdown[name]
		total := summary.Compliant + summary.Violations + summary.Missing + summary.Other
		if total == 0 {
			summary.Score = 100
		} else {
			summary.Score = math.Round(float64(summary.Compliant)*10000/float64(total)) / 100
		}
		assessment.ServiceSummary = append(assessment.ServiceSummary, *summary)
		assessment.Coverage.Services = append(assessment.Coverage.Services, name)
	}
	assessment.Coverage.ExemptedChecks = assessment.ExemptedChecks
	return assessment
}

func resourceService(resourceID string) string {
	if strings.HasPrefix(resourceID, "AWS::") {
		if separator := strings.Index(resourceID, "/"); separator > 0 {
			return configResourceService(resourceID[:separator])
		}
	}
	parts := strings.Split(resourceID, ":")
	if len(parts) >= 3 && parts[0] == "arn" {
		service := strings.ToLower(parts[2])
		if service != "" {
			return service
		}
	}
	return "unknown"
}

func resourceServiceForResource(resource Resource) string {
	if resource.Service != "" {
		return strings.ToLower(resource.Service)
	}
	return resourceService(resource.ID)
}

func ruleAppliesToService(rule TagRule, service string) bool {
	service = strings.ToLower(strings.TrimSpace(service))
	for _, excluded := range rule.ExcludedServices {
		if strings.EqualFold(excluded, service) {
			return false
		}
	}
	return true
}

func exceptionIdentity(resourceARN, tagKey string) string {
	return resourceARN + "\x00" + tagKey
}

func recordAppliedException(assessment *Assessment, service *ServiceAssessmentSummary, rule *RuleAssessmentSummary, exceptionIndex int) {
	assessment.ExemptedChecks++
	service.Exempted++
	rule.Exempted++
	assessment.Exceptions[exceptionIndex].AppliedTo++
}

func findRule(rules []TagRule, key string) (TagRule, bool) {
	for _, rule := range rules {
		if rule.Key == key {
			return rule, true
		}
	}
	return TagRule{}, false
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
