<div align="center">

<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg">
    <img src=".github/assets/wordmark.svg" alt="Alert Board Provider" height="48">
  </picture>
</h1>

**Manage Alert Board sources, Heartbeats and Telegram channels with OpenTofu.**

[![Version](https://img.shields.io/github/v/release/ostendorf-cloud/terraform-provider-alertboard?style=flat-square&labelColor=24292f&color=00656e)](https://github.com/ostendorf-cloud/terraform-provider-alertboard/releases/latest)
[![License](https://img.shields.io/badge/license-Apache--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/terraform-provider-alertboard/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/terraform-provider-alertboard/actions/workflows/check.yaml)
[![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ostendorf-cloud/terraform-provider-alertboard?label=scorecard&style=flat-square&labelColor=24292f&color=00656e)](https://scorecard.dev/viewer/?uri=github.com/ostendorf-cloud/terraform-provider-alertboard)

**[📚 Documentation](docs/index.md)** · **[🤝 Contributing](CONTRIBUTING.md)** · **[🔒 Security](https://github.com/ostendorf-cloud/terraform-provider-alertboard/security)**

</div>

---

## ✨ What it is

The provider connects OpenTofu to one [Alert Board](https://github.com/ostendorf-cloud/alert-board) organization. You can define an Alertmanager source alongside your cluster and a Heartbeat alongside the backup job it monitors.

## 💡 Why use it

- Write-only arguments keep source tokens, ping tokens and Telegram bot tokens out of state. Ephemeral variables also keep them out of saved plans.
- Import existing sources, Heartbeats and channels by ID to manage them without recreating them.
- Use data sources to look up objects that another team manages. For example, read the intake URL of an existing source for your Alertmanager configuration.

## 📋 What you need

| Software | Version |
| --- | --- |
| OpenTofu | 1.11 or later for write-only arguments |
| Terraform | 1.11 or later for write-only arguments. The acceptance suite runs on OpenTofu. |
| Alert Board | 0.8.0 matches the API schema and acceptance tests. |

## 📦 Install

OpenTofu resolves `ostendorf-cloud/alertboard` from the [OpenTofu Registry](https://registry.opentofu.org/ostendorf-cloud/alertboard). Once the registry lists version `0.1.0`, save the following configuration as `main.tf` in an empty directory. Replace the API address and organization ID with your own.

Provider 0.1.0 predates Opsgenie support. With that version, omit the `truenas_token` variable, the `truenas` resource and the `TF_VAR_truenas_token` export below. To use TrueNAS, update the version pin to a release that supports `opsgenie`.

```terraform
terraform {
  required_version = ">= 1.11.0"

  required_providers {
    alertboard = {
      source  = "ostendorf-cloud/alertboard"
      version = "= 0.1.0"
    }
  }
}

# The token comes from the environment variable ALERTBOARD_TOKEN.
provider "alertboard" {
  endpoint        = "https://api.example.com"
  organization_id = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e"
}

variable "source_token" {
  description = "Token of the source: abs_ and 43 random characters"
  type        = string
  ephemeral   = true
  sensitive   = true
}

resource "alertboard_source" "cluster" {
  name   = "Production cluster"
  kind   = "alertmanager"
  notify = true

  token_wo         = var.source_token
  token_wo_version = 1
}

variable "truenas_token" {
  description = "Token for TrueNAS with the abs_ prefix and 43 random characters"
  type        = string
  ephemeral   = true
  sensitive   = true
}

resource "alertboard_source" "truenas" {
  name = "TrueNAS"
  kind = "opsgenie"

  token_wo         = var.truenas_token
  token_wo_version = 1
}

variable "ping_token" {
  description = "Secret of the ping address: abp_ and 43 random characters"
  type        = string
  ephemeral   = true
  sensitive   = true
}

resource "alertboard_heartbeat" "backup" {
  name             = "Nightly backup"
  interval_seconds = 86400
  grace_seconds    = 3600

  token_wo         = var.ping_token
  token_wo_version = 1
}
```

## 🚀 Quick start

On **API tokens** in Alert Board, create a token with **Manage sources, Heartbeats and channels** access. Set `ALERTBOARD_TOKEN` to that token in your shell. Generate the three resource tokens once with OpenSSL.

```sh
export TF_VAR_source_token="abs_$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')"
export TF_VAR_truenas_token="abs_$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')"
export TF_VAR_ping_token="abp_$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')"
tofu init
tofu apply
```

Review the plan for three new resources (two with 0.1.0) before you confirm. Keep the tokens in a secret manager for later runs. To rotate a token, change its value and increment its resource’s `token_wo_version`.

## 📚 Resources and data sources

| Type | Name | Use |
| --- | --- | --- |
| Resource | [`alertboard_source`](docs/resources/source.md) | Configure an alert source and its intake token. |
| Resource | [`alertboard_heartbeat`](docs/resources/heartbeat.md) | Set the expected ping interval and grace period for a job. |
| Resource | [`alertboard_channel`](docs/resources/channel.md) | Send notifications to a Telegram chat. |
| Data source | [`alertboard_source`](docs/data-sources/source.md) | Look up the intake URL for a source. |
| Data source | [`alertboard_heartbeat`](docs/data-sources/heartbeat.md) | Read the current state of a Heartbeat. |
| Data source | [`alertboard_channel`](docs/data-sources/channel.md) | Find the Telegram chat ID of a channel. |

## ⚙️ Provider settings

Set each value in the [provider block](docs/index.md) or its environment variable. The provider uses the environment when you omit an argument.

| Argument | Environment variable | Value |
| --- | --- | --- |
| `endpoint` | `ALERTBOARD_ENDPOINT` | Alert Board API URL with `https` or `http` |
| `organization_id` | `ALERTBOARD_ORGANIZATION_ID` | Organization UUID |
| `token` | `ALERTBOARD_TOKEN` | API token with the `manage` scope |

## 📄 License

The provider uses the [Apache License 2.0](LICENSE). Two [test fixtures](NOTICE) retain the [Elastic License 2.0](LICENSE.Elastic-2.0).
