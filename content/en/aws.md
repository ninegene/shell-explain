---
schema_version: 1
id: aws
title: aws
summary: Work with Amazon Web Services from the command line.
aliases: []
tags: [cloud, aws, devops]
implementations: [upstream]
updated: 2026-12-12
popularity: 2
references:
  - https://docs.aws.amazon.com/cli/latest/reference/
---
## Common
### Overview
`aws` is the AWS command-line interface. Every command has the form `aws SERVICE ACTION`, for example `aws s3 ls`, and each one sends a signed request to AWS using the credentials in your configuration or environment. The results are JSON by default, which `jq` or the `--query` option can pick apart. Because every call can read, create, change or delete real resources and cost money, treat it with care.

### Background
`aws` is the AWS CLI version 2, documented in the AWS CLI reference. The tool tested here is aws-cli 2.38. No example on this page calls a cloud service: the executed ones read the tool's own settings in a clean home folder with no credentials, and the ones that would call a service are reviewed only. The examples that call AWS (such as `aws sts get-caller-identity`) are reviewed only.

### Use case: How do I see where credentials would come from?
`configure list` shows each source; blank values mean none is set.

```sh
aws configure list 2> /dev/null | head -n 1
```

### Use case: How do I read one setting?
The status is 1 and nothing is printed when it is not set.

```sh
aws configure get region; echo "status $?"
```

### Use case: How do I see who my credentials belong to?
Reviewed only: it calls AWS and needs credentials.

```sh
aws sts get-caller-identity
```

### Use case: How do I check the account of a profile before changing anything?
`--profile` names it. Reviewed only.

```sh
aws sts get-caller-identity --profile demo
```

### Use case: How do I sign in with single sign-on?
Reviewed only: it opens a browser and needs an account.

```sh
aws sso login --profile demo
```

### Use case: How do I list the profiles I have set up?
Reviewed only: the answer depends on your own configuration.

```sh
aws configure list-profiles
```

### Use case: How do I list my S3 buckets?
Reviewed only: it calls AWS.

```sh
aws s3 ls
```

### Use case: How do I preview an upload before doing it?
`--dryrun` prints what would be copied and copies nothing. Reviewed only.

```sh
aws s3 sync ./site s3://example-bucket --dryrun
```

### Use case: How do I pick one field from a JSON answer?
`--query` takes a JMESPath expression. Reviewed only.

```sh
aws ec2 describe-instances --query 'Reservations[].Instances[].InstanceId' --output text
```

### Use case: How do I read the help of a service?
Reviewed only: the text changes with each release.

```sh
aws s3 help
```

### Examples
Print the installed version (reviewed only):

```sh
aws --version
```

### Subcommands
`aws configure` sets up credentials and a default region. `aws sts get-caller-identity` shows the current account. `aws s3` works with buckets and objects. `aws ec2` works with virtual machines. `aws help` lists the services.

### Common mistakes
Know which account and region a command will use before you run one that changes something: `aws sts get-caller-identity` shows the account, and `AWS_PROFILE` and `AWS_REGION` change it without a visible sign. Prefer short-lived credentials from a login (`aws sso login`) to long-lived keys, and never put keys in scripts, shell history or a repository. Commands such as `aws s3 rm --recursive` and `aws ec2 terminate-instances` delete real things and have no undo: try with `--dryrun` where it exists. Results can be long, and a service may page them. Calls cost money, and some are slow.

### Portability
The commands are the same on every system. Version 1 and version 2 of the CLI differ in output defaults and login, so check `aws --version`. Only the two `aws configure` checks that read local settings (the first lines of `configure list` and `configure get region`) were executed, on aws-cli 2.38 in a clean home folder (see the development guide for the exact check); the other use cases call AWS and are reviewed only.

## Upstream
### About upstream aws
This is the upstream AWS CLI v2. It is one program everywhere; what differs is the version.
