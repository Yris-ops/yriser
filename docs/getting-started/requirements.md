# Requirements

## Go

Build Yriser with Go 1.24 or newer:

``` shell
go build -o yriser ./cmd/yriser
```

The executable can be cross-compiled for Linux, macOS and Windows.

## AWS access

Yriser uses the AWS SDK credential chain. It supports environment credentials, shared AWS config/credentials files (including SSO profiles), and instance or container roles. See the [AWS authentication guide](../tutorials/aws/authentication.md) for credential setup.

The default inventory requires `sts:GetCallerIdentity` and `tag:GetResources`. When using an AWS Config aggregator, the caller also needs `config:SelectAggregateResourceConfig`, and AWS Config must be recording the relevant resource types in source accounts and regions. The optional S3 upload requires permission to write objects to the destination bucket.

Environment credentials can be supplied as follows:

``` shell
export AWS_ACCESS_KEY_ID="ASXXXXXXX"
export AWS_SECRET_ACCESS_KEY="XXXXXXXXX"
export AWS_SESSION_TOKEN="XXXXXXXXX"
```