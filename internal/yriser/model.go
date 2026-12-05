package yriser

import (
	"context"
	"time"
)

const Version = "1.0.0-Hurricane"

type Identity struct {
	AccountID string
	UserID    string
	ARN       string
}

type Resource struct {
	ID        string
	AccountID string
	Region    string
	Service   string
	Tags      map[string]string
}

type Provider interface {
	Name() string
	Identity(context.Context) (Identity, error)
	ListResources(context.Context, string) ([]Resource, error)
}

type InventoryMetadata struct {
	Source      string
	Status      string
	Limitations []string
}

type InventoryMetadataProvider interface {
	InventoryMetadata() InventoryMetadata
}

type ReportRow struct {
	AssessmentStartTime string `json:"ASSESSMENT_START_TIME"`
	TagKey              string `json:"TAG_KEY"`
	TagValue            string `json:"TAG_VALUE"`
	ResourceID          string `json:"RESOURCE_ID"`
	AccountID           string `json:"ACCOUNT_ID"`
	Region              string `json:"REGION"`
}

type MultiValueCount struct {
	Section string
	Value   string
	Count   int
}

type TagCheck struct {
	ResourceID string
	Key        string
	Value      string
	Valid      bool
	Exempted   bool
}

type ExceptionResult struct {
	ResourceARN string
	TagKey      string
	Reason      string
	ExpiresOn   string
	Status      string
	AppliedTo   int
}

type RuleAssessmentSummary struct {
	Key           string
	Description   string
	Severity      string
	Policy        string
	AllowedValues []string
	Observed      int
	Compliant     int
	Violations    int
	Missing       int
	Exempted      int
	Score         float64
	Pattern       string
	MinLength     int
	MaxLength     int
	Case          string
	DateFormat    string
}

type ServiceAssessmentSummary struct {
	Service    string
	Resources  int
	Compliant  int
	Violations int
	Missing    int
	Other      int
	Exempted   int
	Score      float64
}

type Assessment struct {
	Provider          string
	AccountID         string
	UserID            string
	ARN               string
	Region            string
	StartedAt         time.Time
	TotalResources    int
	TotalTags         int
	TagRules          int
	CorrectTags       int
	TagErrors         int
	WithoutTags       int
	MissingTags       int
	OtherTags         int
	ExemptedChecks    int
	Score             float64
	Issues            []ReportRow
	ConfiguredTagKeys []string
	FixedTagKeys      []string
	FlexibleTagKeys   []string
	TagChecks         []TagCheck
	MultiValueCounts  []MultiValueCount
	RuleSummary       []RuleAssessmentSummary
	ServiceSummary    []ServiceAssessmentSummary
	Exceptions        []ExceptionResult
	Coverage          AssessmentCoverage
	History           *HistoryComparison
}

type AssessmentCoverage struct {
	Source             string
	Status             string
	InventorySucceeded bool
	ResourcesReturned  int
	ResourcesEvaluated int
	ExcludedChecks     int
	ExemptedChecks     int
	Services           []string
	Limitations        []string
	Failure            string
}
