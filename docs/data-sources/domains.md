---
page_title: "netra_domains Data Source - Netra"
subcategory: ""
description: |-
  Lists all DNS zones managed by Netra. Useful for validation or dynamic record generation.
---

# netra_domains (Data Source)

Lists all DNS zones managed by Netra. Useful for validating domain names before creating records, or for dynamically generating resources across all managed zones.

## Example Usage

### List All Enabled Zones

```hcl
data "netra_domains" "all" {}

output "active_zones" {
  value = [for d in data.netra_domains.all.domains : d.name if d.enabled]
}
```

### Create Records Across All Domains

```hcl
data "netra_domains" "all" {}

resource "netra_dns_record" "monitoring" {
  for_each = { for d in data.netra_domains.all.domains : d.name => d if d.enabled }

  domain = each.value.name
  name   = "monitoring"
  type   = "A"
  value  = "10.0.0.50"
  ttl    = 300
}
```

## Schema

### Read-Only

- `domains` (List of Object) — All DNS zones managed by Netra.

Each domain object contains:

| Attribute | Type | Description |
|-----------|------|-------------|
| `id` | Number | Domain ID in Netra |
| `name` | String | Zone name (e.g. `corp.local`) |
| `server` | String | DNS server/provider name assigned to this zone |
| `enabled` | Boolean | Whether the zone is currently active |
