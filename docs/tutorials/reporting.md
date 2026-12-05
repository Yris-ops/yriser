# Reporting

By default, Yriser generates CSV, HTML and JSON reports.

## Output Formats

Yriser supports the following output formats:

- CLI
- CSV
- HTML
- JSON

Reports are written under `output/csv/`, `output/html/` and `output/json/`. File names include the account, run timestamp and region.

## Assessment coverage

Each HTML report and JSON summary identifies the inventory source, inventory status, returned and evaluated resource counts, observed services, service-excluded checks and active exceptions.

The default inventory uses Resource Groups Tagging API `GetResources`. AWS returns resources with tags through this API; untagged resources and resource types not supported by `GetResources` may not appear. A successful request therefore does not guarantee that every resource in the account was assessed.

For broader account and region coverage, select an existing AWS Config aggregator with `--config-aggregator <name>`. Yriser queries its recorded resources and tag data across the aggregator's source accounts; `-r` filters source regions and `--config-region` selects the aggregator's home region. The caller needs `config:SelectAggregateResourceConfig`. AWS Config advanced queries omit discovered resources that are not configured for recording, only support recorded resource types included in the aggregator, and can reflect delayed configuration data. Some resource types may not expose tags or an ARN. The report identifies the Config source and lists these limitations; it does not claim complete account coverage.

When a run produces multiple account/region assessments, Yriser writes a consolidated HTML report under `output/html/` and JSON report under `output/json/`, in addition to the per-scope reports. The consolidated score is weighted by assessed tag checks and is unavailable if any scope's inventory fails.

If inventory fails, Yriser marks the score unavailable, labels rules as not assessed, marks exceptions as not evaluated (or not verifiable when the inventory source cannot match an ARN), and does not store that run in history.

### HTML

The HTML report is a self-contained dashboard with no external asset requests. Use **Jump to section** to navigate the report and **Downloads** to access the available CSV and JSON exports; keeping these links in separate menus leaves more room for the assessment.

#### Overview

The overview presents the assessment score and scan metrics, executive risk summary, report parameters, AWS identity, tag-rule coverage and service breakdown. The score formula is described below. Active exceptions are excluded from the compliance denominator and displayed separately; they are not counted as compliant checks.

![Yriser report dashboard overview](img/output-html.png)

#### Tag assessment details

The tag assessment table includes invalid values, missing tags, untagged resources and correctly tagged configured values. Use **Assessment result** to show findings only (the default), correctly tagged checks, a specific result type, or all results. Search and filter by tag key or AWS service, sort by column, and export all matching rows as CSV or JSON. Results are paginated in groups of 25 when needed. Flexible tag values observed during the scan are shown separately. The theme can be switched between light and dark.

![Yriser report findings and filters](img/output-html-findings.png)

The **Jump to section** and **Downloads** menus close when you click outside them, select a menu item, or press Escape.

#### Rule and service coverage

The rule coverage table summarizes configured policies, allowed values, validation constraints, findings and scores. The service breakdown shows how compliance varies across AWS services.

![Yriser tag rule and AWS service coverage](img/output-html-coverage.png)

#### Remediation plan

The plan contains an action for each configured tag rule with findings. Actions are ordered by severity and finding count and include affected resource counts and AWS services; totals can overlap when a resource has multiple findings. Expand an action and a resource ARN to see correction steps, verification guidance and an AWS CLI example. For fixed-value rules, select from `allowed_values`; a configured `remediation_value` is selected by default. For flexible rules, enter the value for that resource. The command preview updates as you edit it, and **Copy command** remains disabled until a value is supplied. If clipboard access is blocked, the report offers a manual-copy fallback.

![Yriser remediation plan](img/output-html-remediation.png)

Yriser does not execute remediation commands. The generic Resource Groups Tagging API supports only certain resource types; if it does not support a listed ARN, use the service-specific tagging command instead.

### Assessment history

Yriser stores each successfully inventoried regional assessment and its findings in a local SQLite database. By default, the database is `yriser/history.db` inside the operating system's user configuration directory. Use `-d /path/to/history.db` to choose another location. Keep using the same database path to compare scans; history is matched by provider, AWS account and region. The HTML report displays the score change and new, persistent and resolved findings compared with the previous run, plus a table of the last 10 assessment scores and finding counts. The database is separate from `output/` and is not included in S3 report uploads.

#### Yriser score

The score is calculated as:

```text
Yriser score = 100 × compliant configured tag checks / total tag checks
```

A compliant check means that a configured tag key is present and its value follows the rule. The total includes observed tag entries and missing required tag checks, excluding active exceptions. Invalid values and missing tags reduce the score. Unconfigured tags are recorded separately as "Other tags" and are also included in the total. Expand **How the Yriser score is calculated** in the HTML report for the formula.

## CI/CD integration

Use `--fail-on-severity` to gate a pipeline on findings at or above a configured severity, or `--fail-on-new-findings` to allow existing findings while failing on regressions. The latter compares the scan with the previous assessment for the same provider, account and region in the selected SQLite database; if there is no previous run, current findings are treated as new. `--github-annotations` emits each finding as a GitHub Actions annotation, escaping user-controlled values so they cannot create extra workflow commands. See [Command-line options](command.md#command-line-options) for examples and all available thresholds.

The screenshots above use simulated data generated with `./yriser -t`.

### CSV

The main CSV report contains one row per finding and has **no header row**. Columns are written in this order: assessment start time, tag key, tag value, resource ID, account ID and region. For example:

```csv
2026-12-03T10:00:00Z,Environment,staging,arn:aws:ec2:us-east-1:123456789012:instance/i-1,123456789012,us-east-1
```

Missing required tags use `without tag` as the tag key. Flexible tag value counts are written separately to `mul-<report-name>.csv`; each section starts with `<tag-key>_list:`, followed by rows containing an observed value and its count.

### JSON

The main JSON report is an array containing the same findings as the CSV report. Each object has `ASSESSMENT_START_TIME`, `TAG_KEY`, `TAG_VALUE`, `RESOURCE_ID`, `ACCOUNT_ID` and `REGION` fields. Flexible tag value counts are written separately to `mul-<report-name>.json` as section marker objects followed by objects containing the observed value and its count.

When JSON output is enabled, Yriser also writes `summary-<report-name>.json`, a versioned machine-readable summary. It contains `schema_version`, assessment identity, coverage, metrics, rule and service summaries, exceptions and available history data. Rule summaries include configured value constraints. Overall, rule and service scores are `null` when inventory fails. Consumers should check `schema_version` before relying on the schema.

To generate sample reports without AWS credentials or API calls, follow the [simulation quick start](command.md#quick-start-simulation). Test mode simulates six AWS service types and disables S3 uploads and Slack notifications.

## Slack

Yriser can send an audit summary to a Slack webhook with the `-w` option. See [Command-line options](command.md#command-line-options) for usage. Treat webhook URLs as secrets and avoid sharing them in logs or source control.

![Send report result to Slack](img/report-slack.png)

See Slack's [documentation for creating incoming webhooks](https://api.slack.com/messaging/webhooks).