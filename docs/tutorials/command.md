# Command

## Build

From the repository root, build the CLI with Go 1.24 or newer:

```shell
go build -o yriser ./cmd/yriser
```

See [Requirements](../getting-started/requirements.md) for build and AWS access prerequisites.

## Quick start: simulation

Run a simulation to generate sample reports without AWS credentials or AWS API calls:

```shell
./yriser -t
```

Reports are written under `output/csv/`, `output/html/` and `output/json/` by default. To open the newest HTML report on macOS:

```shell
report=$(ls -t output/html/*.html 2>/dev/null | head -n 1)
if [ -z "$report" ]; then
  echo "No HTML report found in output/html/. Run ./yriser -t first."
else
  open "$report"
fi
```

The command selects the newest report by modification time. To choose another report, list the files with `ls -lt output/html/` and use its full path with `open` (or `xdg-open` on Linux with a desktop environment). The simulation report identifies its provider as **AWS (simulation)** and uses account ID `000000000000`; all its resources and findings are fictional.

On Windows, open `output\html` in File Explorer and select the newest `.html` report.

Review the summary and findings, then expand remediation actions and resources to inspect the proposed AWS CLI examples. Fixed-value tags use a selector populated from `allowed_values`; flexible tags require a value for each resource before the command can be copied.

## Run a live assessment

Before scanning, configure `config.yaml` and AWS credentials. Yriser supports the AWS SDK credential chain, including named profiles, SSO and IAM roles; see the [AWS authentication guide](aws/authentication.md). The default Resource Groups Tagging API inventory requires `sts:GetCallerIdentity` and `tag:GetResources` permissions. Verify which account your selected profile will use before scanning:

```shell
aws sts get-caller-identity --profile my-aws-profile
```

Confirm the returned account is the intended one. Then start with one region:

```shell
./yriser -p my-aws-profile -r "us-east-1"
```

Replace `my-aws-profile` with the name of a profile configured on your machine; do not type angle-bracket placeholders literally, since the shell treats `<` and `>` as redirection operators. If credentials are already supplied through environment variables or an IAM role, omit `-p`. Review the generated report under `output/html/`. Run another assessment for the same provider, account and region using the same history database to see a comparison with the previous run. See [Reporting: Assessment history](reporting.md#assessment-history).

### AWS Config Aggregator inventory

For broader account and region coverage, use an existing AWS Config aggregator. AWS Config must be recording the resource types you need, and the aggregator must include the source accounts and regions. Grant the caller `config:SelectAggregateResourceConfig` access to the aggregator. The Config aggregator's home region is the default AWS region from the profile unless `--config-region` is supplied.

```shell
./yriser -p audit -r "us-east-1 eu-west-1" \
  --config-aggregator organization-aggregator \
  --config-region us-east-1
```

`-r` filters source resource regions; `--config-region` identifies the region where the aggregator is queried. When the aggregator returns resources from multiple accounts, Yriser writes a report per account and region and a consolidated HTML/JSON report for the run. AWS Config advanced queries omit discovered resources that are not recorded, and its aggregate data can be delayed; the reports disclose these limitations. See [Assessment coverage](reporting.md#assessment-coverage).

## Remediation command safety

Yriser displays remediation examples but never executes them. Before running a command, verify the AWS account, region, resource ARN and tag value for that specific resource. The generic Resource Groups Tagging API command supports only certain resource types; if it does not support the ARN, use the relevant service-specific tagging command instead. Never run commands from a simulation report against AWS.

## Command-line options

| Option | Effect | Notes |
| --- | --- | --- |
| `-h` | Show general help. | |
| `-a` | Show AWS-specific help, including region and profile options. | |
| `-v` | Show the Yriser version. | |
| `-b` | Hide the Yriser banner. | |
| `-c` | Display the active `config.yaml` or `config.yml`. | |
| `-t` | Generate reports from simulated AWS data without AWS API calls. | S3 uploads and Slack notifications are disabled. |
| `-r <regions>` | Scan one or more AWS regions. | Separate multiple regions with spaces and quote the list, e.g. `-r "us-east-1 eu-west-1"`. |
| `-p <profile>` | Use a named AWS profile. | Optional when credentials are provided by another supported method. |
| `-d <path>` | Set the SQLite assessment-history database path. | By default, stored in the OS user configuration directory. |
| `-o` | Disable HTML report output. | CSV and JSON remain enabled unless disabled separately. |
| `-j` | Disable JSON report output. | CSV and HTML remain enabled unless disabled separately. |
| `-u -o -j` | Disable all report exports. | `-u` disables CSV and must be combined with both `-o` and `-j`. |
| `-s <bucket>` | Upload reports to an S3 bucket. | Requires AWS permission to write objects to that bucket; unavailable with `-t`. |
| `-w <webhook-url>` | Send the report result to a Slack webhook. | Sends data outside the local machine; unavailable with `-t`. |
| `--fail-on-findings` | Return a non-zero exit status if any tagging findings are detected. | Reports are still generated. |
| `--fail-on-new-findings` | Return a non-zero exit status if new findings appear compared with the previous saved scan. | Uses the same local SQLite history as reports; without a previous scan, all current findings are treated as new. |
| `--fail-on-severity <level>` | Fail if a finding meets or exceeds `critical`, `high`, `medium` or `low`. | Severity comes from the matching rule; a missing-tag finding uses the highest applicable rule severity. |
| `--min-score <score>` | Return a non-zero exit status if the score is below the specified value. | Accepts a number from 0 to 100; reports are still generated. |
| `--github-annotations` | Emit findings as GitHub Actions workflow annotations on stderr. | High and critical findings use `error`; medium and low findings use `warning`. |
| `--config-aggregator <name>` | Use an AWS Config aggregator instead of the default tagging API inventory. | Requires `config:SelectAggregateResourceConfig`; it may return resources from multiple source accounts. |
| `--config-region <region>` | Query the AWS Config aggregator in this region. | Defaults to the AWS profile's region; only used with `--config-aggregator`. |
| `--inventory-source <source>` | Select `tagging-api` or `config-aggregator`. | Specifying `--config-aggregator` selects `config-aggregator` automatically. |

Use the long options in CI/CD pipelines to turn findings into a failed job:

```shell
./yriser -r "us-east-1" --min-score 95
./yriser -r "us-east-1" --fail-on-findings
./yriser -r "us-east-1" --fail-on-new-findings --fail-on-severity high
./yriser -r "us-east-1" --github-annotations
```

Thresholds are evaluated for each account and region. New-finding comparisons require a usable prior assessment in the same history database. Inventory or report-generation errors also produce a non-zero exit status.

Reports may contain AWS account, resource and tag information. Before using `-s` or `-w`, verify the destination and ensure sharing the report data there is appropriate for your organization's policies.

Examples:

```shell
./yriser -r "us-east-1 eu-west-1"
./yriser -o -j
./yriser -u -o -j
./yriser -d /path/to/yriser-history.db
```

Reports are written to `output/` relative to the current working directory. History is kept in SQLite separately from reports and is not included in S3 report uploads.

## Troubleshooting

- **No HTML report appears:** check `output/html/` and confirm `-o` was not specified. Report paths are relative to the current working directory.
- **The remediation plan has no actions:** the plan includes configured rules that have findings. Check the report findings and the rules in the active configuration.
- **Configuration parsing fails:** run `./yriser -c` to identify the active file and inspect the line mentioned in the error. The YAML requires `version: 1`; each tag rule must define exactly one policy using `allowed_values` or `flexible: true`. Quote values containing YAML-special characters. See [Configuration file](configuration-file.md).
- **A live scan fails with an AWS access error:** verify the selected profile or credential source and required permissions. See [Requirements: AWS access](../getting-started/requirements.md#aws-access).
- **The report does not include recent code changes:** rebuild the executable with `go build -o yriser ./cmd/yriser`.
