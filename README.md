<p align="center">
  <img alt="Yriser logo" src="file/yriser-logo.png" />
</p>

<p align="center">
	<a href="https://github.com/yris-ops/yriser"><img alt="Repo size" src="https://img.shields.io/github/repo-size/yris-ops/yriser"></a>
  <a href="https://github.com/yris-ops/yriser/issues"><img alt="Issues" src="https://img.shields.io/github/issues/yris-ops/yriser"></a>
  <a href="https://github.com/yris-ops/yriser/releases"><img alt="Version" src="https://img.shields.io/github/v/release/yris-ops/yriser?include_prereleases"></a>
  <a href="https://hub.docker.com/r/czantoine/yriser"><img alt="Docker Pulls" src="https://img.shields.io/docker/pulls/czantoine/yriser"></a>
  <a href="https://hub.docker.com/r/czantoine/yriser"><img alt="Docker" src="https://img.shields.io/docker/image-size/czantoine/yriser"></a>
  <a href="https://github.com/yris-ops/yriser/releases"><img alt="Version" src="https://img.shields.io/github/release-date/yris-ops/yriser"></a>
	<a href="https://github.com/yris-ops/yriser"><img alt="Stars" src="https://img.shields.io/github/stars/Yris-ops/yriser"></a>
  <a href="https://github.com/yris-ops/yriser"><img alt="License" src="https://img.shields.io/github/license/yris-ops/yriser"></a>
</p>

<p align="center">
	<a href="https://twitter.com/cz_antoine"><img alt="Twitter" src="https://img.shields.io/twitter/follow/cz_antoine?style=social"></a>
	<a href="https://www.linkedin.com/in/antoine-cichowicz-837575b1"><img alt="Linkedin" src="https://img.shields.io/badge/-Antoine-blue?style=flat-square&logo=Linkedin&logoColor=white"></a>
</p>

## Description

<p align="center">
  <a href="https://github.com/Yris-ops/yriser">
    <img src="https://badges.frapsoft.com/os/v1/open-source.svg?v=103" alt="Open Source Love">
  </a>
</p>

**Yriser** is an Open Source FinOps tool to perform AWS tagging best practices, tagging strategy, continuous adjustments in cloud optimization.

[![yriser-docker](https://github.com/Yris-ops/yriser/actions/workflows/docker.yml/badge.svg)](https://github.com/Yris-ops/yriser/actions/workflows/docker.yml)
[![yriser-documentation](https://github.com/Yris-ops/yriser/actions/workflows/documentation.yml/badge.svg)](https://github.com/Yris-ops/yriser/actions/workflows/documentation.yml)

**Yriser** will help you answer these questions:

* How are tags enforced and what methods and automation will be used (proactive vs reactive)?
* How are tagging effectiveness and goals measured?
* How often should the tagging strategy be reviewed?
* Who drives improvements? How is this done?

## 📃 Documentation

The full documentation can be found at [https://yris-ops.github.io/yriser/](https://yris-ops.github.io/yriser/)

## 🚀 Quick Start

Yriser is implemented in Go and uses the AWS SDK directly. Go 1.24 or newer is required to build it.

``` shell
go build -o yriser ./cmd/yriser
./yriser -p <aws_profile> -r "us-east-1 eu-west-1"
```

Yriser reads `config.yaml` and writes CSV, HTML and JSON reports under `output/`. AWS environment credentials, shared profiles, IAM roles and AWS SSO profiles are supported.

Assessment history is stored locally in SQLite under the operating system's user configuration directory (`yriser/history.db`). Override the location with `-d /path/to/history.db`. The database stays outside `output/`, so it is not included in report uploads.

### Configuration

``` shell
vi config.yaml
```

List each required tag under `tags`. Set `allowed_values` for a fixed list, or `flexible: true` when values may vary. Optional validators (`pattern`, `min_length`, `max_length`, `case` and `date_format`) can further constrain either policy. Optional `remediation_value` sets the concrete value used by the report's AWS CLI remediation example; choose a value that is correct for the affected resources. For fixed-value rules, it must be one of `allowed_values`. Optional `description`, `severity` and `excluded_services` fields provide richer reporting:

```yaml
version: 1
tags:
  - key: Environment
    allowed_values: [development, test, staging, production]
    remediation_value: production
  - key: Owner
    description: Team accountable for the resource
    severity: critical
    flexible: true
  - key: "Cost-Center"
    allowed_values: [engineering, finance, operations]
```

`remediation_value` is an explicit recommendation, not an automatic choice. For flexible tags such as `Owner`, configure it only if the same value is correct for every affected resource. Otherwise, enter the appropriate value for each resource in the HTML report before copying its command.

### Start

``` shell
./yriser
```

Use `-h` to show the options. By default, Yriser scans all configured AWS regions and generates CSV, HTML and JSON reports.

To generate sample reports without AWS credentials or AWS API calls, run:

``` shell
./yriser -t
```

This uses six simulated AWS resource types (EC2, S3, Lambda, RDS, DynamoDB and CloudWatch) and writes the reports under `output/`. The sample includes valid and invalid tag values, an untagged resource, an extra tag and flexible values. S3 and Slack uploads are disabled in test mode.

### Docker

Build the Go image and run it with AWS environment credentials:

``` bash
docker build -t yriser:latest .
docker run --rm \
  -e AWS_ACCESS_KEY_ID \
  -e AWS_SECRET_ACCESS_KEY \
  -e AWS_SESSION_TOKEN \
  -v "$PWD/config.yaml:/home/yriser/config.yaml:ro" \
  -v "$PWD/output:/home/yriser/output" \
  yriser:latest
```

For AWS profiles or SSO, mount the local AWS configuration directory read-only and set `AWS_PROFILE` in the container.

## 🏛️ High level architecture

You can run Yriser from your workstation, an EC2 instance, ECS Fargate or any other container, Codebuild, CloudShell, Cloud9 and many more.

![Archi](docs/img/hight-level-architecture.jpg)

## 🏁 Basic Usage

``` shell
./yriser
```

Yriser uses the AWS SDK credential chain, including environment credentials, shared profiles, SSO and IAM roles.

By default, Yriser generates CSV, HTML and JSON reports. Use the optional AWS Config aggregator inventory for broader recorded-resource coverage, configure value validators in `config.yaml`, and add CI gates for new or high-severity findings. Multi-account or multi-region runs also produce consolidated HTML and JSON summaries; GitHub Actions annotations are available with `--github-annotations`.

The HTML report is saved under `output/html/`. It includes the assessment score, resource and tag metrics, AWS identity, executive risk summary, tag-rule coverage, a prioritized remediation plan, searchable findings, flexible tag values and links to the generated CSV/JSON files. Each remediation action includes the affected resource count, AWS services, recommended correction steps and a verification check. Findings can be filtered, sorted and exported from the page. The report compares each scan to the previous run for the same account and region. The report explains that the Yriser score equals compliant configured tag checks divided by total tag checks. The light/dark theme toggle is available in the report header.

The screenshot below uses simulated test data.

![Yriser report dashboard overview in dark theme](docs/tutorials/img/output-html.png)

You can always use -h to access to the usage information and all the possible options:

``` shell
./yriser -h
```

More details at [https://yris-ops.github.io/yriser/](https://yris-ops.github.io/yriser/)

## AWS
You can always use -a to access to the usage information and all the possible options:

``` shell
./yriser -a
```

Use a custom AWS profile with -p and/or AWS regions which you want to audit with -r:

``` shell
./yriser -p <aws_profile> -r "us-east-1 eu-west-1"
```

> By default, Yriser will scan all AWS regions.

## Security

See [CONTRIBUTING](CONTRIBUTING.md#security-issue-notifications) for more information.

## License

Yriser is licensed as Apache License 2.0 as specified in each file. You may obtain a copy of the License at <http://www.apache.org/licenses/LICENSE-2.0>
