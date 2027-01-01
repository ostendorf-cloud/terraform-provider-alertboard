---
page_title: "alertboard_source Resource"
description: |-
  A system that pushes its alerts to Alert Board.
---

# alertboard_source (Resource)

A system that pushes its alerts to Alert Board.

## Example

```terraform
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
```

In the TrueNAS Opsgenie alert service, paste `alertboard_source.truenas.intake_url` as returned. Enter the raw `abs_` token from `var.truenas_token` in **API Key**. TrueNAS appends `/v2/alerts` to the URL and sends `Authorization: GenieKey <key>` itself.

## Schema

### Required

- `kind` (String) Alert format, `alertmanager`, `uptime_kuma` or `opsgenie`. A change replaces the source.
- `name` (String) Name on the board, 1 to 80 characters without white space at the ends.
- `token_wo` (String, Sensitive, Write-only) Token that the source delivers with: `abs_` and 43 to 128 characters of `A-Z`, `a-z`, `0-9`, `-` and `_`, at least 16 of them different.
- `token_wo_version` (Number) Version of the secret, a whole number. A change sends `token_wo` again. The version of the secret in your secret store fits here.

### Optional

- `notify` (Boolean) Whether alerts of the source send messages. Default `false`.
- `stale_after_hours` (Number) Hours before an Alertmanager alert goes stale without a repeat, 1 to 720. Default `24`. Uptime Kuma monitors and Opsgenie alerts never go stale.

### Read-Only

- `created_at` (String) Time of the creation.
- `id` (String) ID of the source.
- `intake_url` (String) Address that the source delivers to.

## Import

The import takes the ID of the source.

```terraform
import {
  to = alertboard_source.cluster
  id = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e"
}
```

The command does the same:

```sh
tofu import alertboard_source.cluster 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
```

Import leaves `token_wo_version` out of state, so the first apply sends `token_wo`. Supply a fresh token before you apply. Alert Board refuses the current one with "The secret is in use".

## Rotate the secret

1. Generate a new secret:

   ```sh
   printf 'abs_%s' "$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')"
   ```

2. Pass it in `token_wo` and raise `token_wo_version`.
3. Run `tofu apply`. The old token stops working at once, so give the new one to the source right after it.

If you change only `token_wo`, the plan is empty and Alert Board keeps the old secret.
