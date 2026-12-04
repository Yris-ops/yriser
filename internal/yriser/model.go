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
	ID   string
	Tags map[string]string
}

type Provider interface {
	Name() string
	Identity(context.Context) (Identity, error)
	ListResources(context.Context, string) ([]Resource, error)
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
	OtherTags         int
	Score             float64
	Issues            []ReportRow
	ConfiguredTagKeys []string
	FixedTagKeys      []string
	FlexibleTagKeys   []string
	TagChecks         []TagCheck
	MultiValueCounts  []MultiValueCount
}
