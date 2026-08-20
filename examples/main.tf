terraform {
  required_providers {
    netra = {
      source  = "your-org/netra"
      version = "~> 1.0"
    }
  }
}

# Configure the provider.
# Credentials can also be set via NETRA_URL and NETRA_TOKEN environment variables.
provider "netra" {
  url   = "https://netra.corp.local"
  token = var.netra_token
}

variable "netra_token" {
  description = "Netra admin API token"
  type        = string
  sensitive   = true
}

# List all managed DNS zones (optional — useful for validation)
data "netra_domains" "all" {}

output "managed_zones" {
  value = [for d in data.netra_domains.all.domains : d.name if d.enabled]
}

# Create an A record
resource "netra_dns_record" "app" {
  domain = "corp.local"
  name   = "app"
  type   = "A"
  value  = "10.0.0.5"
  ttl    = 300
}

# Create a CNAME
resource "netra_dns_record" "app_alias" {
  domain = "corp.local"
  name   = "app-v2"
  type   = "CNAME"
  value  = "app.corp.local"
  ttl    = 300
}

# Create an MX record
resource "netra_dns_record" "mail" {
  domain   = "corp.local"
  name     = "@"
  type     = "MX"
  value    = "mail.corp.local"
  ttl      = 3600
  priority = 10
}

# Create a TXT record (SPF)
resource "netra_dns_record" "spf" {
  domain = "corp.local"
  name   = "@"
  type   = "TXT"
  value  = "v=spf1 include:corp.local ~all"
  ttl    = 3600
}
