# GoAxe

GoAxe is a standalone Go CLI that scans batches of URLs with headless Chromium and axe-core.

## Build

With Go and GNU Make installed:

```sh
make build  # Build axe-scanner (axe-scanner.exe on Windows)
make test   # Run all Go tests
make format # Format Go source files
make lint-actions  # Statically validate GitHub Actions workflows
make check  # Validate workflows, run tests, and build
```

`make lint-actions` and `make check` require
[actionlint](https://github.com/rhysd/actionlint) on your `PATH`. Install it
with `go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.7` and add
your Go bin directory to `PATH` if needed.

Set `BINARY` to change the build output path, for example
`make build BINARY=./scanner`. Without Make, use the same commands
as GitHub Actions:

```sh
go test ./...
go build -o axe-scanner ./cmd/scanner
```

On Windows, use `axe-scanner.exe` as the build output name.
Workflow validation is static; it does not execute release asset preparation
or publishing.

Chromium is required only at runtime. Rod locates an existing browser or downloads one to the local user cache on first run.

GitHub Actions also produces downloadable artifacts for Linux x64, macOS Apple
Silicon, and Windows x64. After extracting a Linux or macOS artifact, run
`chmod +x axe-scanner` to restore executable permissions.

## Releases

Pushing a tag beginning with `v` (for example, `v0.1.0`) runs the tests and
builds, then publishes a GitHub Release with binaries for all three platforms
and a `SHA256SUMS` file. Releases are published as full releases, including
tags with pre-release suffixes.

```sh
git tag v0.1.0
git push origin v0.1.0
```

After downloading a Linux or macOS release binary, make it executable with
`chmod +x` followed by its filename.

## Run

```sh
./axe-scanner --workers 6 --timeout 30s --input urls.txt --output report.json
./axe-scanner https://example.com https://example.org
```

The JSON report includes axe-core rule tags on violations and incomplete
results, including category, WCAG, and best-practice tags where applicable.
Incomplete results require manual review.

## Options

- `--input`: newline-delimited URL file
- `--workers`: concurrent scans (default `6`)
- `--timeout`: per-page timeout (default `30s`)
- `--output`: JSON output file (default `stdout`)
- `--block-assets`: block image, font, and media requests (default `true`)

## License

GoAxe is licensed under the [MIT License](LICENSE). The bundled
[axe-core](internal/assets/axe.min.js) is separately licensed under the
[Mozilla Public License 2.0](https://www.mozilla.org/MPL/2.0/).
