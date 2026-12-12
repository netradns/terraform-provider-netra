# Terraform Provider for Netra

Manage DNS records in [Netra](https://netradns.com) using Terraform. Changes are applied immediately via the appropriate DNS provider — no approval queue. By the time Terraform runs, the change has already been reviewed via a pull request.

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
| `token` | string | Yes | Admin API token from Settings → API Tokens |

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

#### Attribute Reference

In addition to all arguments above, the following attributes are exported:

| Attribute | Description |
|-----------|-------------|
| `id` | The Netra request ID created for this record |
| `status` | Final status after apply: `applied` or `failed` |
| `applied_at` | Timestamp when the record was applied to DNS |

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

# MX (include priority in value)
terraform import netra_dns_record.mx "corp.local/@/MX/mail.corp.local"

# Zone apex TXT
terraform import netra_dns_record.spf "corp.local/@/TXT/\"v=spf1 include:_spf.google.com ~all\""
```

---

## State Management

### What Happens Outside Terraform

If a record is modified or deleted outside Terraform (via the Netra UI, API, or another tool):

- `terraform plan` detects the drift and shows the difference
- `terraform apply` recreates or updates the record to match your configuration
- No manual intervention required — Terraform's state reconciliation handles it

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
| `Invalid record name` | Name contains invalid characters | Use alphanumeric, hyphens, underscores, dots, or `@` |
| `A record value must be a valid IPv4 address` | Wrong format for A record | Use dotted-quad format (e.g. `10.0.0.1`) |
| `401 Unauthorized` | Token expired, revoked, or invalid | Create a new admin token in Settings → API Tokens |
| `Connection refused` | Netra instance unreachable | Check NETRA_URL and network connectivity |
| `DNS apply failed` | The DNS provider rejected the change | Check Netra UI for the error detail on the request |
| Windows DNS password rejected | The Windows DNS server rejected the password stored in Netra (Netra releases with Windows DNS credential protection return this message) | Update the stored Windows DNS password in Netra, then re-run `terraform apply` |
| `Something went wrong (reference <id>)` | Unexpected error inside Netra | Look up the reference ID in the Netra server logs |

The provider shows Netra's own error message and the HTTP status in the Terraform diagnostic, for example `API error 400: <message from Netra>`.

### Timeouts

The provider uses a 30-second timeout for API calls. If Netra is under heavy load or the DNS provider is slow, applies may time out. Retry with `terraform apply` — Terraform's state tracking prevents duplicate records.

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

### Generating go.sum (one-time setup)

The repository does not yet contain a `go.sum` file, so CI fails until one is committed. The maintainer does this once:

1. In GitHub, open Actions > **Update go.sum** > Run workflow. (The repository setting "Allow GitHub Actions to create and approve pull requests" must be enabled.)
2. Review and merge the pull request it opens. It contains only `go.mod` and `go.sum`.
3. From then on CI enforces the lockfile (`-mod=readonly`), and releases use exactly the committed dependencies.

### Releasing

Releases are built by `.github/workflows/release.yml` when a `v*` tag is pushed. The workflow checks out the tagged commit, runs `go mod verify` and `go test ./...`, then runs GoReleaser, which builds all platforms and signs the checksums with the maintainer's GPG key. The workflow does not modify the repository or move the tag.

```bash
git tag v1.1.0
git push origin v1.1.0
```

---

## Upgrading

### From 0.x to 1.x

No breaking changes. The provider configuration and resource schema are unchanged. Run `terraform init -upgrade` to pull the new version.

### State Compatibility

The state format is stable across versions. No state migration is required when upgrading.
