# Configuration file

Yriser reads `config.yaml` by default and supports `config.yml` as an alternative.

```yaml
version: 1
tags:
  - key: Environment
    allowed_values:
      - development
      - test
      - production
    remediation_value: production
  - key: Date
    flexible: true
```

Each item under `tags` defines a tag key. Use `allowed_values` for values that must match one of the listed strings. Use `flexible: true` when any value is accepted for that key. A rule must define exactly one of these policies.

Optionally set `remediation_value` to preselect the concrete value shown in the report's AWS CLI remediation command. For fixed-value rules it must exactly match one of `allowed_values`. This is an explicit recommendation, so use it only if the value is correct for every affected resource. In the report, users can choose another allowed value for an individual resource. For a flexible rule, set `remediation_value` only when the same value is appropriate for all affected resources; otherwise users enter the resource-specific value in the report before the copy button is enabled.

Rules can also include a human-readable description, a severity, AWS service exclusions and value constraints:

```yaml
  - key: Owner
    description: Identifies the team accountable for the resource
    severity: critical
    excluded_services:
      - s3
    flexible: true
```

`severity` accepts `critical`, `high`, `medium` or `low` and defaults to `medium`. `excluded_services` contains AWS service names such as `ec2`, `s3`, `lambda` or `rds`; the rule will not require or validate that tag on those services.

Use the optional validators to constrain flexible values (or further constrain values in a fixed rule). Patterns use Go's RE2 regular-expression syntax and must match the entire value; `min_length` and `max_length` count Unicode characters; `case` accepts `lowercase` or `uppercase`; and `date_format` uses Go's reference-date layout syntax. Fixed `allowed_values` and `remediation_value` must satisfy any validators configured on that rule.

```yaml
  - key: Project
    flexible: true
    pattern: "[a-z][a-z0-9-]*"
    min_length: 3
    max_length: 24
    case: lowercase
  - key: ProvisionedOn
    flexible: true
    date_format: "2006-01-02"
```

For example, the date layout above accepts values such as `2026-12-04`. If a value violates any configured validator, it is reported as a value finding.

### Temporary exceptions

Use top-level `exceptions` for a narrowly scoped, temporary exception to one configured rule. Each exception matches one exact resource ARN and one tag key, and requires a reason and expiration date. The exception remains active through its `expires_on` date in UTC; after that date, the normal rule applies again.

```yaml
version: 1
tags:
  - key: Environment
    allowed_values: [development, test, production]
exceptions:
  - resource_arn: arn:aws:ec2:us-east-1:123456789012:instance/i-0123456789abcdef0
    tag_key: Environment
    reason: Temporary exception during workload migration
    expires_on: "2026-12-31"
```

An active exception removes that resource/tag check from the compliance score and finding count; it does not mark the resource compliant. The report lists active, expired and undiscovered exceptions with their reason and expiry. An exception for a discovered resource whose rule excludes that resource's service is marked not applicable; when inventory fails, exceptions are marked not evaluated. Keep exceptions reviewed and time-limited.

Keys and values are quoted according to YAML syntax when needed. Values containing spaces, punctuation or YAML special characters should be quoted:

```yaml
version: 1
tags:
  - key: "Cost-Center:Name"
    allowed_values:
      - "finance team"
      - "platform engineering"
      - research
  - key: Owner
    flexible: true
  - key: Compliance
    allowed_values:
      - public
      - internal
      - confidential
```

### Common policy examples

Require a fixed deployment stage:

```yaml
- key: Environment
  allowed_values: [development, test, staging, production]
```

Require a tag but allow team-defined values:

```yaml
- key: Application
  flexible: true
```

Require an AWS backup policy from a controlled list:

```yaml
- key: Backup
  allowed_values: [none, daily, weekly, monthly]
```

The configuration version is required. Unsupported versions, unknown fields, duplicate keys and rules without a value policy are rejected with an error.

## Validate and preview the configuration

After saving `config.yaml`, run a simulation from the repository root:

```shell
./yriser -t
```

Test mode loads and validates the active configuration before generating reports, but it does not call AWS. On success, the terminal identifies the run as simulated and the reports are written under `output/`. The HTML report reflects the configured rules and their findings. If the YAML is invalid, Yriser exits with a configuration error; correct the reported line and run the simulation again.

The example `remediation_value` entries are recommendations for the sample configuration, not universal defaults. Replace them with values appropriate for your environment before relying on the remediation examples in a report.