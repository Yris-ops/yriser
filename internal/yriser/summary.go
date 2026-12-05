package yriser

import "time"

type assessmentSummaryJSON struct {
	SchemaVersion   int                    `json:"schema_version"`
	Assessment      summaryIdentityJSON    `json:"assessment"`
	Coverage        summaryCoverageJSON    `json:"coverage"`
	Metrics         summaryMetricsJSON     `json:"metrics"`
	RuleCoverage    []summaryRuleJSON      `json:"rule_coverage"`
	ServiceCoverage []summaryServiceJSON   `json:"service_coverage"`
	Exceptions      []summaryExceptionJSON `json:"exceptions"`
	History         *summaryHistoryJSON    `json:"history,omitempty"`
}

type summaryIdentityJSON struct {
	Provider  string    `json:"provider"`
	AccountID string    `json:"account_id"`
	Region    string    `json:"region"`
	StartedAt time.Time `json:"started_at"`
}

type summaryCoverageJSON struct {
	Source             string   `json:"source"`
	Status             string   `json:"status"`
	InventorySucceeded bool     `json:"inventory_succeeded"`
	ResourcesReturned  int      `json:"resources_returned"`
	ResourcesEvaluated int      `json:"resources_evaluated"`
	Services           []string `json:"services"`
	ExcludedChecks     int      `json:"excluded_checks"`
	ExemptedChecks     int      `json:"exempted_checks"`
	Limitations        []string `json:"limitations"`
	Failure            string   `json:"failure,omitempty"`
}

type summaryMetricsJSON struct {
	Score          *float64 `json:"score"`
	TotalResources int      `json:"total_resources"`
	TotalChecks    int      `json:"total_checks"`
	Compliant      int      `json:"compliant_checks"`
	ValueErrors    int      `json:"value_errors"`
	MissingTags    int      `json:"missing_tags"`
	OtherTags      int      `json:"other_tags"`
	Untagged       int      `json:"untagged_resources"`
	Findings       int      `json:"findings"`
}

type summaryRuleJSON struct {
	Key           string   `json:"key"`
	Description   string   `json:"description"`
	Severity      string   `json:"severity"`
	Policy        string   `json:"policy"`
	AllowedValues []string `json:"allowed_values"`
	Observed      int      `json:"observed"`
	Compliant     int      `json:"compliant"`
	Violations    int      `json:"violations"`
	Missing       int      `json:"missing"`
	Exempted      int      `json:"exempted"`
	Score         *float64 `json:"score"`
	Pattern       string   `json:"pattern,omitempty"`
	MinLength     int      `json:"min_length,omitempty"`
	MaxLength     int      `json:"max_length,omitempty"`
	Case          string   `json:"case,omitempty"`
	DateFormat    string   `json:"date_format,omitempty"`
}

type summaryServiceJSON struct {
	Service    string   `json:"service"`
	Resources  int      `json:"resources"`
	Compliant  int      `json:"compliant"`
	Violations int      `json:"violations"`
	Missing    int      `json:"missing"`
	Other      int      `json:"other"`
	Exempted   int      `json:"exempted"`
	Score      *float64 `json:"score"`
}

type summaryExceptionJSON struct {
	ResourceARN string `json:"resource_arn"`
	TagKey      string `json:"tag_key"`
	Reason      string `json:"reason"`
	ExpiresOn   string `json:"expires_on"`
	Status      string `json:"status"`
	AppliedTo   int    `json:"applied_checks"`
}

type summaryHistoryJSON struct {
	HasPrevious        bool                    `json:"has_previous"`
	PreviousAt         time.Time               `json:"previous_at,omitempty"`
	PreviousScore      float64                 `json:"previous_score,omitempty"`
	ScoreDelta         float64                 `json:"score_delta,omitempty"`
	NewFindings        int                     `json:"new_findings,omitempty"`
	PersistentFindings int                     `json:"persistent_findings,omitempty"`
	ResolvedFindings   int                     `json:"resolved_findings,omitempty"`
	Trend              []summaryTrendPointJSON `json:"trend"`
}

type summaryTrendPointJSON struct {
	At       time.Time `json:"at"`
	Score    float64   `json:"score"`
	Findings int       `json:"findings"`
}

func assessmentSummary(assessment Assessment) assessmentSummaryJSON {
	var score *float64
	if assessment.Coverage.InventorySucceeded {
		value := assessment.Score
		score = &value
	}
	summary := assessmentSummaryJSON{
		SchemaVersion: 1,
		Assessment: summaryIdentityJSON{
			Provider: assessment.Provider, AccountID: assessment.AccountID,
			Region: assessment.Region, StartedAt: assessment.StartedAt,
		},
		Coverage: summaryCoverageJSON{
			Source: assessment.Coverage.Source, Status: assessment.Coverage.Status,
			InventorySucceeded: assessment.Coverage.InventorySucceeded,
			ResourcesReturned:  assessment.Coverage.ResourcesReturned,
			ResourcesEvaluated: assessment.Coverage.ResourcesEvaluated,
			Services:           append([]string(nil), assessment.Coverage.Services...),
			ExcludedChecks:     assessment.Coverage.ExcludedChecks,
			ExemptedChecks:     assessment.Coverage.ExemptedChecks,
			Limitations:        append([]string(nil), assessment.Coverage.Limitations...),
			Failure:            assessment.Coverage.Failure,
		},
		Metrics: summaryMetricsJSON{
			Score: score, TotalResources: assessment.TotalResources,
			TotalChecks: assessment.TotalTags, Compliant: assessment.CorrectTags,
			ValueErrors: assessment.TagErrors, MissingTags: assessment.MissingTags,
			OtherTags: assessment.OtherTags, Untagged: assessment.WithoutTags,
			Findings: len(assessment.Issues),
		},
		RuleCoverage:    make([]summaryRuleJSON, 0, len(assessment.RuleSummary)),
		ServiceCoverage: make([]summaryServiceJSON, 0, len(assessment.ServiceSummary)),
		Exceptions:      make([]summaryExceptionJSON, 0, len(assessment.Exceptions)),
	}
	for _, rule := range assessment.RuleSummary {
		var ruleScore *float64
		if assessment.Coverage.InventorySucceeded {
			ruleScore = &rule.Score
		}
		summary.RuleCoverage = append(summary.RuleCoverage, summaryRuleJSON{
			Key: rule.Key, Description: rule.Description, Severity: rule.Severity,
			Policy: rule.Policy, AllowedValues: append([]string(nil), rule.AllowedValues...),
			Observed: rule.Observed, Compliant: rule.Compliant,
			Violations: rule.Violations, Missing: rule.Missing,
			Exempted: rule.Exempted, Score: ruleScore,
			Pattern: rule.Pattern, MinLength: rule.MinLength,
			MaxLength: rule.MaxLength, Case: rule.Case, DateFormat: rule.DateFormat,
		})
	}
	for _, service := range assessment.ServiceSummary {
		var serviceScore *float64
		if assessment.Coverage.InventorySucceeded {
			serviceScore = &service.Score
		}
		summary.ServiceCoverage = append(summary.ServiceCoverage, summaryServiceJSON{
			Service: service.Service, Resources: service.Resources,
			Compliant: service.Compliant, Violations: service.Violations,
			Missing: service.Missing, Other: service.Other,
			Exempted: service.Exempted, Score: serviceScore,
		})
	}
	for _, exception := range assessment.Exceptions {
		summary.Exceptions = append(summary.Exceptions, summaryExceptionJSON{
			ResourceARN: exception.ResourceARN, TagKey: exception.TagKey,
			Reason: exception.Reason, ExpiresOn: exception.ExpiresOn,
			Status: exception.Status, AppliedTo: exception.AppliedTo,
		})
	}
	if assessment.History != nil {
		history := &summaryHistoryJSON{
			HasPrevious:        assessment.History.HasPrevious,
			PreviousAt:         assessment.History.PreviousAt,
			PreviousScore:      assessment.History.PreviousScore,
			ScoreDelta:         assessment.History.ScoreDelta,
			NewFindings:        assessment.History.NewFindings,
			PersistentFindings: assessment.History.PersistentFindings,
			ResolvedFindings:   assessment.History.ResolvedFindings,
			Trend:              make([]summaryTrendPointJSON, 0, len(assessment.History.Trend)),
		}
		for _, point := range assessment.History.Trend {
			history.Trend = append(history.Trend, summaryTrendPointJSON{At: point.At, Score: point.Score, Findings: point.Findings})
		}
		summary.History = history
	}
	return summary
}
