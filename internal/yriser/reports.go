package yriser

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	projectassets "github.com/yris-ops/yriser/file"
)

type ReportOptions struct {
	CSV  bool
	HTML bool
	JSON bool
}

type ReportFiles struct {
	CSV         string
	MultiCSV    string
	HTML        string
	JSON        string
	MultiJSON   string
	SummaryJSON string
}

type multiJSONRow struct {
	TagValue string `json:"TAG_VALUE"`
	Number   *int   `json:"NUMBER"`
}

type htmlReportData struct {
	Version          string
	LogoDataURI      template.URL
	Assessment       Assessment
	Issues           []htmlIssue
	CompliantChecks  []htmlIssue
	Multi            []htmlMultiSection
	RuleSummary      []htmlRuleSummary
	ServiceSummary   []ServiceAssessmentSummary
	RemediationPlan  []htmlRemediationAction
	TagFilters       []string
	ServiceFilters   []string
	Exports          []htmlExport
	RiskLabel        string
	RiskClass        string
	ExecutiveSummary string
}

type htmlIssue struct {
	AssessmentStartTime string
	TagKey              string
	TagValue            string
	ResourceID          string
	AccountID           string
	Region              string
	Service             string
	Type                string
}

type htmlRuleSummary struct {
	Key           string
	Description   string
	Severity      string
	Policy        string
	AllowedValues string
	Validation    string
	Observed      int
	Compliant     int
	Findings      int
	Missing       int
	Exempted      int
	Score         float64
	Status        string
	StatusClass   string
}

type htmlRemediationAction struct {
	Number            int
	Severity          string
	Title             string
	FindingCount      int
	AffectedResources int
	Services          string
	Summary           string
	Steps             []string
	Verification      string
	ValueGuidance     string
	Commands          []htmlRemediationCommand
	Unaddressable     int
	CommandWarning    string
}

type htmlRemediationCommand struct {
	CommandID        string
	ResourceID       string
	TagKey           string
	Command          string
	CommandTemplate  string
	AllowedValues    []string
	SelectedValue    string
	ValuePlaceholder string
	Flexible         bool
}

type htmlMultiSection struct {
	Section string
	Values  []MultiValueCount
}

type htmlExport struct {
	Label string
	Href  string
}

const reportHTML = `<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>Yriser | {{.Assessment.Provider}} tag assessment</title>
	<meta name="description" content="Yriser cloud tag governance assessment report">
	<style>
		:root {
			color-scheme: light;
			--ink: #182b42;
			--muted: #5b7088;
			--paper: #ffffff;
			--canvas: #edf3f9;
			--line: #d2dfec;
			--forest: #102a49;
			--forest-soft: #e4eff9;
			--lime: #b8d8f4;
			--red: #a63d32;
			--red-soft: #f8e9e5;
			--blue: #286ba5;
			--good: #245c47;
			--good-border: #83b49a;
		}
		:root[data-theme="dark"] {
			color-scheme: dark;
			--ink: #e5eef8;
			--muted: #a5b8cc;
			--paper: #14263a;
			--canvas: #0a1727;
			--line: #2b435c;
			--forest: #071629;
			--forest-soft: #1c344d;
			--lime: #9acaf1;
			--red: #ff9d92;
			--red-soft: #462d36;
			--blue: #9acaf1;
			--good: #9bd6b2;
			--good-border: #4c886b;
		}

		* { box-sizing: border-box; }
		body {
			margin: 0;
			background: var(--canvas);
			color: var(--ink);
			font: 15px/1.5 Aptos, "Segoe UI", sans-serif;
		}
		.masthead {
			background: var(--forest);
			color: #fff;
			border-bottom: 4px solid var(--lime);
		}
		.masthead-inner, main, .footer-inner {
			width: min(1400px, calc(100% - 48px));
			margin: 0 auto;
		}
		.masthead-inner { padding: 22px 0 26px; }
		.brandline, .title-row, .section-heading, .search-tools {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 18px;
		}
		.brandline { margin-bottom: 26px; }
		.brand-tools { display: flex; align-items: center; gap: 18px; }
		.brand { display: flex; align-items: center; gap: 11px; }
			.brand-logo {
				display: block;
				width: 148px;
				height: auto;
				max-height: 42px;
				object-fit: contain;
		}
		.brand-name { font-size: 14px; font-weight: 800; }
		.brand-caption, .run-label, .eyebrow {
			color: #c3d1c9;
			font-size: 11px;
			font-weight: 700;
			letter-spacing: 1px;
			text-transform: uppercase;
		}
		.run-date { color: #e4ece7; font-size: 13px; }
		.theme-toggle {
			display: inline-flex;
			align-items: center;
			gap: 8px;
			min-height: 36px;
			padding: 6px 10px;
			border: 1px solid #66809a;
			border-radius: 4px;
			background: transparent;
			color: #fff;
			font: inherit;
			font-size: 12px;
			font-weight: 700;
			cursor: pointer;
		}
		.theme-toggle:hover { background: #1e4268; }
		.theme-toggle:focus-visible, .menu-group summary:focus-visible, .menu-panel a:focus-visible, .clear-search:focus-visible {
			outline: 3px solid #a9d8ff;
			outline-offset: 2px;
		}
		.theme-glyph { color: #c6e4ff; font-size: 17px; line-height: 1; }
		.title-row { align-items: end; }
		.eyebrow { margin: 0 0 5px; }
		h1 { margin: 0; font-size: 32px; line-height: 1.15; }
		.subtitle { margin: 8px 0 0; color: #d2ded7; }
		.provider-chip {
			flex: 0 0 auto;
			padding: 6px 11px;
			border: 1px solid #789286;
			border-radius: 4px;
			color: #fff;
			font-size: 12px;
			font-weight: 700;
		}
		main { padding: 26px 0 34px; }
		.overview {
			display: grid;
			grid-template-columns: minmax(245px, .8fr) minmax(0, 2fr);
			gap: 16px;
			margin-bottom: 20px;
		}
		.score-panel {
			display: flex;
			flex-direction: column;
			justify-content: space-between;
			min-height: 224px;
			padding: 22px;
			border-radius: 6px;
			background: var(--forest);
			color: #fff;
		}
		.panel-label, .metric-label {
			margin: 0;
			color: var(--muted);
			font-size: 12px;
			font-weight: 700;
			text-transform: uppercase;
		}
		.score-panel .panel-label { color: #bbd0e4; }
		.score-value { margin: 8px 0 0; font-size: 54px; font-weight: 750; line-height: 1; }
		.score-value span { color: var(--lime); font-size: 28px; }
		.score-caption { margin: 8px 0 17px; color: #e1edf7; }
		progress { width: 100%; height: 9px; border: 0; border-radius: 8px; overflow: hidden; }
		progress::-webkit-progress-bar { background: #35536e; border-radius: 8px; }
		progress::-webkit-progress-value { background: var(--lime); border-radius: 8px; }
		progress::-moz-progress-bar { background: var(--lime); border-radius: 8px; }
		.score-foot { margin: 9px 0 0; color: #bbd0e4; font-size: 12px; }
		.score-method { margin-top: 12px; color: #dce8f3; font-size: 12px; }
		.score-method summary { cursor: pointer; font-weight: 700; }
		.score-method summary:focus-visible { outline: 3px solid #a9d8ff; outline-offset: 3px; }
		.score-method p { margin: 8px 0 0; color: #bbd0e4; line-height: 1.45; }
		.score-method code { color: #fff; font-size: 11px; }
		.metrics {
			display: grid;
			grid-template-columns: repeat(4, minmax(0, 1fr));
			gap: 8px;
		}
		.metric {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 8px;
			min-height: 68px;
			padding: 10px 12px;
			border: 1px solid var(--line);
			border-top: 3px solid var(--forest-soft);
			border-radius: 5px;
			background: var(--paper);
		}
		.metric-label { max-width: 150px; font-size: 10px; line-height: 1.3; }
		.metric-value { flex: 0 0 auto; margin: 0; font-size: 23px; font-weight: 750; line-height: 1; }
		.metric.error { border-top-color: #d98370; }
		.metric.error .metric-value { color: var(--red); }
		.metric.good { border-top-color: var(--good-border); }
		.metric.good .metric-value { color: var(--good); }
		.detail-grid {
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 16px;
			margin-bottom: 20px;
		}
		.executive-grid {
			display: grid;
			grid-template-columns: minmax(0, 1.5fr) repeat(3, minmax(150px, .5fr));
			gap: 12px;
			margin-bottom: 20px;
		}
		.executive-summary, .action-card {
			min-height: 132px;
			padding: 18px;
			border: 1px solid var(--line);
			border-radius: 6px;
			background: var(--paper);
		}
		.executive-summary { border-left: 4px solid var(--blue); }
		.executive-summary h2 { margin-bottom: 7px; }
		.executive-summary p { margin: 0; color: var(--muted); }
		.action-card { display: flex; flex-direction: column; justify-content: space-between; }
		.action-card strong { font-size: 25px; line-height: 1; }
		.action-card span { color: var(--muted); font-size: 12px; font-weight: 700; }
		.action-card.high { border-top: 3px solid #d98370; }
		.action-card.medium { border-top: 3px solid #d6a84b; }
		.action-card.low { border-top: 3px solid var(--good-border); }
		.risk-badge { display: inline-block; margin-top: 10px; padding: 4px 9px; border-radius: 999px; font-size: 11px; font-weight: 800; text-transform: uppercase; }
		.risk-critical { background: #fde4df; color: #8f3128; }
		.risk-high { background: #fff1d9; color: #80530c; }
		.risk-moderate { background: #fff5d9; color: #745d16; }
		.risk-low { background: #e4f3e9; color: #245c47; }
		.rule-table { min-width: 900px; }
		.breakdown-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
		.remediation-list { display: grid; gap: 12px; }
		.remediation-item { display: grid; grid-template-columns: 42px minmax(0, 1fr); gap: 12px; padding: 16px; border: 1px solid var(--line); border-radius: 5px; background: var(--paper); }
		.remediation-number { display: grid; width: 32px; height: 32px; place-items: center; border-radius: 50%; background: var(--forest-soft); color: var(--forest); font-weight: 800; }
		.remediation-title { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin: 0 0 5px; }
		.remediation-summary, .remediation-verification { margin: 0 0 9px; color: var(--muted); font-size: 13px; }
		.remediation-meta { display: flex; flex-wrap: wrap; gap: 7px; margin: 0 0 10px; }
		.remediation-meta span { padding: 4px 8px; border-radius: 3px; background: var(--canvas); color: var(--ink); font-size: 11px; font-weight: 700; }
		.remediation-steps { margin: 0 0 10px; padding-left: 20px; font-size: 13px; }
		.remediation-steps li { padding: 2px 0; }
		.remediation-verification strong { color: var(--ink); }
		.remediation-details { margin-top: 12px; border-top: 1px solid var(--line); padding-top: 10px; }
		.remediation-details summary { width: fit-content; color: var(--blue); font-size: 13px; font-weight: 750; cursor: pointer; }
		.remediation-details[open] summary { margin-bottom: 12px; }
		.remediation-details h4 { margin: 12px 0 6px; font-size: 13px; }
		.remediation-cli { margin: 6px 0 10px; }
		.remediation-cli summary { color: var(--ink); font-size: 12px; }
		.remediation-cli > summary { overflow-wrap: anywhere; color: var(--ink); font-size: 12px; }
		.remediation-command-header { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin: 8px 0 5px; }
		.remediation-value-control { display: grid; grid-template-columns: minmax(120px, .7fr) minmax(180px, 1fr); align-items: center; gap: 8px; margin: 10px 0; }
		.remediation-value-control label { color: var(--muted); font-size: 12px; font-weight: 700; }
		.remediation-value-control select, .remediation-value-control input { min-width: 0; padding: 8px 10px; border: 1px solid var(--line); border-radius: 4px; background: var(--paper); color: var(--ink); font: inherit; font-size: 12px; }
		.remediation-value-control select:focus, .remediation-value-control input:focus { outline: 3px solid #8fc4f2; outline-offset: 1px; }
		.copy-command { flex: 0 0 auto; padding: 6px 9px; border: 1px solid var(--line); border-radius: 4px; background: var(--paper); color: var(--ink); font: inherit; font-size: 11px; font-weight: 750; cursor: pointer; }
		.copy-command:hover { border-color: var(--blue); color: var(--blue); }
		.copy-command:disabled { opacity: .55; cursor: not-allowed; }
		.copy-command:focus-visible { outline: 3px solid #8fc4f2; outline-offset: 2px; }
		.copy-status { color: var(--good); font-size: 11px; }
		.remediation-cli pre { max-width: 100%; margin: 0; overflow-x: auto; white-space: pre-wrap; overflow-wrap: anywhere; word-break: break-word; }
		.remediation-cli code { display: block; max-width: 100%; box-sizing: border-box; padding: 10px; border-radius: 4px; background: var(--forest); color: #fff; font: 12px/1.6 ui-monospace, SFMono-Regular, Consolas, monospace; white-space: pre-wrap; overflow-wrap: anywhere; word-break: break-word; user-select: text; }
		.remediation-warning { margin: 8px 0; color: var(--muted); font-size: 12px; }
		.severity { display: inline-block; width: fit-content; padding: 3px 8px; border-radius: 999px; font-size: 10px; font-weight: 800; text-transform: uppercase; }
		.severity-critical { background: #fde4df; color: #8f3128; }
		.severity-high { background: #fff1d9; color: #80530c; }
		.severity-medium { background: #fff5d9; color: #745d16; }
		.severity-low { background: #e4f3e9; color: #245c47; }
		.history-panel { margin-bottom: 20px; }
		.history-metrics { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; }
		.history-metric { padding: 12px; border-radius: 4px; background: var(--canvas); }
		.history-metric span { display: block; color: var(--muted); font-size: 11px; font-weight: 700; text-transform: uppercase; }
		.history-metric strong { display: block; margin-top: 5px; font-size: 20px; }
		.delta-positive { color: var(--good); }
		.delta-negative { color: var(--red); }
		.policy-fixed { color: var(--blue); }
		.policy-flexible { color: var(--good); }
		.panel {
			min-width: 0;
			padding: 20px;
			border: 1px solid var(--line);
			border-radius: 6px;
			background: var(--paper);
		}
		.section-heading { align-items: baseline; margin-bottom: 13px; }
		h2 { margin: 0; font-size: 17px; line-height: 1.3; }
		.section-note { margin: 0; color: var(--muted); font-size: 12px; }
		dl { display: grid; grid-template-columns: minmax(110px, .8fr) minmax(0, 1.5fr); margin: 0; }
		dt, dd { margin: 0; padding: 8px 0; border-top: 1px solid var(--line); }
		dt { color: var(--muted); font-size: 13px; }
		dd { overflow-wrap: anywhere; font-size: 13px; font-weight: 600; }
		.section { margin-bottom: 20px; }
		.search-tools { margin: 0 0 12px; }
		.finding-filters { display: flex; flex-wrap: wrap; align-items: end; gap: 10px; }
		.finding-filters > label { display: grid; gap: 4px; color: var(--muted); font-size: 12px; font-weight: 700; }
		.finding-filters select { min-width: 150px; padding: 9px 10px; border: 1px solid var(--line); border-radius: 4px; background: var(--paper); color: var(--ink); font: inherit; }
		.search-wrap { display: flex; align-items: center; gap: 9px; width: min(360px, 100%); }
		.search-wrap label { flex: 0 0 auto; color: var(--muted); font-size: 13px; font-weight: 700; }
		.search-wrap input {
			width: 100%;
			min-width: 0;
			padding: 10px 12px;
			border: 1px solid #c5d1c9;
			border-radius: 4px;
			background: var(--paper);
			color: var(--ink);
			font: inherit;
		}
		.search-wrap input:focus { outline: 3px solid #8fc4f2; outline-offset: 1px; }
		.result-count { color: var(--muted); font-size: 12px; white-space: nowrap; }
		.filter-actions { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; margin-top: 10px; }
		.sort-button { padding: 0; border: 0; background: transparent; color: inherit; font: inherit; font-weight: inherit; letter-spacing: inherit; text-align: left; text-transform: inherit; cursor: pointer; }
		.sort-button::after { content: " ↕"; color: var(--muted); }
		.sort-button[aria-sort="ascending"]::after { content: " ↑"; }
		.sort-button[aria-sort="descending"]::after { content: " ↓"; }
		.table-scroll { overflow-x: auto; border: 1px solid var(--line); border-radius: 5px; background: var(--paper); }
		table { width: 100%; border-collapse: collapse; text-align: left; }
		th, td { padding: 11px 13px; border-bottom: 1px solid var(--line); vertical-align: top; }
		th { background: var(--forest-soft); color: var(--ink); font-size: 11px; font-weight: 800; letter-spacing: .5px; text-transform: uppercase; }
		td { font-size: 13px; }
		tbody tr:last-child td { border-bottom: 0; }
		tbody tr:hover { background: var(--canvas); }
		.issue-table { min-width: 880px; }
		.resource-id { max-width: 390px; overflow-wrap: anywhere; font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 12px; }
		.status { display: inline-block; padding: 3px 8px; border-radius: 3px; background: var(--red-soft); color: var(--red); font-size: 11px; font-weight: 750; white-space: nowrap; }
		.status.missing { background: #fff1d9; color: #80530c; }
		.status.compliant { background: #e4f3e9; color: #245c47; }
		.empty-state { padding: 24px; color: var(--muted); text-align: center; }
		.multi-table { max-width: 760px; }
		.multi-table td:last-child, .multi-table th:last-child { width: 160px; text-align: right; }
		.group-row td { background: var(--forest-soft); color: var(--blue); font-weight: 750; }
		.footer { padding: 0 0 25px; color: var(--muted); font-size: 12px; }
		.footer-inner { display: flex; justify-content: space-between; gap: 16px; border-top: 1px solid var(--line); padding-top: 14px; }
		[hidden] { display: none !important; }
		.toolbar {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 12px;
			margin: 0 0 18px;
		}
		.menu-group { position: relative; }
		.menu-group summary {
			display: inline-flex;
			align-items: center;
			gap: 9px;
			min-height: 40px;
			padding: 8px 12px;
			border: 1px solid var(--line);
			border-radius: 5px;
			background: var(--paper);
			color: var(--ink);
			font-size: 13px;
			font-weight: 750;
			cursor: pointer;
			list-style: none;
		}
		.menu-group summary::-webkit-details-marker { display: none; }
		.menu-group summary::after {
			width: 7px;
			height: 7px;
			border-right: 1.5px solid currentColor;
			border-bottom: 1.5px solid currentColor;
			content: "";
			transform: rotate(45deg) translateY(-2px);
			transition: transform .15s ease;
		}
		.menu-group[open] summary::after { transform: rotate(225deg) translate(-1px, -1px); }
		.menu-group summary:hover, .menu-group[open] summary { border-color: var(--blue); }
		.menu-count {
			padding: 1px 7px;
			border-radius: 10px;
			background: var(--forest-soft);
			color: var(--muted);
			font-size: 11px;
		}
		.menu-panel {
			position: absolute;
			top: calc(100% + 7px);
			left: 0;
			z-index: 20;
			display: grid;
			min-width: 220px;
			padding: 6px;
			border: 1px solid var(--line);
			border-radius: 6px;
			background: var(--paper);
			box-shadow: 0 10px 28px rgb(16 42 73 / 16%);
		}
		.export-menu .menu-panel { right: 0; left: auto; min-width: 210px; }
		.menu-panel a {
			display: block;
			padding: 8px 10px;
			border-radius: 4px;
			color: var(--ink);
			font-size: 13px;
			text-decoration: none;
		}
		.menu-panel a:hover { background: var(--forest-soft); color: var(--blue); }
		.pagination {
			display: flex;
			align-items: center;
			justify-content: flex-end;
			gap: 10px;
			margin-top: 12px;
		}
		.pagination[hidden] { display: none; }
		.page-status { color: var(--muted); font-size: 12px; }
		.clear-search {
			padding: 9px 11px;
			border: 1px solid var(--line);
			border-radius: 4px;
			background: var(--paper);
			color: var(--ink);
			font: inherit;
			font-size: 12px;
			font-weight: 700;
			cursor: pointer;
		}
		.clear-search:hover { border-color: var(--blue); }
		@media (max-width: 900px) {
			.executive-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }
			.executive-summary { grid-column: 1 / -1; }
			.overview { grid-template-columns: 1fr; }
			.score-panel { min-height: 180px; }
		}
		@media (max-width: 640px) {
			.masthead-inner, main, .footer-inner { width: min(100% - 28px, 1400px); }
			.masthead-inner { padding: 17px 0 21px; }
			.brandline { margin-bottom: 20px; }
			.brand-tools { gap: 8px; }
			.run-date { display: none; }
			.title-row { align-items: start; }
			h1 { font-size: 25px; }
			.provider-chip { display: none; }
			main { padding-top: 17px; }
			.metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 7px; }
			.metric { min-height: 60px; padding: 8px 10px; }
			.metric-label { max-width: 105px; font-size: 9px; }
			.metric-value { font-size: 20px; }
			.detail-grid { grid-template-columns: 1fr; gap: 10px; }
			.executive-grid { grid-template-columns: 1fr; }
			.breakdown-grid { grid-template-columns: 1fr; }
			.history-metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
			.executive-summary { grid-column: auto; }
			.panel { padding: 16px; }
			.section-heading, .search-tools { align-items: flex-start; }
			.search-tools { flex-direction: column; }
			.finding-filters { align-items: stretch; width: 100%; }
			.finding-filters > label, .search-wrap { width: 100%; }
			.finding-filters select { width: 100%; }
			.filter-actions { align-items: flex-start; }
			.remediation-value-control { grid-template-columns: 1fr; }
			.footer-inner { flex-direction: column; gap: 5px; }
			.toolbar { align-items: center; }
			.menu-group summary { min-height: 42px; }
			.menu-panel { min-width: min(250px, calc(100vw - 28px)); }
			.export-menu .menu-panel { right: 0; }
		}
		@media print {
			body { background: #fff; }
			.masthead { print-color-adjust: exact; -webkit-print-color-adjust: exact; }
			.masthead-inner, main, .footer-inner { width: 100%; }
			.toolbar, .search-tools { display: none; }
			.panel, .metric, .score-panel, .table-scroll { break-inside: avoid; }
			.section { break-inside: avoid; }
		}
	</style>
</head>
<body>
	<header class="masthead">
		<div class="masthead-inner">
			<div class="brandline">
				<div class="brand">
					<img class="brand-logo" src="{{.LogoDataURI}}" alt="Yriser">
					<div class="brand-caption">Cloud tag governance</div>
				</div>
				<div class="brand-tools">
					<div class="run-date"><span class="run-label">Assessment date</span><br>{{.Assessment.StartedAt.Format "2006-01-02 15:04:05 MST"}}</div>
					<button class="theme-toggle" id="themeToggle" type="button" aria-label="Switch to dark theme" aria-pressed="false"><span class="theme-glyph" aria-hidden="true">◐</span><span id="themeLabel">Dark mode</span></button>
				</div>
			</div>
			<div class="title-row">
				<div>
					<p class="eyebrow">{{.Assessment.Provider}} / TAG AUDIT</p>
					<h1>Tag assessment report</h1>
					<p class="subtitle">Account {{.Assessment.AccountID}} · {{.Assessment.Region}}</p>
				</div>
				<span class="provider-chip">{{.Assessment.Provider}}</span>
			</div>
		</div>
	</header>

	<main>
		<div class="toolbar">
			<details class="menu-group">
				<summary>Jump to section</summary>
				<nav class="menu-panel" aria-label="Report sections"><a href="#overview">Overview</a><a href="#coverageHeading">Coverage</a><a href="#executiveHeading">Executive summary</a><a href="#rulesHeading">Rule coverage</a><a href="#serviceBreakdown">Service breakdown</a>{{if .Assessment.Exceptions}}<a href="#exceptionsHeading">Exceptions</a>{{end}}<a href="#remediationHeading">Remediation plan</a><a href="#issuesHeading">Findings</a><a href="#multiHeading">Multiple values</a></nav>
			</details>
			<details class="menu-group export-menu">
				<summary>Downloads <span class="menu-count">{{len .Exports}}</span></summary>
				<div class="menu-panel" aria-label="Download report exports">{{range .Exports}}<a href="{{.Href}}" download>{{.Label}}</a>{{end}}</div>
			</details>
		</div>
		<section class="overview" id="overview" aria-label="Assessment overview">
			<div class="score-panel">
				<div>
					<p class="panel-label">Yriser score</p>
					{{if .Assessment.Coverage.InventorySucceeded}}<p class="score-value">{{printf "%.2f" .Assessment.Score}}<span>%</span></p>
					<p class="score-caption">Overall tag compliance score</p>{{else}}<p class="score-value">N/A</p><p class="score-caption">Inventory failed; score is unavailable</p>{{end}}
				</div>
				<div>
					{{if .Assessment.Coverage.InventorySucceeded}}
					<progress max="100" value="{{printf "%.2f" .Assessment.Score}}" aria-label="Yriser score"></progress>
					<p class="score-foot">{{.Assessment.CorrectTags}} correctly tagged out of {{.Assessment.TotalTags}} tag checks</p>
					<details class="score-method">
						<summary>How the Yriser score is calculated</summary>
						<p><code>Score = 100 × compliant configured tag checks ÷ total tag checks</code></p>
						<p>The total includes observed tag entries and each missing required tag. Invalid values and missing tags reduce the score. Unconfigured tags are recorded as other tags and are also included in the total.</p>
					</details>
					{{end}}
				</div>
			</div>
			<div class="metrics" aria-label="Assessment metrics">
				<article class="metric"><p class="metric-label">Resources scanned</p><p class="metric-value">{{.Assessment.TotalResources}}</p></article>
				<article class="metric"><p class="metric-label">Total tag checks</p><p class="metric-value">{{.Assessment.TotalTags}}</p></article>
				<article class="metric good"><p class="metric-label">Correctly tagged</p><p class="metric-value">{{.Assessment.CorrectTags}}</p></article>
				<article class="metric error"><p class="metric-label">Value errors</p><p class="metric-value">{{.Assessment.TagErrors}}</p></article>
				<article class="metric"><p class="metric-label">Other tags</p><p class="metric-value">{{.Assessment.OtherTags}}</p></article>
				<article class="metric error"><p class="metric-label">Missing required tags</p><p class="metric-value">{{.Assessment.MissingTags}}</p></article>
				<article class="metric error"><p class="metric-label">Resources without tags</p><p class="metric-value">{{.Assessment.WithoutTags}}</p></article>
			</div>
		</section>

		<section class="section panel" aria-labelledby="coverageHeading">
			<div class="section-heading"><div><h2 id="coverageHeading">Assessment coverage</h2><p class="section-note">Inventory source: {{.Assessment.Coverage.Source}} · Status: {{.Assessment.Coverage.Status}}</p></div></div>
			<p>{{.Assessment.Coverage.ResourcesEvaluated}} of {{.Assessment.Coverage.ResourcesReturned}} resources returned by inventory were evaluated. {{.Assessment.Coverage.ExcludedChecks}} checks were excluded by service policy and {{.Assessment.Coverage.ExemptedChecks}} checks were covered by active exceptions.</p>
			{{if .Assessment.Coverage.Services}}<p>Services observed: {{range $index, $service := .Assessment.Coverage.Services}}{{if $index}}, {{end}}{{$service}}{{end}}</p>{{end}}
			{{if .Assessment.Coverage.Failure}}<p class="remediation-warning">Inventory failed: {{.Assessment.Coverage.Failure}}</p>{{end}}
			{{range .Assessment.Coverage.Limitations}}<p class="section-note">Coverage limitation: {{.}}</p>{{end}}
		</section>

		<section class="executive-grid" aria-labelledby="executiveHeading">
			<article class="executive-summary">
				<h2 id="executiveHeading">Executive summary</h2>
				<p>{{.ExecutiveSummary}}</p>
				{{if .Assessment.Coverage.InventorySucceeded}}<span class="risk-badge {{.RiskClass}}">{{.RiskLabel}} risk</span>{{else}}<span class="risk-badge {{.RiskClass}}">Assessment incomplete</span>{{end}}
			</article>
			{{if .Assessment.Coverage.InventorySucceeded}}
			<article class="action-card high"><span>Value violations</span><strong>{{.Assessment.TagErrors}}</strong></article>
			<article class="action-card medium"><span>Missing required tags</span><strong>{{.Assessment.MissingTags}}</strong></article>
			<article class="action-card low"><span>Unconfigured tags</span><strong>{{.Assessment.OtherTags}}</strong></article>
			{{end}}
		</section>

		{{if .Assessment.History}}
		<section class="panel history-panel" aria-labelledby="historyHeading">
			<div class="section-heading">
				<div><h2 id="historyHeading">Comparison with previous assessment</h2><p class="section-note">Same AWS account, region and provider</p></div>
				{{if .Assessment.History.HasPrevious}}<span class="result-count">Previous run: {{.Assessment.History.PreviousAt.Format "2006-01-02 15:04 MST"}}</span>{{end}}
			</div>
			{{if .Assessment.History.HasPrevious}}
			<div class="history-metrics">
				<div class="history-metric"><span>Previous score</span><strong>{{printf "%.2f" .Assessment.History.PreviousScore}}%</strong></div>
				<div class="history-metric"><span>Score change</span><strong class="{{if gt .Assessment.History.ScoreDelta 0.0}}delta-positive{{else if lt .Assessment.History.ScoreDelta 0.0}}delta-negative{{end}}">{{printf "%+.2f" .Assessment.History.ScoreDelta}} pts</strong></div>
				<div class="history-metric"><span>Resolved findings</span><strong>{{.Assessment.History.ResolvedFindings}}</strong></div>
				<div class="history-metric"><span>New / persistent findings</span><strong>{{.Assessment.History.NewFindings}} / {{.Assessment.History.PersistentFindings}}</strong></div>
			</div>
			{{else}}
			<p class="section-note">This is the first stored assessment for this account and region. Future runs will show score and finding changes here.</p>
			{{end}}
			{{if .Assessment.History.Trend}}
			<div class="table-scroll">
				<table>
					<caption>Last 10 assessments for this account and region</caption>
					<thead><tr><th>Assessment time</th><th>Score</th><th>Findings</th></tr></thead>
					<tbody>{{range .Assessment.History.Trend}}<tr><td>{{.At.Format "2006-01-02 15:04 MST"}}</td><td>{{printf "%.2f" .Score}}%</td><td>{{.Findings}}</td></tr>{{end}}</tbody>
				</table>
			</div>
			{{end}}
		</section>
		{{end}}

		<section class="section" aria-labelledby="rulesHeading">
			<div class="section-heading"><div><h2 id="rulesHeading">Tag rule coverage</h2><p class="section-note">Configured policy, observed usage and compliance</p></div></div>
			<div class="table-scroll">
				<table class="rule-table">
					<thead><tr><th>Tag key</th><th>Severity</th><th>Policy</th><th>Allowed values</th><th>Observed</th><th>Compliant</th><th>Findings</th><th>Exempted</th><th>Score</th><th>Status</th></tr></thead>
					<tbody>
						{{range .RuleSummary}}<tr>
							<td><strong>{{.Key}}</strong>{{if .Description}}<br><span class="section-note">{{.Description}}</span>{{end}}</td>
							<td><span class="severity severity-{{.Severity}}">{{.Severity}}</span></td>
							<td>{{if eq .Policy "Fixed values"}}<span class="policy-fixed">{{.Policy}}</span>{{else}}<span class="policy-flexible">{{.Policy}}</span>{{end}}</td>
							<td>{{.AllowedValues}}{{if .Validation}}<br><span class="section-note">{{.Validation}}</span>{{end}}</td><td>{{.Observed}}</td><td>{{.Compliant}}</td><td>{{.Findings}}</td><td>{{.Exempted}}</td><td>{{if $.Assessment.Coverage.InventorySucceeded}}{{printf "%.2f" .Score}}%{{else}}N/A{{end}}</td>
							<td><span class="status {{.StatusClass}}">{{.Status}}</span></td>
						</tr>{{else}}<tr><td colspan="10" class="empty-state">No tagging rules configured.</td></tr>{{end}}
					</tbody>
				</table>
			</div>
		</section>

		<section class="section" id="serviceBreakdown" aria-label="Assessment breakdown">
			<article class="panel">
				<div class="section-heading"><div><h2>Compliance by AWS service</h2><p class="section-note">Configured and unconfigured tag impact</p></div></div>
				<div class="table-scroll">
					<table>
						<thead><tr><th>Service</th><th>Resources</th><th>Compliant</th><th>Violations</th><th>Missing</th><th>Other</th><th>Exempted</th><th>Score</th></tr></thead>
						<tbody>{{range .ServiceSummary}}<tr><td><strong>{{.Service}}</strong></td><td>{{.Resources}}</td><td>{{.Compliant}}</td><td>{{.Violations}}</td><td>{{.Missing}}</td><td>{{.Other}}</td><td>{{.Exempted}}</td><td>{{printf "%.2f" .Score}}%</td></tr>{{else}}<tr><td colspan="8" class="empty-state">No service data available.</td></tr>{{end}}</tbody>
					</table>
				</div>
			</article>
		</section>

		{{if .Assessment.Exceptions}}
		<section class="section panel" aria-labelledby="exceptionsHeading">
			<div class="section-heading"><div><h2 id="exceptionsHeading">Tagging exceptions</h2><p class="section-note">{{.Assessment.ExemptedChecks}} checks exempted from this assessment. Exceptions expire on the configured date.</p></div></div>
			<div class="table-scroll"><table>
				<thead><tr><th>Resource ARN</th><th>Tag key</th><th>Reason</th><th>Expires on</th><th>Status</th><th>Applied checks</th></tr></thead>
				<tbody>{{range .Assessment.Exceptions}}<tr><td>{{.ResourceARN}}</td><td>{{.TagKey}}</td><td>{{.Reason}}</td><td>{{.ExpiresOn}}</td><td>{{.Status}}</td><td>{{.AppliedTo}}</td></tr>{{end}}</tbody>
			</table></div>
		</section>
		{{end}}

		<section class="section panel" id="remediationPlan" aria-labelledby="remediationHeading">
			<div class="section-heading"><div><h2 id="remediationHeading">Remediation plan</h2><p class="section-note">Ordered by configured severity, then by number of findings. Resource totals can overlap between tag rules.</p></div></div>
			<div class="remediation-list">
				{{range .RemediationPlan}}
				<article class="remediation-item">
					<span class="remediation-number" aria-label="Priority {{.Number}}">{{.Number}}</span>
					<div>
						<h3 class="remediation-title"><span>{{.Title}}</span><span class="severity severity-{{.Severity}}">{{.Severity}}</span></h3>
						<p class="remediation-summary">{{.Summary}}</p>
						<div class="remediation-meta"><span>{{.FindingCount}} finding(s)</span><span>{{.AffectedResources}} affected resource(s)</span><span>Services: {{.Services}}</span></div>
						<details class="remediation-details">
							<summary>View remediation steps and AWS CLI commands</summary>
							<ol class="remediation-steps">{{range .Steps}}<li>{{.}}</li>{{end}}</ol>
							<p class="remediation-warning">{{.ValueGuidance}}</p>
							<p class="remediation-verification"><strong>Verify:</strong> {{.Verification}}</p>
							<h4>AWS CLI commands</h4>
							<p class="remediation-warning">{{.CommandWarning}}</p>
							{{if gt .Unaddressable 0}}<p class="remediation-warning">{{.Unaddressable}} affected resource(s) had no command generated because their identifiers are not AWS ARNs.</p>{{end}}
							{{range .Commands}}
							{{$command := .}}
							<details class="remediation-cli">
								<summary>{{.ResourceID}}</summary>
								<div class="remediation-value-control">
									<label for="{{.CommandID}}-value">Tag value for this resource</label>
									{{if .AllowedValues}}
									<select class="remediation-value" id="{{.CommandID}}-value" data-command-target="{{.CommandID}}" data-tag-key="{{.TagKey}}">
										<option value="">Choose an allowed value...</option>
										{{range .AllowedValues}}<option value="{{.}}" {{if eq . $command.SelectedValue}}selected{{end}}>{{.}}</option>{{end}}
									</select>
									{{else}}
									<input class="remediation-value" id="{{.CommandID}}-value" data-command-target="{{.CommandID}}" data-tag-key="{{.TagKey}}" type="text" value="{{.SelectedValue}}" placeholder="{{.ValuePlaceholder}}" autocomplete="off">
									{{end}}
								</div>
								<div class="remediation-command-header">
									<button class="copy-command" type="button" data-copy-target="{{.CommandID}}" {{if not .SelectedValue}}disabled{{end}}>Copy command</button>
									<span class="copy-status" aria-live="polite"></span>
								</div>
								<pre><code id="{{.CommandID}}" data-template="{{.CommandTemplate}}">{{.Command}}</code></pre>
							</details>
							{{else}}<p class="remediation-warning">No command could be generated because the affected resource identifiers are not AWS ARNs.</p>{{end}}
						</details>
					</div>
				</article>
				{{else}}<p class="empty-state">No rule-based remediation actions are required.</p>{{end}}
			</div>
		</section>

		<section class="detail-grid" aria-label="Report and identity details">
			<article class="panel">
				<div class="section-heading"><h2>Report information</h2><p class="section-note">Run configuration</p></div>
				<dl>
					<dt>Version</dt><dd>{{.Version}}</dd>
					<dt>Parameters used</dt><dd>-{{.Assessment.Provider}} -{{.Assessment.AccountID}} -{{.Assessment.Region}}</dd>
					<dt>Resources scanned</dt><dd>{{.Assessment.TotalResources}}</dd>
					<dt>Tagging rules</dt><dd>{{.Assessment.TagRules}}</dd>
					<dt>Unique tags</dt><dd>{{len .Assessment.FixedTagKeys}}</dd>
					<dt>Multiple-value tags</dt><dd>{{len .Assessment.FlexibleTagKeys}}</dd>
				</dl>
			</article>
			<article class="panel">
				<div class="section-heading"><h2>Assessment identity</h2><p class="section-note">Cloud principal</p></div>
				<dl>
					<dt>Account ID</dt><dd>{{.Assessment.AccountID}}</dd>
					<dt>API region</dt><dd>{{.Assessment.Region}}</dd>
					<dt>User ID</dt><dd>{{.Assessment.UserID}}</dd>
					<dt>Caller identity ARN</dt><dd>{{.Assessment.ARN}}</dd>
				</dl>
			</article>
		</section>

		<section class="section" aria-labelledby="issuesHeading">
			<div class="section-heading">
				<div><h2 id="issuesHeading">Tag assessment details</h2><p class="section-note">Findings and correctly tagged resources</p></div>
				<span class="result-count" id="issueCount" aria-live="polite">{{len .Issues}} findings</span>
			</div>
			<div class="search-tools">
				<div class="finding-filters">
					<div class="search-wrap"><label for="issueSearch">Filter tag checks</label><input id="issueSearch" type="search" placeholder="Key, value, resource, account..." autocomplete="off"></div>
					<label>Assessment result
						<select id="typeFilter"><option value="finding" selected>Findings only</option><option value="compliant">Correctly tagged</option><option value="invalid">Invalid value</option><option value="missing">Missing required tag</option><option value="untagged">Untagged resource</option><option value="">All results</option></select>
					</label>
					<label>Tag key
						<select id="tagFilter"><option value="">All tag keys</option>{{range .TagFilters}}<option value="{{.}}">{{.}}</option>{{end}}</select>
					</label>
					<label>AWS service
						<select id="serviceFilter"><option value="">All services</option>{{range .ServiceFilters}}<option value="{{.}}">{{.}}</option>{{end}}</select>
					</label>
					<button class="clear-search" id="clearSearch" type="button">Clear filters</button>
				</div>
				<div class="filter-actions">
					<p class="result-count">Filter and sort the results below. Exports include all matching rows.</p>
					<div><button class="clear-search" id="downloadFilteredCSV" type="button">Download filtered CSV</button> <button class="clear-search" id="downloadFilteredJSON" type="button">Download filtered JSON</button></div>
				</div>
			</div>
			<div class="table-scroll">
				<table class="issue-table">
					<thead><tr><th><button class="sort-button" data-sort-index="0" type="button">Assessment time</button></th><th><button class="sort-button" data-sort-index="1" type="button">Type</button></th><th><button class="sort-button" data-sort-index="2" type="button">Tag key</button></th><th><button class="sort-button" data-sort-index="3" type="button">Tag value</button></th><th><button class="sort-button" data-sort-index="4" type="button">Resource ID</button></th><th><button class="sort-button" data-sort-index="5" type="button">Account ID</button></th><th><button class="sort-button" data-sort-index="6" type="button">Region</button></th></tr></thead>
					<tbody id="issueRows">
						{{range .Issues}}
						<tr class="issue-row" data-type="{{.Type}}" data-tag="{{.TagKey}}" data-service="{{.Service}}">
							<td>{{.AssessmentStartTime}}</td>
							<td>{{if eq .Type "untagged"}}<span class="status missing">Untagged resource</span>{{else if eq .Type "missing"}}<span class="status missing">Missing tag</span>{{else}}<span class="status">Invalid value</span>{{end}}</td>
							<td>{{.TagKey}}</td><td>{{.TagValue}}</td><td class="resource-id">{{.ResourceID}}</td><td>{{.AccountID}}</td><td>{{.Region}}</td>
						</tr>
						{{else}}
						{{if not $.CompliantChecks}}
						<tr id="noFindings"><td colspan="7" class="empty-state">No tag findings for this assessment.</td></tr>
						{{end}}
						{{end}}
						{{range .CompliantChecks}}
						<tr class="issue-row" data-type="compliant" data-tag="{{.TagKey}}" data-service="{{.Service}}">
							<td>{{.AssessmentStartTime}}</td>
							<td><span class="status compliant">Correctly tagged</span></td>
							<td>{{.TagKey}}</td><td>{{.TagValue}}</td><td class="resource-id">{{.ResourceID}}</td><td>{{.AccountID}}</td><td>{{.Region}}</td>
						</tr>
						{{end}}
					</tbody>
				</table>
			</div>
			<div class="pagination" id="issuePagination" aria-label="Assessment result pages" hidden>
				<button class="clear-search" id="previousPage" type="button" aria-label="Previous page">Previous</button>
				<span class="page-status" id="pageStatus" aria-live="polite"></span>
				<button class="clear-search" id="nextPage" type="button" aria-label="Next page">Next</button>
			</div>
			<p class="empty-state" id="noMatches" hidden>No assessment results match these filters.</p>
		</section>

		<section class="section" aria-labelledby="multiHeading">
			<div class="section-heading"><div><h2 id="multiHeading">Multiple tag values</h2><p class="section-note">Observed values for tags without a fixed allowed-value list</p></div></div>
			<div class="table-scroll multi-table">
				<table>
					<thead><tr><th>Tag value</th><th>Occurrences</th></tr></thead>
					<tbody>
						{{range .Multi}}
						<tr class="group-row"><td colspan="2">{{.Section}}</td></tr>
						{{range .Values}}<tr><td>{{.Value}}</td><td>{{.Count}}</td></tr>{{else}}<tr><td colspan="2" class="section-note">No values observed</td></tr>{{end}}
						{{else}}
						<tr><td colspan="2" class="empty-state">No multiple-value tag rules configured.</td></tr>
						{{end}}
					</tbody>
				</table>
			</div>
		</section>
	</main>

	<footer class="footer"><div class="footer-inner"><span>Yriser {{.Version}}</span><span>Generated {{.Assessment.StartedAt.Format "2006-01-02 15:04:05 MST"}}</span></div></footer>
	<script>
		const reportMenus = Array.from(document.querySelectorAll(".menu-group"));
		document.addEventListener("click", function (event) {
			const target = event.target instanceof Element ? event.target : null;
			reportMenus.forEach(function (menu) {
				if (!target || !menu.contains(target) || target.closest("a")) menu.open = false;
			});
		});
		document.addEventListener("keydown", function (event) {
			if (event.key !== "Escape") return;
			reportMenus.forEach(function (menu) {
				if (!menu.open) return;
				menu.open = false;
				menu.querySelector("summary").focus();
			});
		});
		const root = document.documentElement;
		const themeToggle = document.getElementById("themeToggle");
		const themeLabel = document.getElementById("themeLabel");
		function setTheme(theme) {
			root.dataset.theme = theme;
			const isDark = theme === "dark";
			themeToggle.setAttribute("aria-pressed", String(isDark));
			themeToggle.setAttribute("aria-label", isDark ? "Switch to light theme" : "Switch to dark theme");
			themeLabel.textContent = isDark ? "Light mode" : "Dark mode";
		}
		let savedTheme = "";
		try { savedTheme = localStorage.getItem("yriser-theme") || ""; } catch (_) {}
		if (savedTheme === "dark" || savedTheme === "light") {
			setTheme(savedTheme);
		} else {
			setTheme(window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
		}
		themeToggle.addEventListener("click", function () {
			const theme = root.dataset.theme === "dark" ? "light" : "dark";
			setTheme(theme);
			try { localStorage.setItem("yriser-theme", theme); } catch (_) {}
		});
		document.querySelectorAll(".copy-command").forEach(function (button) {
			button.addEventListener("click", async function () {
				const command = document.getElementById(button.dataset.copyTarget);
				const status = button.parentElement.querySelector(".copy-status");
				const originalLabel = "Copy command";
				try {
					if (navigator.clipboard && window.isSecureContext) {
						try {
							await navigator.clipboard.writeText(command.textContent);
						} catch (_) {
							copyWithTemporaryInput(command.textContent);
						}
					} else {
						copyWithTemporaryInput(command.textContent);
					}
					button.textContent = "Copied!";
					status.textContent = "Command copied to clipboard.";
				} catch (error) {
					button.textContent = originalLabel;
					status.textContent = "Copy failed. Select the command and copy it manually.";
				}
				window.setTimeout(function () {
					button.textContent = originalLabel;
					status.textContent = "";
				}, 2500);
			});
		});
		function copyWithTemporaryInput(value) {
			const temporaryInput = document.createElement("textarea");
			temporaryInput.value = value;
			temporaryInput.setAttribute("readonly", "");
			temporaryInput.style.position = "fixed";
			temporaryInput.style.opacity = "0";
			document.body.appendChild(temporaryInput);
			temporaryInput.select();
			const copied = document.execCommand("copy");
			temporaryInput.remove();
			if (!copied) throw new Error("Clipboard copy was denied");
		}
		function shellQuote(value) {
			return "'" + value.replaceAll("'", "'\"'\"'") + "'";
		}
		function updateRemediationCommand(control) {
			const command = document.getElementById(control.dataset.commandTarget);
			const copyButton = control.closest(".remediation-cli").querySelector(".copy-command");
			const value = control.value;
			const displayValue = value || (control.tagName === "SELECT" ? "SELECT_ALLOWED_VALUE" : "REPLACE_WITH_MEANINGFUL_VALUE");
			const tagsArgument = shellQuote(JSON.stringify({[control.dataset.tagKey]: displayValue}));
			command.textContent = command.dataset.template.replace("__YRISER_TAGS_ARGUMENT__", tagsArgument);
			copyButton.disabled = value.trim() === "";
		}
		document.querySelectorAll(".remediation-value").forEach(function (control) {
			control.addEventListener("input", function () { updateRemediationCommand(control); });
			control.addEventListener("change", function () { updateRemediationCommand(control); });
			updateRemediationCommand(control);
		});

		const issueSearch = document.getElementById("issueSearch");
		const issueRows = Array.from(document.querySelectorAll(".issue-row"));
		const issueCount = document.getElementById("issueCount");
		const noMatches = document.getElementById("noMatches");
		const clearSearch = document.getElementById("clearSearch");
		const typeFilter = document.getElementById("typeFilter");
		const tagFilter = document.getElementById("tagFilter");
		const serviceFilter = document.getElementById("serviceFilter");
		const issuePagination = document.getElementById("issuePagination");
		const pageStatus = document.getElementById("pageStatus");
		const previousPage = document.getElementById("previousPage");
		const nextPage = document.getElementById("nextPage");
		const pageSize = 25;
		let currentPage = 1;
		let filteredRows = [];
		function renderIssuePage() {
			const pageCount = Math.max(1, Math.ceil(filteredRows.length / pageSize));
			currentPage = Math.min(currentPage, pageCount);
			const firstIndex = (currentPage - 1) * pageSize;
			const lastIndex = Math.min(firstIndex + pageSize, filteredRows.length);
			const currentRows = new Set(filteredRows.slice(firstIndex, lastIndex));
			issueRows.forEach(function (row) { row.hidden = !currentRows.has(row); });
			issuePagination.hidden = filteredRows.length <= pageSize;
			previousPage.disabled = currentPage <= 1;
			nextPage.disabled = currentPage >= pageCount;
			pageStatus.textContent = filteredRows.length === 0
				? ""
				: "Page " + currentPage + " of " + pageCount + " · Showing " + (firstIndex + 1) + "–" + lastIndex + " of " + filteredRows.length;
		}
		function applyFindingFilters() {
			const query = issueSearch.value.trim().toLocaleLowerCase();
			filteredRows = [];
			issueRows.forEach(function (row) {
				const matches = row.innerText.toLocaleLowerCase().includes(query)
					&& (typeFilter.value === "finding" ? row.dataset.type !== "compliant" : (!typeFilter.value || row.dataset.type === typeFilter.value))
					&& (!tagFilter.value || row.dataset.tag === tagFilter.value)
					&& (!serviceFilter.value || row.dataset.service === serviceFilter.value);
				if (matches) filteredRows.push(row);
			});
			const itemLabel = typeFilter.value === "finding" ? " finding" : " result";
			issueCount.textContent = filteredRows.length + itemLabel + (filteredRows.length === 1 ? "" : "s");
			noMatches.hidden = filteredRows.length !== 0;
			currentPage = 1;
			renderIssuePage();
		}
		[issueSearch, typeFilter, tagFilter, serviceFilter].forEach(function (control) {
			control.addEventListener("input", applyFindingFilters);
			control.addEventListener("change", applyFindingFilters);
		});
		clearSearch.addEventListener("click", function () {
			issueSearch.value = "";
			typeFilter.value = "";
			tagFilter.value = "";
			serviceFilter.value = "";
			applyFindingFilters();
			issueSearch.focus();
		});
		let sortIndex = -1;
		let sortAscending = true;
		document.querySelectorAll(".sort-button").forEach(function (button) {
			button.addEventListener("click", function () {
				const nextIndex = Number(button.dataset.sortIndex);
				sortAscending = sortIndex === nextIndex ? !sortAscending : true;
				sortIndex = nextIndex;
				document.querySelectorAll(".sort-button").forEach(function (item) {
					item.removeAttribute("aria-sort");
				});
				button.setAttribute("aria-sort", sortAscending ? "ascending" : "descending");
				const collator = new Intl.Collator(undefined, {numeric: true, sensitivity: "base"});
				issueRows.sort(function (left, right) {
					const comparison = collator.compare(
						left.cells[sortIndex].innerText.trim(),
						right.cells[sortIndex].innerText.trim()
					);
					return sortAscending ? comparison : -comparison;
				});
				issueRows.forEach(function (row) { row.parentElement.appendChild(row); });
				applyFindingFilters();
			});
		});
		function downloadFiltered(format) {
			const headers = Array.from(document.querySelectorAll(".issue-table thead th"), function (cell) {
				return cell.innerText.trim();
			});
			const rows = filteredRows.map(function (row) {
				return Array.from(row.cells, function (cell) { return cell.innerText.trim(); });
			});
			let contents;
			let mimeType;
			let extension;
			if (format === "json") {
				contents = JSON.stringify(rows.map(function (row) {
					return Object.fromEntries(headers.map(function (header, index) { return [header, row[index]]; }));
				}), null, 2);
				mimeType = "application/json";
				extension = "json";
			} else {
				const escapeCSV = function (value) { return '"' + value.replaceAll('"', '""') + '"'; };
				contents = [headers, ...rows].map(function (row) { return row.map(escapeCSV).join(","); }).join("\r\n");
				mimeType = "text/csv;charset=utf-8";
				extension = "csv";
			}
			const link = document.createElement("a");
			const objectURL = URL.createObjectURL(new Blob([contents], {type: mimeType}));
			link.href = objectURL;
			link.download = "yriser-filtered-findings." + extension;
			link.click();
			setTimeout(function () { URL.revokeObjectURL(objectURL); }, 1000);
		}
		document.getElementById("downloadFilteredCSV").addEventListener("click", function () { downloadFiltered("csv"); });
		document.getElementById("downloadFilteredJSON").addEventListener("click", function () { downloadFiltered("json"); });
		previousPage.addEventListener("click", function () {
			if (currentPage > 1) {
				currentPage--;
				renderIssuePage();
			}
		});
		nextPage.addEventListener("click", function () {
			if (currentPage < Math.ceil(filteredRows.length / pageSize)) {
				currentPage++;
				renderIssuePage();
			}
		});
		applyFindingFilters();
	</script>
</body>
</html>
`

func WriteReports(directory, runTimestamp string, assessment Assessment, config Config, options ReportOptions) (ReportFiles, error) {
	if assessment.Coverage.Status == "" {
		assessment.Coverage.Status = "complete"
		assessment.Coverage.InventorySucceeded = true
		assessment.Coverage.ResourcesReturned = assessment.TotalResources
		assessment.Coverage.ResourcesEvaluated = assessment.TotalResources
	}
	base := fmt.Sprintf("yriser-%s-%s-%s", safeFilenamePart(assessment.AccountID), runTimestamp, safeFilenamePart(assessment.Region))
	files := ReportFiles{
		CSV:         filepath.Join(directory, "csv", base+".csv"),
		MultiCSV:    filepath.Join(directory, "csv", "mul-"+base+".csv"),
		HTML:        filepath.Join(directory, "html", base+".html"),
		JSON:        filepath.Join(directory, "json", base+".json"),
		MultiJSON:   filepath.Join(directory, "json", "mul-"+base+".json"),
		SummaryJSON: filepath.Join(directory, "json", "summary-"+base+".json"),
	}
	if options.CSV || options.HTML || options.JSON {
		if err := writeCSV(files.CSV, assessment.Issues); err != nil {
			return ReportFiles{}, err
		}
		if err := writeMultiCSV(files.MultiCSV, config, assessment.MultiValueCounts); err != nil {
			return ReportFiles{}, err
		}
	}
	if options.JSON {
		if err := writeJSON(files.JSON, assessment.Issues); err != nil {
			return ReportFiles{}, err
		}
		if err := writeMultiJSON(files.MultiJSON, config, assessment.MultiValueCounts); err != nil {
			return ReportFiles{}, err
		}
		if err := writeJSON(files.SummaryJSON, assessmentSummary(assessment)); err != nil {
			return ReportFiles{}, err
		}
	}
	if options.HTML {
		exports := make([]htmlExport, 0, 5)
		for _, export := range []struct {
			enabled bool
			label   string
			path    string
		}{
			{options.CSV, "CSV details", files.CSV},
			{options.CSV, "CSV multiple values", files.MultiCSV},
			{options.JSON, "JSON details", files.JSON},
			{options.JSON, "JSON multiple values", files.MultiJSON},
			{options.JSON, "JSON summary", files.SummaryJSON},
		} {
			if !export.enabled {
				continue
			}
			href, err := filepath.Rel(filepath.Dir(files.HTML), export.path)
			if err != nil {
				return ReportFiles{}, err
			}
			exports = append(exports, htmlExport{Label: export.label, Href: href})
		}
		if err := writeHTML(files.HTML, assessment, config, exports); err != nil {
			return ReportFiles{}, err
		}
	}
	if !options.CSV {
		_ = os.Remove(files.CSV)
		_ = os.Remove(files.MultiCSV)
	}
	return files, nil
}

func writeCSV(path string, rows []ReportRow) error {
	return writeCSVRows(path, func(writer *csv.Writer) error {
		for _, row := range rows {
			if err := writer.Write([]string{row.AssessmentStartTime, row.TagKey, row.TagValue, row.ResourceID, row.AccountID, row.Region}); err != nil {
				return err
			}
		}
		return nil
	})
}

func writeMultiCSV(path string, config Config, values []MultiValueCount) error {
	return writeCSVRows(path, func(writer *csv.Writer) error {
		for _, rule := range config.Rules {
			if !rule.Flexible {
				continue
			}
			if err := writer.Write([]string{rule.Key + "_list:"}); err != nil {
				return err
			}
			for _, value := range values {
				if value.Section != rule.Key+"_list:" {
					continue
				}
				if err := writer.Write([]string{value.Value, strconv.Itoa(value.Count)}); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func writeCSVRows(path string, write func(*csv.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	writer := csv.NewWriter(file)
	writeErr := write(writer)
	writer.Flush()
	if writeErr == nil {
		writeErr = writer.Error()
	}
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("could not write %s: %w", path, writeErr)
	}
	if closeErr != nil {
		return closeErr
	}
	return nil
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(data, '\n'))
}

func writeMultiJSON(path string, config Config, values []MultiValueCount) error {
	rows := []multiJSONRow{}
	for _, rule := range config.Rules {
		if !rule.Flexible {
			continue
		}
		rows = append(rows, multiJSONRow{TagValue: rule.Key + "_list:"})
		for _, value := range values {
			if value.Section != rule.Key+"_list:" {
				continue
			}
			count := value.Count
			rows = append(rows, multiJSONRow{TagValue: value.Value, Number: &count})
		}
	}
	return writeJSON(path, rows)
}

func writeHTML(path string, assessment Assessment, config Config, exports []htmlExport) error {
	reportTemplate, err := template.New("report").Parse(reportHTML)
	if err != nil {
		return err
	}
	multiSections := make([]htmlMultiSection, 0, len(assessment.FlexibleTagKeys))
	for _, key := range assessment.FlexibleTagKeys {
		section := htmlMultiSection{Section: key + "_list:"}
		for _, value := range assessment.MultiValueCounts {
			if value.Section == section.Section {
				section.Values = append(section.Values, value)
			}
		}
		multiSections = append(multiSections, section)
	}

	issues := make([]htmlIssue, 0, len(assessment.Issues))
	compliantChecks := make([]htmlIssue, 0, assessment.CorrectTags)
	tagFilterSet := make(map[string]struct{})
	serviceFilterSet := make(map[string]struct{})
	for _, issue := range assessment.Issues {
		issueType := "invalid"
		if issue.TagKey == "without tag" {
			issueType = "untagged"
		} else if issue.TagValue == "missing" {
			issueType = "missing"
		}
		service := resourceService(issue.ResourceID)
		issues = append(issues, htmlIssue{
			AssessmentStartTime: issue.AssessmentStartTime,
			TagKey:              issue.TagKey,
			TagValue:            issue.TagValue,
			ResourceID:          issue.ResourceID,
			AccountID:           issue.AccountID,
			Region:              issue.Region,
			Service:             service,
			Type:                issueType,
		})
		if issueType != "untagged" {
			tagFilterSet[issue.TagKey] = struct{}{}
		}
		serviceFilterSet[service] = struct{}{}
	}
	for _, check := range assessment.TagChecks {
		if !check.Valid || check.Exempted {
			continue
		}
		rule, configured := findRule(config.Rules, check.Key)
		service := resourceService(check.ResourceID)
		if !configured || !ruleAppliesToService(rule, service) {
			continue
		}
		compliantChecks = append(compliantChecks, htmlIssue{
			AssessmentStartTime: assessment.StartedAt.Format(time.RFC3339),
			TagKey:              check.Key,
			TagValue:            check.Value,
			ResourceID:          check.ResourceID,
			AccountID:           assessment.AccountID,
			Region:              assessment.Region,
			Service:             service,
			Type:                "compliant",
		})
		tagFilterSet[check.Key] = struct{}{}
		serviceFilterSet[service] = struct{}{}
	}
	tagFilters := sortedSetValues(tagFilterSet)
	serviceFilters := sortedSetValues(serviceFilterSet)

	ruleSummary := make([]htmlRuleSummary, 0, len(config.Rules))
	for _, rule := range config.Rules {
		observed, compliant, findings, missing, exempted := 0, 0, 0, 0, 0
		for _, check := range assessment.TagChecks {
			if check.Key != rule.Key || !ruleAppliesToService(rule, resourceService(check.ResourceID)) {
				continue
			}
			if check.Exempted {
				exempted++
				continue
			}
			observed++
			if check.Valid {
				compliant++
			} else {
				findings++
			}
		}
		for _, issue := range assessment.Issues {
			if issue.TagKey == rule.Key && issue.TagValue == "missing" && ruleAppliesToService(rule, resourceService(issue.ResourceID)) {
				missing++
				findings++
			}
		}
		policy := "Flexible values"
		allowedValues := "Any non-empty value"
		if !rule.Flexible {
			policy = "Fixed values"
			allowedValues = "None configured"
			if len(rule.AllowedValues) > 0 {
				allowedValues = strings.Join(rule.AllowedValues, ", ")
			}
		}
		status, statusClass := "Compliant", "compliant"
		if !assessment.Coverage.InventorySucceeded {
			status, statusClass = "Not assessed", ""
		} else if findings > 0 {
			status, statusClass = "Action required", ""
		}
		severity := rule.Severity
		if severity == "" {
			severity = "medium"
		}
		ruleScore := float64(100)
		ruleTotal := compliant + findings
		if ruleTotal > 0 {
			ruleScore = float64(compliant) * 100 / float64(ruleTotal)
		}
		ruleSummary = append(ruleSummary, htmlRuleSummary{
			Key: rule.Key, Description: rule.Description, Severity: severity,
			Policy: policy, AllowedValues: allowedValues, Validation: ruleValidation(rule),
			Observed: observed, Compliant: compliant, Findings: findings,
			Missing: missing, Exempted: exempted, Score: ruleScore, Status: status, StatusClass: statusClass,
		})
	}

	severityRank := map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3}
	sort.Slice(ruleSummary, func(i, j int) bool {
		left, right := severityRank[ruleSummary[i].Severity], severityRank[ruleSummary[j].Severity]
		if left != right {
			return left < right
		}
		return ruleSummary[i].Findings > ruleSummary[j].Findings
	})
	remediationPlan := make([]htmlRemediationAction, 0, len(ruleSummary))
	for _, rule := range ruleSummary {
		if rule.Findings == 0 {
			continue
		}
		configuredRule, _ := findRule(config.Rules, rule.Key)
		affectedResources := make(map[string]struct{})
		serviceSet := make(map[string]struct{})
		invalid, missing := 0, 0
		for _, issue := range assessment.Issues {
			if issue.TagKey != rule.Key {
				continue
			}
			affectedResources[issue.ResourceID] = struct{}{}
			serviceSet[resourceService(issue.ResourceID)] = struct{}{}
			if issue.TagValue == "missing" {
				missing++
			} else {
				invalid++
			}
		}
		steps := make([]string, 0, 3)
		switch {
		case missing > 0 && invalid > 0:
			steps = append(steps, fmt.Sprintf("Add the %s tag where it is missing and correct its invalid values.", rule.Key))
		case missing > 0:
			steps = append(steps, fmt.Sprintf("Add the required %s tag to resources where it is missing.", rule.Key))
		case invalid > 0:
			steps = append(steps, fmt.Sprintf("Replace invalid %s values on affected resources.", rule.Key))
		}
		if rule.Policy == "Fixed values" {
			steps = append(steps, "Use only these allowed values: "+rule.AllowedValues+".")
		} else {
			steps = append(steps, "Use a meaningful, non-empty value that follows the team's naming convention.")
		}
		steps = append(steps, "Add or update the tag in the provisioning workflow to prevent the finding from returning.")
		services := sortedSetValues(serviceSet)
		summary := fmt.Sprintf("%d finding(s) across %d resource(s); rule score: %.2f%%.", rule.Findings, len(affectedResources), rule.Score)
		valueGuidance := "Choose a value for each resource. Fixed-value rules offer the configured allowed values; flexible rules require a resource-appropriate value."
		replacement := "REPLACE_WITH_APPROVED_VALUE"
		if rule.Policy == "Fixed values" {
			valueGuidance = "No remediation_value is configured. Choose the correct value for this resource from: " + rule.AllowedValues + ". Do not select a value solely to clear the finding."
		} else {
			replacement = "REPLACE_WITH_MEANINGFUL_VALUE"
		}
		if remediationValue, configured := findConfiguredRemediationValue(config.Rules, rule.Key); configured {
			replacement = remediationValue
			valueGuidance = "The configured remediation_value is selected by default. You can choose another allowed value for this resource before copying the command."
		}
		commands := make([]htmlRemediationCommand, 0, len(affectedResources))
		unaddressable := 0
		for _, issue := range assessment.Issues {
			if issue.TagKey != rule.Key {
				continue
			}
			region := issue.Region
			if region == "" {
				region = assessment.Region
			}
			command, ok := awsTagResourceCommand(issue.ResourceID, region, rule.Key, replacement)
			if !ok {
				unaddressable++
				continue
			}
			commandTemplate, ok := awsTagResourceCommandTemplate(issue.ResourceID, region)
			if !ok {
				unaddressable++
				continue
			}
			commands = append(commands, htmlRemediationCommand{
				CommandID:        fmt.Sprintf("remediation-command-%d-%d", len(remediationPlan)+1, len(commands)+1),
				ResourceID:       issue.ResourceID,
				TagKey:           rule.Key,
				Command:          command,
				CommandTemplate:  commandTemplate,
				AllowedValues:    append([]string(nil), configuredRule.AllowedValues...),
				SelectedValue:    findConfiguredValue(config.Rules, rule.Key),
				ValuePlaceholder: "Enter the correct value for this resource",
				Flexible:         configuredRule.Flexible,
			})
		}
		commandWarning := "These commands modify AWS resource tags; they are examples only and are never run by Yriser. Review the target and selected tag value before running a command. The Resource Groups Tagging API supports only certain resource types; use the service-specific tagging command if this command is unsupported."
		if assessment.Provider == "AWS (simulation)" {
			commandWarning += " This report uses simulated resource ARNs; do not run these commands against AWS."
		}
		remediationPlan = append(remediationPlan, htmlRemediationAction{
			Severity: rule.Severity, Title: rule.Key, FindingCount: rule.Findings,
			AffectedResources: len(affectedResources), Services: strings.Join(services, ", "),
			Summary: summary, Steps: steps,
			Verification:  fmt.Sprintf("rerun the assessment and confirm that %s has no findings and its rule status is Compliant.", rule.Key),
			ValueGuidance: valueGuidance, Commands: commands, Unaddressable: unaddressable,
			CommandWarning: commandWarning,
		})
	}
	sort.SliceStable(remediationPlan, func(i, j int) bool {
		left, right := severityRank[remediationPlan[i].Severity], severityRank[remediationPlan[j].Severity]
		if left != right {
			return left < right
		}
		if remediationPlan[i].FindingCount != remediationPlan[j].FindingCount {
			return remediationPlan[i].FindingCount > remediationPlan[j].FindingCount
		}
		return remediationPlan[i].Title < remediationPlan[j].Title
	})
	for index := range remediationPlan {
		remediationPlan[index].Number = index + 1
	}

	riskLabel, riskClass := "Low", "risk-low"
	if assessment.Score < 60 {
		riskLabel, riskClass = "Critical", "risk-critical"
	} else if assessment.Score < 75 {
		riskLabel, riskClass = "High", "risk-high"
	} else if assessment.Score < 90 {
		riskLabel, riskClass = "Moderate", "risk-moderate"
	}
	executiveSummary := fmt.Sprintf("The assessment achieved a score of %.2f%% across %d resources.", assessment.Score, assessment.TotalResources)
	if assessment.TagErrors > 0 || assessment.MissingTags > 0 || assessment.OtherTags > 0 {
		executiveSummary += fmt.Sprintf(" It identified %d value violation(s), %d missing required tag(s), and %d unconfigured tag(s).", assessment.TagErrors, assessment.MissingTags, assessment.OtherTags)
	} else {
		executiveSummary += " No policy violations or missing required tags were identified."
	}
	if !assessment.Coverage.InventorySucceeded {
		riskLabel, riskClass = "Unavailable", "risk-moderate"
		executiveSummary = "Inventory failed. No compliance conclusion or score is available for this assessment."
	}

	data := htmlReportData{
		Version: Version, LogoDataURI: template.URL(projectassets.YriserLogoDataURI()),
		Assessment: assessment, Issues: issues, CompliantChecks: compliantChecks, Multi: multiSections, RuleSummary: ruleSummary,
		ServiceSummary: assessment.ServiceSummary, RemediationPlan: remediationPlan,
		TagFilters: tagFilters, ServiceFilters: serviceFilters, Exports: exports,
		RiskLabel: riskLabel, RiskClass: riskClass, ExecutiveSummary: executiveSummary,
	}
	var output bytes.Buffer
	if err := reportTemplate.Execute(&output, data); err != nil {
		return err
	}
	return writeFile(path, output.Bytes())
}

func ruleValidation(rule TagRule) string {
	constraints := make([]string, 0, 5)
	if rule.Pattern != "" {
		constraints = append(constraints, "pattern "+rule.Pattern)
	}
	if rule.MinLength > 0 || rule.MaxLength > 0 {
		switch {
		case rule.MinLength > 0 && rule.MaxLength > 0:
			constraints = append(constraints, fmt.Sprintf("%d-%d characters", rule.MinLength, rule.MaxLength))
		case rule.MinLength > 0:
			constraints = append(constraints, fmt.Sprintf("at least %d characters", rule.MinLength))
		case rule.MaxLength > 0:
			constraints = append(constraints, fmt.Sprintf("at most %d characters", rule.MaxLength))
		}
	}
	if rule.Case != "" {
		constraints = append(constraints, rule.Case)
	}
	if rule.DateFormat != "" {
		constraints = append(constraints, "date format "+rule.DateFormat)
	}
	return strings.Join(constraints, "; ")
}

func findConfiguredRemediationValue(rules []TagRule, key string) (string, bool) {
	rule, found := findRule(rules, key)
	if !found || rule.RemediationValue == "" {
		return "", false
	}
	return rule.RemediationValue, true
}

func findConfiguredValue(rules []TagRule, key string) string {
	value, _ := findConfiguredRemediationValue(rules, key)
	return value
}

func awsTagResourceCommand(resourceID, region, tagKey, replacement string) (string, bool) {
	tagJSON, err := json.Marshal(map[string]string{tagKey: replacement})
	if err != nil {
		return "", false
	}
	return buildAWSCommand(resourceID, region, shellQuote(string(tagJSON)))
}

func awsTagResourceCommandTemplate(resourceID, region string) (string, bool) {
	return buildAWSCommand(resourceID, region, "__YRISER_TAGS_ARGUMENT__")
}

func buildAWSCommand(resourceID, region, tagsArgument string) (string, bool) {
	parts := strings.SplitN(resourceID, ":", 6)
	if len(parts) != 6 || parts[0] != "arn" || parts[2] == "" || parts[5] == "" {
		return "", false
	}
	command := "aws resourcegroupstaggingapi tag-resources \\\n  --resource-arn-list " + shellQuote(resourceID) +
		" \\\n  --tags " + tagsArgument
	if region != "" {
		command += " \\\n  --region " + shellQuote(region)
	}
	return command, true
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func sortedSetValues(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func writeFile(path string, contents []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return fmt.Errorf("could not write %s: %w", path, err)
	}
	return nil
}

func safeFilenamePart(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, string(filepath.Separator), "_")
	if value == "" {
		return "unknown"
	}
	return value
}
