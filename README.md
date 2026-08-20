# go-template

[![CI](https://github.com/mikejoh/go-template/actions/workflows/go.yml/badge.svg)](https://github.com/mikejoh/go-template/actions/workflows/go.yml)
[![Release](https://img.shields.io/github/v/release/mikejoh/go-template)](https://github.com/mikejoh/go-template/releases/latest)
[![Go Report Card](https://goreportcard.com/badge/github.com/mikejoh/go-template)](https://goreportcard.com/report/github.com/mikejoh/go-template)
[![License](https://img.shields.io/github/license/mikejoh/go-template)](https://github.com/mikejoh/go-template/blob/main/LICENSE)

Template for new Go projects. CI, linting, releases, dependency updates,
and branch protection wired up from day one so new repos start at the
same baseline instead of drifting for years before anyone notices.

## Install

```
go install github.com/mikejoh/go-template/cmd/go-template@latest
```

Or download a prebuilt binary from [Releases](https://github.com/mikejoh/go-template/releases/latest)
once you've tagged one.

## Usage

```
go-template --version
```

## Using this template

1. `gh repo create mikejoh/<new-repo> --public --template mikejoh/go-template --clone`
2. Rename the module and binary:
   - `go.mod`'s module path
   - `cmd/go-template/` → `cmd/<new-repo>/`
   - every `github.com/mikejoh/go-template` string in `Makefile`, `.goreleaser.yaml`, `internal/buildinfo`
   - `.goreleaser.yaml`'s `project_name`/`release.github.name`
   - README badges/title (owner/repo in every badge URL)
3. Decide what this project actually is, then trim accordingly:
   - **Library, no binary** — delete `cmd/`, drop `build`/`run`/`install`/`docker-*` Makefile targets and the whole `.goreleaser.yaml` + `goreleaser.yml` workflow, keep `go.yml` but change its `Build`/`Test` steps to plain `go build ./...`/`go test ./...` instead of `make`.
   - **Ships a container image** — add a `Dockerfile`, uncomment the `dockers:` block in `.goreleaser.yaml`, add `DOCKERHUB_USERNAME`/`DOCKERHUB_TOKEN` secrets to the new repo.
   - **Multiple Go modules in one repo** — see `mikejoh/exporter-example`'s `go.yml` for the matrix-job pattern and `dependabot.yml` for the multi-directory pattern.
4. GitHub template repos copy files, not settings — branch protection has to be (re-)applied on the new repo:
   ```
   gh api --method PUT -H "Accept: application/vnd.github+json" \
     repos/mikejoh/<new-repo>/branches/main/protection --input - <<'EOF'
   {
     "required_status_checks": {"strict": true, "checks": [{"context": "build"}]},
     "enforce_admins": false,
     "required_pull_request_reviews": null,
     "restrictions": null,
     "allow_force_pushes": false,
     "allow_deletions": false
   }
   EOF
   ```
5. Pick a license (this template ships Apache-2.0 — swap `LICENSE` if you want something else) and delete this section.

## License

Apache-2.0 — see [LICENSE](LICENSE).

