# GoAxe

GoAxe is a standalone Go CLI that scans batches of URLs with headless Chromium and axe-core.

## Build

```sh
go mod tidy
go build -o axe-scanner ./cmd/scanner
```

Chromium is required only at runtime. Rod locates an existing browser or downloads one to the local user cache on first run.

GitHub Actions also produces downloadable artifacts for Linux x64, macOS Apple
Silicon, and Windows x64. After extracting a Linux or macOS artifact, run
`chmod +x axe-scanner` to restore executable permissions.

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
