package yriser

import (
	"bytes"
	"fmt"
	"html/template"
	"path/filepath"
)

type consolidatedReport struct {
	SchemaVersion int                      `json:"schema_version"`
	Accounts      int                      `json:"accounts"`
	Regions       int                      `json:"regions"`
	Resources     int                      `json:"resources"`
	Findings      int                      `json:"findings"`
	Score         *float64                 `json:"score"`
	ScoreLabel    string                   `json:"-"`
	Complete      bool                     `json:"complete"`
	Assessments   []consolidatedAssessment `json:"assessments"`
}

type consolidatedAssessment struct {
	AccountID         string   `json:"account_id"`
	Region            string   `json:"region"`
	Score             *float64 `json:"score"`
	ScoreLabel        string   `json:"-"`
	Resources         int      `json:"resources"`
	Findings          int      `json:"findings"`
	CoverageSource    string   `json:"coverage_source"`
	CoverageStatus    string   `json:"coverage_status"`
	InventoryComplete bool     `json:"inventory_complete"`
}

func WriteConsolidatedReports(directory, runTimestamp string, assessments []Assessment, options ReportOptions) ([]string, error) {
	report := consolidatedReport{SchemaVersion: 1, Complete: true}
	accounts := make(map[string]struct{})
	regions := make(map[string]struct{})
	var totalChecks, compliantChecks int
	for _, assessment := range assessments {
		accounts[assessment.AccountID] = struct{}{}
		regions[assessment.Region] = struct{}{}
		report.Resources += assessment.TotalResources
		report.Findings += len(assessment.Issues)
		if !assessment.Coverage.InventorySucceeded {
			report.Complete = false
		}
		var score *float64
		if assessment.Coverage.InventorySucceeded {
			value := assessment.Score
			score = &value
			report.Assessments = append(report.Assessments, consolidatedAssessment{
				AccountID: assessment.AccountID, Region: assessment.Region,
				Score: score, ScoreLabel: fmt.Sprintf("%.2f%%", value),
				Resources: assessment.TotalResources, Findings: len(assessment.Issues),
				CoverageSource: assessment.Coverage.Source, CoverageStatus: assessment.Coverage.Status,
				InventoryComplete: true,
			})
			totalChecks += assessment.TotalTags
			compliantChecks += assessment.CorrectTags
			continue
		}
		report.Assessments = append(report.Assessments, consolidatedAssessment{
			AccountID: assessment.AccountID, Region: assessment.Region,
			Score: score, ScoreLabel: "N/A", Resources: assessment.TotalResources, Findings: len(assessment.Issues),
			CoverageSource: assessment.Coverage.Source, CoverageStatus: assessment.Coverage.Status,
			InventoryComplete: assessment.Coverage.InventorySucceeded,
		})
	}
	report.Accounts = len(accounts)
	report.Regions = len(regions)
	if report.Complete {
		score := 100.0
		if totalChecks > 0 {
			score = float64(compliantChecks) * 100 / float64(totalChecks)
		}
		report.Score = &score
		report.ScoreLabel = fmt.Sprintf("%.2f%%", score)
	} else {
		report.ScoreLabel = "N/A"
	}
	paths := make([]string, 0, 2)
	base := "consolidated-" + runTimestamp
	if options.JSON {
		path := filepath.Join(directory, "json", base+".json")
		if err := writeJSON(path, report); err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	if options.HTML {
		path := filepath.Join(directory, "html", base+".html")
		if err := writeConsolidatedHTML(path, report); err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func writeConsolidatedHTML(path string, report consolidatedReport) error {
	const source = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Yriser | Consolidated assessment</title>
<style>
body{font:15px/1.5 system-ui,sans-serif;margin:2rem auto;max-width:1100px;padding:0 1rem;color:#182b42;background:#edf3f9}
main{background:#fff;border:1px solid #d2dfec;border-radius:8px;padding:1.5rem}
h1{margin-top:0} .summary{display:flex;gap:2rem;flex-wrap:wrap;margin:1rem 0 2rem}
.summary strong{display:block;font-size:1.4rem} .note{color:#5b7088}
table{width:100%;border-collapse:collapse}th,td{text-align:left;padding:.7rem;border-bottom:1px solid #d2dfec}th{background:#e4eff9}
.failed{color:#a63d32;font-weight:700}
</style></head><body><main>
<h1>Consolidated assessment</h1>
<p class="note">Combined results for the account and region scopes assessed in this run.</p>
<section class="summary"><div>Accounts<strong>{{.Accounts}}</strong></div><div>Regions<strong>{{.Regions}}</strong></div>
<div>Resources<strong>{{.Resources}}</strong></div><div>Findings<strong>{{.Findings}}</strong></div>
<div>Overall score<strong>{{.ScoreLabel}}</strong></div></section>
{{if not .Complete}}<p class="failed">At least one inventory failed. The combined score is unavailable.</p>{{end}}
<table><thead><tr><th>Account</th><th>Region</th><th>Score</th><th>Resources</th><th>Findings</th><th>Coverage source</th><th>Status</th></tr></thead><tbody>
{{range .Assessments}}<tr><td>{{.AccountID}}</td><td>{{.Region}}</td><td>{{.ScoreLabel}}</td>
<td>{{.Resources}}</td><td>{{.Findings}}</td><td>{{.CoverageSource}}</td><td>{{.CoverageStatus}}</td></tr>{{end}}
</tbody></table></main></body></html>`
	parsed, err := template.New("consolidated").Parse(source)
	if err != nil {
		return fmt.Errorf("could not prepare consolidated report: %w", err)
	}
	var rendered bytes.Buffer
	if err := parsed.Execute(&rendered, report); err != nil {
		return fmt.Errorf("could not render consolidated report: %w", err)
	}
	return writeFile(path, rendered.Bytes())
}
