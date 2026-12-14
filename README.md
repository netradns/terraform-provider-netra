# Terraform Provider for Netra

Manage DNS records in [Netra](https://netradns.com) using Terraform. Changes are applied immediately via the appropriate DNS provider — no approval queue. By the time Terraform runs, the change has already been reviewed via a pull request. Outside a Netra maintenance window, a change is approved and applied when the window opens; the provider records it with a warning.

## Requirements

- Terraform >= 1.5
- Go >= 1.26 (to build from source; the exact version is set by the `go` directive in `go.mod`)
- A Netra instance with at least one DNS provider configured
- An admin API token (Settings → API Tokens)

---

## Provider Configuration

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
```

### Provider Arguments

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `url` | string | Yes | Base URL of your Netra instance (e.g. `https://netra.corp.local`) |
| `token` | string | Yes | Admin API token from Settings → API Tokens. The provider checks it when it starts (a wrong, expired or revoked token fails at once; a token without the admin role gives a warning, since only `netra_dns_record` needs admin) |

### Environment Variables

Provider arguments can be set via environment variables. Environment variables take lowest precedence (provider block overrides them).

| Variable | Maps to |
|----------|---------|
| `NETRA_URL` | `url` |
| `NETRA_TOKEN` | `token` |

```bash
export NETRA_URL=https://netra.corp.local
export NETRA_TOKEN=dnsf_your_token_here
```

---

## Resources

### `netra_dns_record`

Manages a single DNS record in a Netra-managed zone.

```hcl
resource "netra_dns_record" "app" {
  domain = "corp.local"
  name   = "app"
  type   = "A"
  value  = "10.0.0.5"
  ttl    = 300
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `domain` | string | Yes | Zone name. Must be a domain managed by Netra. |
| `name` | string | Yes | Record name. Use `@` for the zone apex. |
| `type` | string | Yes | Record type: `A`, `AAAA`, `CNAME`, `MX`, `TXT`, `SRV`, `PTR`, `NS` |
| `value` | string | Yes | Record value. Format depends on type (IP for A, hostname for CNAME, etc.) |
| `ttl` | number | No | Time-to-live in seconds. Default: `3600`. Range: 60–86400. |
| `priority` | number | No | Priority for MX and SRV records. Ignored for other types. |
| `change_ticket` | string | No | Change ticket reference (e.g. a ServiceNow CR or Jira key), sent with every create, update and delete. Required when Netra's Settings → Change Management requires a ticket for the domain (Netra answers `400` with `code: change_ticket` otherwise), unless the admin allows pipelines and Terraform to make standard changes. |

#### Attribute Reference

In addition to all arguments above, the following attributes are exported:

| Attribute | Description |
|-----------|-------------|
| `id` | The Netra request ID of the change that created this record (it does not change on updates) |

#### Force Replacement

Changing `domain`, `name`, or `type` forces a new resource (the existing record is deleted and a new one is created). Changing `value`, `ttl`, or `priority` performs an in-place update.

---

## Examples

### A Record (Basic)

```hcl
resource "netra_dns_record" "web" {
  domain = "corp.local"
  name   = "web"
  type   = "A"
  value  = "10.1.50.100"
  ttl    = 300
}
```

### CNAME Record (Alias)

```hcl
resource "netra_dns_record" "docs" {
  domain = "corp.local"
  name   = "docs"
  type   = "CNAME"
  value  = "web.corp.local"
}
```

### MX Record (Mail)

```hcl
resource "netra_dns_record" "mx_primary" {
  domain   = "corp.local"
  name     = "@"
  type     = "MX"
  value    = "mail.corp.local"
  priority = 10
}

resource "netra_dns_record" "mx_backup" {
  domain   = "corp.local"
  name     = "@"
  type     = "MX"
  value    = "mail2.corp.local"
  priority = 20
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

### Multiple Domains

```hcl
locals {
  records = {
    "app.corp.local"     = { domain = "corp.local", name = "app", type = "A", value = "10.1.50.100" }
    "api.corp.local"     = { domain = "corp.local", name = "api", type = "A", value = "10.1.50.101" }
    "cdn.example.com"    = { domain = "example.com", name = "cdn", type = "CNAME", value = "cdn.provider.com" }
  }
}

resource "netra_dns_record" "managed" {
  for_each = local.records

  domain = each.value.domain
  name   = each.value.name
  type   = each.value.type
  value  = each.value.value
  ttl    = lookup(each.value, "ttl", 3600)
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

---

## Data Sources

### `netra_domains`

Lists all DNS zones managed by Netra. Useful for validation or dynamic record generation.

```hcl
data "netra_domains" "all" {}

output "zones" {
  value = [for d in data.netra_domains.all.domains : d.name if d.enabled]
}
```

#### Attribute Reference

| Attribute | Description |
|-----------|-------------|
| `domains` | List of domain objects |
| `domains[].id` | Domain ID |
| `domains[].name` | Domain name (e.g. `corp.local`) |
| `domains[].enabled` | Whether the domain is active |
| `domains[].environment` | Environment tag (e.g. `production`, `staging`) |
| `domains[].server_id` | Associated DNS provider ID |

---

## Importing Existing Records

Import DNS records that already exist in Netra into your Terraform state:

```bash
terraform import netra_dns_record.app "corp.local/app/A/10.0.0.5"
```

Format: `"domain/name/type/value"`

The record must already be imported in Netra's zone browser (run a zone import first via the UI).

### Import Examples

```bash
# A record
terraform import netra_dns_record.web "corp.local/web/A/10.1.50.100"

# CNAME
terraform import netra_dns_record.docs "corp.local/docs/CNAME/web.corp.local"

# MX (the host; add priority = ... to the resource)
terraform import netra_dns_record.mx "corp.local/@/MX/mail.corp.local"

# Zone apex TXT
terraform import netra_dns_record.spf "corp.local/@/TXT/\"v=spf1 include:_spf.google.com ~all\""
```

---

## State Management

### What Happens Outside Terraform

On every `terraform plan` the provider looks the record up in Netra's zone snapshot (Netra's last sync of the zone). Values are compared the way DNS servers list them, so `web.corp.local` matches `web.corp.local.`, an MX `mail.corp.local` with `priority = 10` matches `10 mail.corp.local.`, an SRV `5 5060 sip.corp.local` with `priority = 10` matches `10 5 5060 sip.corp.local.`, a TXT value matches with or without quotes, and IPv6 addresses match in any notation.

- A TTL changed outside Terraform shows as a difference, and `terraform apply` sets it back.
- A record that is not in the snapshot stays in state, with a warning. The snapshot can lag behind (a record created a moment ago, or a change held for a maintenance window, is not in it until the next sync), and removing the record from state made the next apply create it a second time. If a record really was deleted outside Terraform, recreate it with `terraform apply -replace=netra_dns_record.<name>`.

### Maintenance Windows

If Netra has a maintenance window and a change is made outside it, Netra approves the change and applies it when the window opens. The provider records the resource and shows a warning with the Netra request ID; it does not report an error (an error made the next apply submit the change again).

### Destroy Behavior

`terraform destroy` submits a delete request for each managed record. The deletion is applied immediately via the DNS provider and recorded in Netra's audit log with `source = "terraform"`.

### Sensitive Values

The provider token is marked as sensitive in Terraform state. However, DNS record values (IP addresses, hostnames) are stored in plain text in state — this is standard for DNS providers. Do not store Terraform state files in insecure locations.

---

## CI/CD Usage

### GitHub Actions

```yaml
jobs:
  dns:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: hashicorp/setup-terraform@v3
      - run: terraform init
      - run: terraform apply -auto-approve
        env:
          NETRA_URL: ${{ secrets.NETRA_URL }}
          NETRA_TOKEN: ${{ secrets.NETRA_TOKEN }}
```

### GitLab CI

```yaml
dns:
  image: hashicorp/terraform:latest
  script:
    - terraform init
    - terraform apply -auto-approve
  variables:
    NETRA_URL: $NETRA_URL
    NETRA_TOKEN: $NETRA_TOKEN
```

### Azure DevOps

```yaml
- task: TerraformCLI@0
  inputs:
    command: apply
    commandOptions: -auto-approve
  env:
    NETRA_URL: $(NETRA_URL)
    NETRA_TOKEN: $(NETRA_TOKEN)
```

---

## Error Handling

### Common Errors

| Error | Cause | Fix |
|-------|-------|-----|
| `Domain not managed by Netra` | The `domain` value doesn't match any domain in Netra | Add the domain in Settings → Domains first |
| `Invalid record type` | Unsupported type value | Use one of: A, AAAA, CNAME, MX, TXT, SRV, PTR, NS |
| `Change Ticket is required for changes to <domain>. Send it as change_ticket.` | Netra requires a change ticket for this domain | Set `change_ticket` on the resource, or ask the Netra admin to allow pipeline standard changes |
| `Invalid record name` | Name contains invalid characters | Use alphanumeric, hyphens, underscores, dots, or `@` |
| `A record value must be a valid IPv4 address` | Wrong format for A record | Use dotted-quad format (e.g. `10.0.0.1`) |
| `the API token was not accepted by Netra` / `401 Unauthorized` | Token expired, revoked, or invalid | Create a new admin token in Settings → API Tokens |
| `Connection refused` | Netra instance unreachable | Check NETRA_URL and network connectivity |
| `DNS apply failed` | The DNS provider rejected the change | Check Netra UI for the error detail on the request |
| Windows DNS password rejected | The Windows DNS server rejected the password stored in Netra (Netra releases with Windows DNS credential protection return this message) | Update the stored Windows DNS password in Netra, then re-run `terraform apply` |
| `Something went wrong (reference <id>)` | Unexpected error inside Netra | Look up the reference ID in the Netra server logs |

The provider shows Netra's own error message and the HTTP status in the Terraform diagnostic, for example `API error 400: <message from Netra>`.

### Timeouts

The provider waits up to 150 seconds for Netra, longer than Netra itself allows a request (120 seconds; a Windows DNS change has a 100-second budget). It used to give up after 30 seconds, so a slow change was reported as failed while Netra still made it. If a call does time out, check the request in Netra before running `terraform apply` again.

---

## Audit Trail

Every `terraform apply` creates a request record in Netra:

- **Source**: `terraform`
- **Actor**: The name of the API token used
- **Status**: `applied` (success) or `failed` (error)
- **Visibility**: Full request lifecycle in the Audit Log

Filter the audit log by `source = terraform` or by the token name to see all IaC-managed changes.

---

## Building from Source

```bash
go build -o terraform-provider-netra .
```

To use a local build with Terraform, add a `dev_overrides` block to `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "netradns/netra" = "/path/to/terraform-provider"
  }
  direct {}
}
```

### Running Tests

```bash
go test ./... -v
```

### Continuous Integration

Every pull request and every push to `main` runs `go mod verify`, `go vet ./...`, `go build ./...` and `go test ./...` with `GOFLAGS=-mod=readonly` (`.github/workflows/ci.yml`). Dependabot opens weekly update pull requests for Go modules and GitHub Actions. All GitHub Actions are pinned to full commit SHAs.

### go.sum

CI (`.github/workflows/ci.yml`) enforces `go.sum` on every pull request and push (`GOFLAGS=-mod=readonly`, `go mod verify`). If `go.sum` is ever missing, the CI run on `main` generates it with `go mod tidy` (every module is verified against the Go checksum database, sum.golang.org), runs vet, build and tests with it, and commits it back to `main`. Nothing has to be done by hand. Releases require `go.sum` in the tagged commit, so pull `main` (with the CI-generated `go.sum`) before tagging.

### Releasing

Releases are built by `.github/workflows/release.yml` when a `v*` tag is pushed. The workflow checks out the tagged commit, runs `go mod verify` and `go test ./...`, then runs GoReleaser, which builds all platforms (binary `terraform-provider-netra_v<version>`), publishes `terraform-registry-manifest.json` (plugin protocol 6, which the Terraform Registry needs) and signs the checksums with the maintainer's GPG key. The workflow does not modify the repository or move the tag.

Repository secrets: `GPG_PRIVATE_KEY` (the armored private signing key) and, if that key has one, `PASSPHRASE`.

```bash
git tag v1.1.1
git push origin v1.1.1
```

---

## Upgrading

### From 0.x to 1.x

No breaking changes. The provider configuration and resource schema are unchanged. Run `terraform init -upgrade` to pull the new version.

### State Compatibility

The state format is stable across versions. No state migration is required when upgrading.
