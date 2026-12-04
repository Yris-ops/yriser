<p href="https://github.com/Yriser-cloud/Yriser">
<img align="right" src="./img/yriser-logo.png" height="100">
</p>
<br>

# Yriser Documentation

<br><br>

**Welcome to [Yriser Open Source](https://github.com/yris-ops/yriser/) Documentation!** 📄

You are currently in the Getting Started section where you can find general information and requirements to help start with the tool.

* In the [Tutorials](tutorials/command.md) section you will see how to take advantage of all the features in Yriser.
* In the [Best Practices](tutorials/best-pratices/build.md) section you will see how to implement a tagging strategy.
* In the [Contact Us](contact.md) section you can find how to reach us in case of technical issues.
* In the [About](about.md) section you will find more information about the Yriser team and license.

## About Yriser

**Yriser** is an Open Source FinOps tool to perform AWS tagging best practices, tagging strategy, continuous adjustments in cloud optimization.

**Yriser** will help you answer these questions:

* How are tags enforced and what methods and automation will be used (proactive vs reactive)?
* How are tagging effectiveness and goals measured?
* How often should the tagging strategy be reviewed?
* Who drives improvements? How is this done?

[![Twitter URL](https://img.shields.io/twitter/url/https/twitter.com/toniblyx.svg?style=social&label=Follow%20%40cz_antoine)](https://twitter.com/cz_antoine)
<a href="https://www.linkedin.com/in/antoine-cichowicz-837575b1"><img alt="Linkedin" src="https://img.shields.io/badge/-Antoine-blue?style=flat-square&logo=Linkedin&logoColor=white"></a>

## Quick Start

Yriser is written in Go and uses the AWS SDK directly. Go 1.24 or newer is required to build it.

### Installation

Once Yriser repository is cloned, get into the folder and you can run it:

=== "Build from source"

    _Requirements_:

    * Go 1.24 or newer
    * AWS credentials, shared profile, SSO profile or IAM role

    _Commands_:

    ``` bash
    git clone https://github.com/yris-ops/yriser
    cd yriser
    go build -o yriser ./cmd/yriser
    ./yriser -v
    ```

=== "Docker"

    _Requirements_:

    * Have `docker` installed: https://docs.docker.com/get-docker/.
    * AWS credentials
    * In the command below, change `-v` to your local directory path in order to access the reports.

    _Commands_:

    ``` bash
    docker run -it \
    --name yriser \
    --env AWS_ACCESS_KEY_ID=$AWS_ACCESS_KEY_ID \
    --env AWS_SECRET_ACCESS_KEY=$AWS_SECRET_ACCESS_KEY \
    --env AWS_SESSION_TOKEN=$AWS_SESSION_TOKEN \
    -v /your/local/dir/config.txt:/home/yriser/config.txt \
    -v /your/local/dir/output:/home/yriser/output \
    czantoine/yriser:latest
    ```

=== "AWS CloudShell"

    _Requirements_:

    * Go 1.24 or newer
    * AWS CloudShell credentials

    _Commands_:

    ``` bash
    git clone https://github.com/yris-ops/yriser
    cd yriser
    go build -o yriser ./cmd/yriser
    ./yriser -v
    ```

### Configuration file 

Edit the configuration file 

``` shell
vi config.txt
```

Below `## TAG KEY` and between `## TAG VALUE` place your tag keys. 

Below `## TAG VALUE` and between `## END` place your tag values.

More options and execution methods are available in [Configuration file](tutorials/configuration-file.md).

## High level architecture

You can run Yriser from your workstation, an EC2 instance, ECS Fargate or any other container, Codebuild, CloudShell, Cloud9 and many more.

![Archi](img/hight-level-architecture.jpg)

## Basic Usage

``` shell
./yriser
```

Yriser uses the AWS SDK credential chain, including environment credentials, shared profiles, SSO and IAM roles.

By default, Yriser generates CSV, HTML and JSON reports. The HTML report includes the score and resource metrics, AWS identity, searchable findings, flexible tag values, export links and a light/dark theme toggle.

![Yriser report dashboard](tutorials/img/output-html.png)

More options and execution methods are available in [Commands](tutorials/command.md).

You can always use -h to access to the usage information and all the possible options:

``` shell
./yriser -h
```

To preview report generation without AWS credentials or API calls, run `./yriser -t`. Test mode simulates six AWS service types and disables external S3 and Slack actions.

### AWS

You can always use -a to access to the usage information and all the possible options:

``` shell
./yriser -a
```

Use a custom AWS profile with -p and/or AWS regions which you want to audit with -r:

``` shell
./yriser -p <aws_profile> -r "us-east-1 eu-west-1"
```

> By default, Yriser will scan all AWS regions.

See more details about AWS Authentication in [Requirements](getting-started/requirements.md).