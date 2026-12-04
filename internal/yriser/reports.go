package yriser

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	projectassets "github.com/yris-ops/yriser/file"
)

type ReportOptions struct {
	CSV  bool
	HTML bool
	JSON bool
}

type ReportFiles struct {
	CSV       string
	MultiCSV  string
	HTML      string
	JSON      string
	MultiJSON string
}

type multiJSONRow struct {
	TagValue string `json:"TAG_VALUE"`
	Number   *int   `json:"NUMBER"`
}

type htmlReportData struct {
	Version     string
	LogoDataURI template.URL
	Assessment  Assessment
	Issues      []ReportRow
	Multi       []htmlMultiSection
	Exports     []htmlExport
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
		.theme-toggle:focus-visible, .report-nav a:focus-visible, .export-links a:focus-visible, .clear-search:focus-visible {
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
		.metrics {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 12px;
		}
		.metric {
			min-height: 104px;
			padding: 17px;
			border: 1px solid var(--line);
			border-top: 3px solid var(--forest-soft);
			border-radius: 5px;
			background: var(--paper);
		}
		.metric-value { margin: 8px 0 0; font-size: 28px; font-weight: 750; line-height: 1.1; }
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
		.search-wrap { display: flex; align-items: center; gap: 9px; width: min(430px, 100%); }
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
		.empty-state { padding: 24px; color: var(--muted); text-align: center; }
		.multi-table { max-width: 760px; }
		.multi-table td:last-child, .multi-table th:last-child { width: 160px; text-align: right; }
		.group-row td { background: var(--forest-soft); color: var(--blue); font-weight: 750; }
		.footer { padding: 0 0 25px; color: var(--muted); font-size: 12px; }
		.footer-inner { display: flex; justify-content: space-between; gap: 16px; border-top: 1px solid var(--line); padding-top: 14px; }
		[hidden] { display: none !important; }
		.toolbar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; margin: 0 0 18px; }
		.report-nav, .export-links { display: flex; flex-wrap: wrap; align-items: center; gap: 7px; }
		.report-nav a, .export-links a {
			display: inline-block;
			padding: 7px 10px;
			border: 1px solid var(--line);
			border-radius: 4px;
			background: var(--paper);
			color: var(--ink);
			font-size: 12px;
			font-weight: 700;
			text-decoration: none;
		}
		.report-nav a:hover, .export-links a:hover { border-color: var(--blue); color: var(--blue); }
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
			.overview { grid-template-columns: 1fr; }
			.score-panel { min-height: 190px; }
			.metrics { grid-template-columns: repeat(3, minmax(0, 1fr)); }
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
			.metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
			.metric { min-height: 94px; padding: 13px; }
			.metric-value { font-size: 24px; }
			.detail-grid { grid-template-columns: 1fr; gap: 10px; }
			.panel { padding: 16px; }
			.section-heading, .search-tools { align-items: flex-start; }
			.search-tools { flex-direction: column; }
			.footer-inner { flex-direction: column; gap: 5px; }
			.toolbar { align-items: flex-start; }
			.export-links { width: 100%; }
		}
		@media print {
			body { background: #fff; }
			.masthead { print-color-adjust: exact; -webkit-print-color-adjust: exact; }
			.masthead-inner, main, .footer-inner { width: 100%; }
			.search-tools { display: none; }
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
			<nav class="report-nav" aria-label="Report sections"><a href="#overview">Overview</a><a href="#issuesHeading">Findings</a><a href="#multiHeading">Multiple values</a></nav>
			<div class="export-links" aria-label="Download report exports">{{range .Exports}}<a href="{{.Href}}" download>{{.Label}}</a>{{end}}</div>
		</div>
		<section class="overview" id="overview" aria-label="Assessment overview">
			<div class="score-panel">
				<div>
					<p class="panel-label">Yriser score</p>
					<p class="score-value">{{printf "%.2f" .Assessment.Score}}<span>%</span></p>
					<p class="score-caption">Overall tag compliance score</p>
				</div>
				<div>
					<progress max="100" value="{{printf "%.2f" .Assessment.Score}}" aria-label="Yriser score"></progress>
					<p class="score-foot">{{.Assessment.CorrectTags}} correctly tagged out of {{.Assessment.TotalTags}} tag checks</p>
				</div>
			</div>
			<div class="metrics" aria-label="Assessment metrics">
				<article class="metric"><p class="metric-label">Resources scanned</p><p class="metric-value">{{.Assessment.TotalResources}}</p></article>
				<article class="metric"><p class="metric-label">Total tag checks</p><p class="metric-value">{{.Assessment.TotalTags}}</p></article>
				<article class="metric good"><p class="metric-label">Correctly tagged</p><p class="metric-value">{{.Assessment.CorrectTags}}</p></article>
				<article class="metric error"><p class="metric-label">Value errors</p><p class="metric-value">{{.Assessment.TagErrors}}</p></article>
				<article class="metric"><p class="metric-label">Other tags</p><p class="metric-value">{{.Assessment.OtherTags}}</p></article>
				<article class="metric error"><p class="metric-label">Resources without tags</p><p class="metric-value">{{.Assessment.WithoutTags}}</p></article>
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
				<div><h2 id="issuesHeading">Tag assessment details</h2><p class="section-note">Invalid tag values and resources without tags</p></div>
				<span class="result-count" id="issueCount" aria-live="polite">{{len .Issues}} findings</span>
			</div>
			<div class="search-tools">
				<div class="search-wrap"><label for="issueSearch">Filter findings</label><input id="issueSearch" type="search" placeholder="Search key, value, resource or region" autocomplete="off"><button class="clear-search" id="clearSearch" type="button">Clear</button></div>
				<p class="result-count">Search across all finding fields</p>
			</div>
			<div class="table-scroll">
				<table class="issue-table">
					<thead><tr><th>Assessment start time</th><th>Type</th><th>Tag key</th><th>Tag value</th><th>Resource ID</th><th>Account ID</th><th>Region</th></tr></thead>
					<tbody id="issueRows">
						{{range .Issues}}
						<tr class="issue-row">
							<td>{{.AssessmentStartTime}}</td>
							<td>{{if eq .TagKey "without tag"}}<span class="status missing">Missing tags</span>{{else}}<span class="status">Invalid value</span>{{end}}</td>
							<td>{{.TagKey}}</td><td>{{.TagValue}}</td><td class="resource-id">{{.ResourceID}}</td><td>{{.AccountID}}</td><td>{{.Region}}</td>
						</tr>
						{{else}}
						<tr id="noFindings"><td colspan="7" class="empty-state">No tag findings for this assessment.</td></tr>
						{{end}}
					</tbody>
				</table>
			</div>
			<p class="empty-state" id="noMatches" hidden>No findings match this search.</p>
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

		const issueSearch = document.getElementById("issueSearch");
		const issueRows = Array.from(document.querySelectorAll(".issue-row"));
		const issueCount = document.getElementById("issueCount");
		const noMatches = document.getElementById("noMatches");
		const clearSearch = document.getElementById("clearSearch");
		issueSearch.addEventListener("input", function () {
			const query = issueSearch.value.trim().toLocaleLowerCase();
			let visible = 0;
			issueRows.forEach(function (row) {
				const matches = row.innerText.toLocaleLowerCase().includes(query);
				row.hidden = !matches;
				if (matches) visible++;
			});
			issueCount.textContent = visible + (visible === 1 ? " finding" : " findings");
			noMatches.hidden = visible !== 0 || query === "";
		});
		clearSearch.addEventListener("click", function () {
			issueSearch.value = "";
			issueSearch.dispatchEvent(new Event("input"));
			issueSearch.focus();
		});
	</script>
</body>
</html>
`

func WriteReports(directory, runTimestamp string, assessment Assessment, config Config, options ReportOptions) (ReportFiles, error) {
	base := fmt.Sprintf("yriser-%s-%s-%s", safeFilenamePart(assessment.AccountID), runTimestamp, safeFilenamePart(assessment.Region))
	files := ReportFiles{
		CSV:       filepath.Join(directory, "csv", base+".csv"),
		MultiCSV:  filepath.Join(directory, "csv", "mul-"+base+".csv"),
		HTML:      filepath.Join(directory, "html", base+".html"),
		JSON:      filepath.Join(directory, "json", base+".json"),
		MultiJSON: filepath.Join(directory, "json", "mul-"+base+".json"),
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
	}
	if options.HTML {
		exports := make([]htmlExport, 0, 4)
		for _, export := range []struct {
			enabled bool
			label   string
			path    string
		}{
			{options.CSV, "CSV details", files.CSV},
			{options.CSV, "CSV multiple values", files.MultiCSV},
			{options.JSON, "JSON details", files.JSON},
			{options.JSON, "JSON multiple values", files.MultiJSON},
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
		if err := writeHTML(files.HTML, assessment, exports); err != nil {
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
		return fmt.Errorf("écriture de %s : %w", path, writeErr)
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

func writeHTML(path string, assessment Assessment, exports []htmlExport) error {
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
	data := htmlReportData{Version: Version, LogoDataURI: template.URL(projectassets.YriserLogoDataURI()), Assessment: assessment, Issues: assessment.Issues, Multi: multiSections, Exports: exports}
	var output bytes.Buffer
	if err := reportTemplate.Execute(&output, data); err != nil {
		return err
	}
	return writeFile(path, output.Bytes())
}

func writeFile(path string, contents []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return fmt.Errorf("écriture de %s : %w", path, err)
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
