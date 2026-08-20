---
page_title: "netra_dns_record Resource - Netra"
subcategory: ""
description: |-
  Manages a single DNS record in a Netra-managed zone. Changes are applied immediately via the configured DNS provider.
---

# netra_dns_record (Resource)

Manages a single DNS record in a Netra-managed zone. Changes are applied immediately via the configured DNS provider (Windows DNS, Route 53, Azure DNS, GCP Cloud DNS, or Cloudflare).

Changing `domain`, `name`, or `type` forces resource replacement (the existing record is deleted and a new one is created). Changing `value`, `ttl`, or `priority` performs an in-place update.

## Example Usage

### A Record

```hcl
resource "netra_dns_record" "web" {
  domain = "corp.local"
  name   = "web"
  type   = "A"
  value  = "10.1.50.100"
  ttl    = 300
}
```

### CNAME Record

```hcl
resource "netra_dns_record" "docs" {
  domain = "corp.local"
  name   = "docs"
  type   = "CNAME"
  value  = "web.corp.local"
}
```

### MX Record

```hcl
resource "netra_dns_record" "mx_primary" {
  domain   = "corp.local"
  name     = "@"
  type     = "MX"
  value    = "mail.corp.local"
  priority = 10
}
```

### TXT Record (SPF)

```hcl
resource "netra_dns_record" "spf" {
  domain = "corp.local"
  name   = "@"
  type   = "TXT"
  value  = "\"v=spf1 include:_spf.google.com ~all\""
}
```

### SRV Record

```hcl
resource "netra_dns_record" "sip" {
  domain   = "corp.local"
  name     = "_sip._tcp"
  type     = "SRV"
  value    = "sipserver.corp.local"
  priority = 10
  ttl      = 3600
}
```

### Multiple Records with for_each

```hcl
locals {
  records = {
    "app"  = { type = "A", value = "10.1.50.100" }
    "api"  = { type = "A", value = "10.1.50.101" }
    "cdn"  = { type = "CNAME", value = "cdn.provider.com" }
  }
}

resource "netra_dns_record" "managed" {
  for_each = local.records

  domain = "corp.local"
  name   = each.key
  type   = each.value.type
  value  = each.value.value
  ttl    = 300
}
```

### Dynamic Value from Another Resource

```hcl
resource "aws_instance" "app" {
  ami           = "ami-0c55b159cbfafe1f0"
  instance_type = "t3.micro"
}

resource "netra_dns_record" "app" {
  domain = "corp.local"
  name   = "app"
  type   = "A"
  value  = aws_instance.app.private_ip
  ttl    = 300
}
```

## Schema

### Required

- `domain` (String) — Zone name. Must be a domain managed by Netra (e.g. `corp.local`).
- `name` (String) — Record name relative to the zone. Use `@` for the zone apex.
- `type` (String) — Record type: `A`, `AAAA`, `CNAME`, `MX`, `TXT`, `SRV`, `PTR`, or `NS`.
- `value` (String) — Record value. Format depends on type (IP for A, hostname for CNAME, etc.).

### Optional

- `ttl` (Number) — Time-to-live in seconds. Default: `3600`. Range: 60–86400.
- `priority` (Number) — Priority for MX and SRV records. Ignored for other types.

### Read-Only

- `id` (String) — The Netra request ID created for this record.

## Import

Import existing DNS records into Terraform state using the format `"domain/name/type/value"`:

```bash
terraform import netra_dns_record.app "corp.local/app/A/10.0.0.5"
```

The record must already exist in Netra's zone browser (run a zone import first via the UI if needed).

### Import Examples

```bash
# A record
terraform import netra_dns_record.web "corp.local/web/A/10.1.50.100"

# CNAME
terraform import netra_dns_record.docs "corp.local/docs/CNAME/web.corp.local"

# MX
terraform import netra_dns_record.mx "corp.local/@/MX/mail.corp.local"

# Zone apex TXT
terraform import netra_dns_record.spf "corp.local/@/TXT/\"v=spf1 include:_spf.google.com ~all\""
```

## Drift Detection

The provider queries live DNS records from Netra on every `terraform plan`. If a record was modified or deleted outside Terraform (via the Netra UI, API, or directly on the DNS provider), the plan shows the drift and proposes to recreate or update the record.

## Audit Trail

Every `terraform apply` creates a request record in Netra with `source = "terraform"`. Filter the Audit Log by source or by the API token name to see all Terraform-managed changes.

## Destroy Behavior

`terraform destroy` submits a delete request for each managed record. The deletion is applied immediately via the DNS provider and recorded in Netra's audit log.
