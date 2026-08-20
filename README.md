# go-mod-auditor

`modaudit` scans Go module files for replace directives and require entries that have no version. It is built for periodic repository checks where modules move between build environments.

## Motivation

Replace directives can quietly redirect a build to a local path or a fork. A require entry without a version makes a module file invalid, yet it can survive until the next build. A small offline scanner keeps both conditions visible.

## What it reports

- `replace`: every replace directive, including block form.
- `missing-version`: a require entry with a module path but no version.
- The scanner does not resolve modules or contact a proxy.

## Usage

```sh
go run . . --strict
```

Sample output:

```text
service/go.mod:12: replace: example.test/legacy => ../legacy
service/go.mod:18: missing-version: module "example.test/helper" has no version
```

Exit codes:

- `0`: audit completed, no findings (or findings without `--strict`).
- `1`: findings with `--strict`.
- `2`: usage or I/O error.

## Edge cases

- `vendor/` and `.git/` directories are skipped.
- Both single-line and block `require` and `replace` directives are scanned.
- Comments after directives are ignored.
- The scanner has a 1 MiB line limit.

## Tests

```sh
go test ./...
```

The tests use temporary module files and require no network access.
