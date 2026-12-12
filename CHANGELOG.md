# Changelog

## 1.1.1
(The v1.1.0 tag was never published: its release run had no go.sum. This release contains everything listed here.)
- CI generates and commits go.sum automatically if it is ever missing, and the release checks that go.sum is in the tagged commit.

- Updated to Go 1.26 and terraform-plugin-framework 1.19.0 (with terraform-plugin-go 0.31.0). Building from source now needs Go 1.26 or newer.
- Releases are now built from exactly the tagged commit. The release process no longer changes files or moves the tag, and its GitHub Actions are pinned to fixed versions. Release checksums remain GPG-signed.
- Added continuous integration. Every pull request and every push to `main` runs `go mod verify`, `go vet`, `go build` and `go test`.
- Added unit tests for the Netra API client.
- Clearer error messages. Terraform errors now show the message returned by Netra, such as the message shown when a Windows DNS server rejects the stored password. Responses that are not in Netra's JSON format now include a short excerpt of the response body, and an apply response that reports a failure is no longer treated as success.
- No changes to the provider configuration or resource schema.

## 1.0.1

- Added registry documentation for the provider, resource and data source.

## 1.0.0

- Initial release.
