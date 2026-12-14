---
page_title: "Netra Provider"
subcategory: ""
description: |-
  The Netra provider manages DNS records through a Netra instance — a multi-provider DNS management platform with approval workflows, drift detection, and audit logging.
---

# Netra Provider

The Netra provider manages DNS records through a [Netra](https://netradns.com) instance. Changes are applied immediately via the appropriate DNS provider (Windows DNS, Route 53, Azure DNS, GCP Cloud DNS, or Cloudflare). By the time Terraform runs, the change has already been reviewed via a pull request — the PR review process serves as your approval gate. Outside a Netra maintenance window, a change is approved and applied when the window opens; the provider records it with a warning.

## Requirements

- Terraform >= 1.5
- A running Netra instance with at least one DNS provider configured
- An admin API token (create one in Settings → API Tokens)
- Go >= 1.26 only if you build the provider from source. Release binaries need no Go installation.

## Error Messages

When Netra rejects a request, the Terraform error includes Netra's own message and the HTTP status, for example `API error 400: <message from Netra>`. This includes the message returned when a Windows DNS server rejects the password stored in Netra: update the password in Netra and run `terraform apply` again.

## Example Usage

```hcl
terraform {
  required_providers {
    netra = {
      source  = "netradns/netra"
      version = "~> 1.0"
    }
  }
}

provider "netra" {
  url   = "https://netra.corp.local"
  token = var.netra_token
}

resource "netra_dns_record" "app" {
  domain = "corp.local"
  name   = "app"
  type   = "A"
  value  = "10.0.0.5"
  ttl    = 300
}
```

## Authentication

The provider requires a Netra URL and an admin API token. These can be set in the provider block or via environment variables.

### Environment Variables

| Variable | Description |
|----------|-------------|
| `NETRA_URL` | Base URL of your Netra instance |
| `NETRA_TOKEN` | Admin API token |

Environment variables are used as fallbacks when the provider block attributes are not set.

## Schema

### Optional

- `url` (String) — Base URL of your Netra instance (e.g. `https://netra.corp.local`). Can also be set via `NETRA_URL` environment variable.
- `token` (String, Sensitive) — Admin API token from Settings → API Tokens. Can also be set via `NETRA_TOKEN` environment variable.
