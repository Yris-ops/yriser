# Reporting

By default, Yriser generates CSV, HTML and JSON reports.

## Output Formats

Yriser supports the following output formats:

- CLI
- CSV
- HTML
- JSON

Reports are written under `output/csv/`, `output/html/` and `output/json/`. File names include the account, run timestamp and region.

### HTML

The HTML report is a self-contained dashboard. It shows the score and scan metrics, report parameters, account identity, tag findings and observed flexible tag values. Findings can be searched, the light/dark theme can be changed, and links to generated CSV/JSON exports are included. The Yriser logo is embedded, so it displays without an external image request.

The screenshots below use simulated data generated with `./yriser -t`.

![Yriser report dashboard in light theme](img/output-html.png)

### CSV

#### Tag assessment details

| ASSESSMENT_START_TIME	| TAG KEY | TAG VALUE | RESOURCE_ID | ACCOUNT_ID | REGION | 
| --------------------- | ------  | ----------| ----------- | ---------- | ------ |

#### Multiple tag values

| TAG VALUE	| NUMBER |
| ----------| ------ |

### JSON details


``` json
[
  {
    "ASSESSMENT_START_TIME": "2023-08-15T05:42:36Z",
    "TAG_KEY": "without tag",
    "TAG_VALUE": "none",
    "RESOURCE_ID": "rule/yriser-rule",
    "ACCOUNT_ID": "1234567890",
    "REGION": "us-east-1"
  },
  {
    "ASSESSMENT_START_TIME": "2023-08-15T05:42:36Z",
    "TAG_KEY": "without tag",
    "TAG_VALUE": "none",
    "RESOURCE_ID": "rule/yriser-policy",
    "ACCOUNT_ID": "1234567890",
    "REGION": "us-east-1"
  }
]
```

Multiple tag values are written to `mul-<report-name>.json` as a section marker followed by value/count entries:

``` json
[
  {
    "TAG_VALUE": "Date_list:",
    "NUMBER": null
  }
]
```

## Test mode

Run `./yriser -t` to generate sample reports without AWS credentials or API calls. The simulation includes six AWS service types. S3 and Slack actions are disabled.

## Slack

Send a notification on Slack when the audit is complete.

![Send report result to Slack](img/report-slack.png)

See Slack [documentation to create a weebhook](https://api.slack.com/messaging/webhooks)