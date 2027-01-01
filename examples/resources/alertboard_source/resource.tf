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
