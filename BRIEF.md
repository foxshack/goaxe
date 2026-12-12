# Project Brief: High-Throughput Go Accessibility Scanner (Rod + axe-core)

## 1. Objective
Build a standalone, single-binary CLI application in **Go** that accepts a batch of URLs (typically ~100 pages per run), renders each page in headless Chromium, injects `axe-core`, executes accessibility audits, and outputs structured JSON results.

## 2. Architecture & Technology Stack
* **Language:** Go (1.21+)
* **Browser Automation:** [`https://github.com`](https://github.com) (Direct Chrome DevTools Protocol driver; chosen over `playwright-go` to avoid shipping/managing a Node.js driver layer).
* **Accessibility Engine:** `axe-core` (`axe.min.js`), bundled directly inside the compiled binary using Go's native `//go:embed` directive.
* **Browser Distribution Strategy:** Use `rod/lib/launcher` to automatically locate an existing local Chrome/Chromium installation on the host machine, falling back to Rod's automatic Chromium download to the local user cache on first run.

## 3. Core Functional Requirements

### A. Asset Embedding
* Download the latest minified `axe.min.js` into the repository (e.g., `assets/axe.min.js`).
* Embed the script as a string using `//go:embed assets/axe.min.js` so no external network requests or local file paths are needed at runtime.

### B. Browser Lifecycle & Concurrency (Worker Pool)
* **Single Browser Instance:** Launch **one** headless Chromium process at startup rather than spawning a new browser per URL.
* **Worker Pool:** Implement a bounded worker pool (using a buffered channel / `sync.WaitGroup` or `errgroup`) to process URLs concurrently.
  * Default concurrency should be configurable via a CLI flag (e.g., `--workers`), defaulting to `runtime.NumCPU()` or a safe cap like `6–8` workers to avoid CPU/RAM starvation.
* **Page Isolation:** Each worker must create a fresh **Incognito BrowserContext** (`browser.MustIncognito()`) per URL and `defer` closing that context immediately after scanning. This prevents cookie/storage leakage and frees renderer memory aggressively.

### C. Performance & Network Optimization
* **Asset Blocking (Request Hijacking):** Use Rod's `HijackRequests` to intercept and abort non-essential heavy resources (`NetworkResourceTypeImage`, `NetworkResourceTypeFont`, `NetworkResourceTypeMedia`).
  * **CRITICAL:** Do **not** block `Stylesheet` or `Script` requests, as `axe-core` requires computed CSS styles to evaluate color-contrast and visibility rules accurately.
* **Timeouts:** Enforce strict per-page context timeouts (e.g., 30 seconds default, configurable via `--timeout`) so a single hanging page cannot stall the entire 100-page batch.

### D. Page Rendering & `axe-core` Execution Flow
For each URL in the queue:
1. Open a new page inside the worker's incognito context.
2. Navigate to the target URL and wait for DOM/network stability (`page.WaitLoad()` followed by `page.WaitStable()`).
3. Inject the embedded `axe.min.js` string into the page context via `page.Eval()`.
4. Execute `axe.run()` asynchronously inside `page.Eval()`:
   ```javascript
   async () => {
     return await axe.run(document, {
       resultTypes: ['violations', 'incomplete'] // Optional optimization to reduce payload size
     });
   }
   ```
5. Unmarshal the returned JSON payload into strongly typed Go structs.
6. Close the page and incognito context.

## 4. CLI Interface & Output
* **Input:** Accept URLs via a newline-delimited file flag (`--input urls.txt`) or positional arguments.
* **Configuration Flags:**
  * `--workers` (int): Number of concurrent browser contexts (default: `6`).
  * `--timeout` (duration): Max time per page scan (default: `30s`).
  * `--output` (string): File path for the aggregated JSON report (default: `stdout`).
  * `--block-assets` (bool): Toggle image/font/media blocking (default: `true`).
* **Output Format:** Write a clean JSON array containing per-URL metadata (URL, scan duration, HTTP status/error if failed) alongside the `axe-core` violations array.

## 5. Recommended Project Structure
```text
├── cmd/
│   └── scanner/
│       └── main.go          # CLI flag parsing & entrypoint
├── internal/
│   ├── assets/
│   │   ├── embed.go         # //go:embed axe.min.js
│   │   └── axe.min.js       # Vendored axe-core library
│   ├── scanner/
│   │   ├── browser.go       # Rod launcher, incognito context, & request hijacking
│   │   ├── pool.go          # Worker pool & concurrency management
│   │   └── models.go        # Go structs for axe-core results & scan reports
├── go.mod
└── README.md
```

## 6. Acceptance Criteria
1. `go build -o axe-scanner ./cmd/scanner` produces a standalone binary with zero external file dependencies (other than Chromium).
2. Scanning a batch of 100 URLs completes reliably without memory leaks or zombie Chromium processes upon completion or `SIGINT`/`SIGTERM` interruption.
3. Failed URLs (timeouts, DNS errors, non-200 responses) are gracefully captured in the output report without crashing the worker pool.
