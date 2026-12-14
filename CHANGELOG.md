# Changelog

## 1.1.1
(The v1.1.0 tag was never published: its release run had no go.sum. This release contains everything listed here.)
- Fixed: every update of a `netra_dns_record` failed with "Provider produced inconsistent result after apply", because the update replaced `id` with the new request ID. The `id` now stays the one from the create.
- Fixed: records listed differently by the DNS server (a trailing dot or other case on host names, MX as "preference host", SRV as "priority weight port target", TXT in quotes, IPv6 in another notation) were never found on refresh, so they were removed from state and created again on the next apply. Values are now compared allowing for this, for refresh and import.
- Changed: a record that is not in Netra's zone snapshot stays in state with a warning instead of being removed. The snapshot can lag behind, and removing the record made the next apply create it a second time. Use `terraform apply -replace` for a record deleted outside Terraform.
- Changed: a change Netra holds for its maintenance window (HTTP 202) is recorded with a warning instead of failing the apply (a failure made the next apply submit it again). A 2xx response that does not confirm the change is now always an error.
- Changed: the provider checks the API token when it starts (`GET /api/auth/me`); `/api/health` needs no token, so a wrong token was only noticed at the first change. A token without the admin role gives a warning.
- Changed: API calls wait up to 150 seconds (was 30), longer than Netra allows a request, so a slow Windows DNS change is no longer reported as failed while Netra still makes it.
- Fixed: the `netra_domains` data source returns an empty list instead of null when Netra has no domains.
- Added: optional `change_ticket` attribute on `netra_dns_record`, sent with every create, update and delete, for Netra installations that require a change ticket (Netra 1.3.0 requires one from Terraform too when its change-ticket policy is on, unless Terraform may make standard changes).
- Release: the Terraform Registry manifest (plugin protocol 6) is published with each release and the binary is named `terraform-provider-netra_v<version>`, as the Registry expects; the release workflow accepts a passphrase-protected GPG key (`PASSPHRASE` secret); CI runs tests with a read-only token, and only a separate job on `main` can commit a generated go.sum.
- Docs: removed the `status` and `applied_at` attributes from the README (they never existed), corrected the MX import example and the example's provider source (`netradns/netra`).
- CI generates and commits go.sum automatically if it is ever missing, and the release checks that go.sum is in the tagged commit.

- Updated to Go 1.26 and terraform-plugin-framework 1.19.0 (with terraform-plugin-go 0.31.0). Building from source now needs Go 1.26 or newer.
- Releases are now built from exactly the tagged commit. The release process no longer changes files or moves the tag, and its GitHub Actions are pinned to fixed versions. Release checksums remain GPG-signed.
- Added continuous integration. Every pull request and every push to `main` runs `go mod verify`, `go vet`, `go build` and `go test`.
- Added unit tests for the Netra API client.
- Clearer error messages. Terraform errors now show the message returned by Netra, such as the message shown when a Windows DNS server rejects the stored password. Responses that are not in Netra's JSON format now include a short excerpt of the response body, and an apply response that reports a failure is no longer treated as success.
- No changes to the provider configuration. The only schema change is the optional `change_ticket` attribute above.

## 1.0.1

- Added registry documentation for the provider, resource and data source.

## 1.0.0

- Initial release.
