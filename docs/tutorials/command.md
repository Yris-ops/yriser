# Command

## Build

Build the Go CLI from the repository root:

``` shell
go build -o yriser ./cmd/yriser
```

Yriser keeps the existing short options. For example:

``` shell
./yriser -h
./yriser -p <aws_profile> -r "us-east-1 eu-west-1"
./yriser -o -j
./yriser -s <bucket-name>
./yriser -w <webhook-url>
```

It writes CSV, HTML and JSON reports under `output/` by default. `-u` disables CSV and must be combined with `-o -j`.

## Test mode

Generate sample reports from simulated AWS resources without credentials or AWS API calls:

``` shell
./yriser -t
```

By default, the simulation uses `us-east-1`. It includes EC2, S3, Lambda, RDS, DynamoDB and CloudWatch resources, with valid tags, invalid values, an untagged resource, an extra tag and flexible values. You can select a region with `-r`. S3 uploads (`-s`) and Slack notifications (`-w`) are disabled in test mode.

## Help

Display help documentation:

``` shell
./yriser -h
```

## Yriser Version 

Show Yriser version:

``` shell
./yriser -v
```

## Hide Yriser Banner

Yriser can run without showing its banner:

``` shell
./yriser -b
```

## Display Configuration file

Show `config.txt` file:

``` shell
./yriser -c
```
## Disable HTML output

Only CLI Input without HTML

``` shell
./yriser -o
```

> Do not disable output without CSV (command -u) for the HTML outputs

## Disable CSV output

Only CLI Input without CSV

``` shell
./yriser -u -o -j
```

## Disable JSON output

Only CLI Input without JSON.

``` shell
./yriser -j
```

> Do not disable output without CSV (command -u) for the JSON outputs

## Slack

Send report result to Slack

``` shell
./yriser -w <webhook_token>
```

## AWS

### AWS - Display help documentation

Display help documentation for AWS provider:

``` shell
./yriser -a
```

### Scan specific AWS Region

Yriser can scan specific region(s) with:

``` shell
./yriser -r "us-east-1 eu-west-1"
```

### Use AWS Profile

Yriser can use your custom AWS Profile with:

``` shell
./yriser -p <aws_profile>
```

### Send report to AWS S3 Bucket

To save your report in an S3 bucket, use -s to be uploaded to S3:

``` shell
./yriser -s bucket-yriser-demo
```