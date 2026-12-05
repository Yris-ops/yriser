<p>
<img align="right" src="./img/yriser-logo.png" height="100" alt="Yriser logo">
</p>

# Yriser Documentation

Yriser is an open-source FinOps tool for assessing AWS resource tags against your tagging policies. Use this documentation to install Yriser, configure rules, run assessments and understand the generated reports.

## Quick start

Choose how to run Yriser:

=== "Build from source"

    **Requirements:** Go 1.24 or newer. AWS credentials are only needed for a live assessment.

    ```shell
    git clone https://github.com/yris-ops/yriser.git
    cd yriser
    go build -o yriser ./cmd/yriser
    ```

    Preview sample reports without AWS credentials or API calls:

    ```shell
    ./yriser -t
    ```

    For a live assessment, first configure `config.yaml` and AWS credentials, then run `./yriser -p my-aws-profile -r "us-east-1"`. Replace `my-aws-profile` with a profile configured on your machine. Verify the AWS account with `aws sts get-caller-identity --profile my-aws-profile` before scanning.

=== "Docker"

    **Requirements:** Docker and AWS credentials for a live assessment.

    Build the image and run it with the configuration and output directories mounted:

    ```shell
    docker build -t yriser:latest .
    mkdir -p output
    docker run --rm \
      -e AWS_ACCESS_KEY_ID \
      -e AWS_SECRET_ACCESS_KEY \
      -e AWS_SESSION_TOKEN \
      -v "$PWD/config.yaml:/home/yriser/config.yaml:ro" \
      -v "$PWD/output:/home/yriser/output" \
      yriser:latest
    ```

    For a simulation, add `-t` after the image name. For named AWS profiles or SSO, mount your local AWS configuration directory read-only at `/home/yriser/.aws` and set `AWS_PROFILE` in the container.

=== "AWS CloudShell"

    CloudShell provides AWS credentials for the active account. Build Yriser and generate sample reports:

    ```shell
    git clone https://github.com/yris-ops/yriser.git
    cd yriser
    go build -o yriser ./cmd/yriser
    ./yriser -t
    ```

    For a live assessment, configure `config.yaml`, confirm the active account and run `./yriser -r "us-east-1"`.

## Next steps

- [Requirements](getting-started/requirements.md) — Go version, AWS credentials and IAM permissions.
- [Command guide](tutorials/command.md) — simulation, live scans, CLI options and troubleshooting.
- [Configuration file](tutorials/configuration-file.md) — define and validate tag rules.
- [Reporting](tutorials/reporting.md) — HTML dashboard, assessment history, CSV and JSON outputs.
- [AWS authentication](tutorials/aws/authentication.md) — configure profiles and credentials.
- [Tagging best practices](tutorials/best-pratices/build.md) — develop a tagging strategy.

## About Yriser

Yriser helps teams assess how consistently AWS resources are tagged, measure tagging coverage and identify opportunities to improve their tagging strategy.

It generates per-scope CSV, HTML and JSON reports, plus consolidated HTML/JSON summaries for multi-account or multi-region runs. The HTML dashboard includes a score, findings, service and rule breakdowns, assessment history and an interactive remediation plan. Optional AWS Config aggregator inventory can broaden resource discovery beyond the tagging API; severity-aware CI gates and GitHub Actions annotations help automate policy checks. See [Command guide](tutorials/command.md), [Configuration file](tutorials/configuration-file.md) and [Reporting](tutorials/reporting.md) for details.

![Yriser report dashboard](tutorials/img/output-html.png)

## Architecture

Yriser can run on a workstation, an EC2 instance, ECS Fargate, AWS CloudShell or other container and build environments.

![Yriser high-level architecture](img/hight-level-architecture.jpg)

## Project links

- [Source code](https://github.com/yris-ops/yriser)
- [Contact and support](contact.md)
- [About the project](about.md)
