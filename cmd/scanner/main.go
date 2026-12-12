package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/foxshack/goaxe/internal/scanner"
)

// main parses CLI options, scans the requested URLs, and writes the JSON report.
func main() {
	workers := flag.Int("workers", 6, "number of concurrent page scans")
	timeout := flag.Duration("timeout", 30*time.Second, "maximum duration for each page scan")
	output := flag.String("output", "", "aggregated JSON report file (default: stdout)")
	blockAssets := flag.Bool("block-assets", true, "block image, font, and media resources")
	input := flag.String("input", "", "newline-delimited file of URLs")
	flag.Parse()

	urls, err := readURLs(*input, flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "no URLs provided")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	scan, err := scanner.New(ctx, *timeout, *blockAssets)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start Chromium: %v\n", err)
		os.Exit(1)
	}
	defer scan.Close()

	reports := scanner.RunPool(ctx, scan, urls, *workers)
	if err := writeReports(*output, reports); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write report: %v\n", err)
		os.Exit(1)
	}
}

// readURLs collects URLs from the input file followed by the command-line
// arguments, trimming whitespace and removing duplicates. Values without a
// scheme separator are prefixed with https://; URLs are not otherwise validated.
func readURLs(inputPath string, args []string) ([]string, error) {
	seen := make(map[string]struct{})
	var urls []string

	add := func(raw string) {
		url := strings.TrimSpace(raw)
		if url == "" {
			return
		}
		if !strings.Contains(url, "://") {
			url = "https://" + url
		}
		if _, ok := seen[url]; !ok {
			seen[url] = struct{}{}
			urls = append(urls, url)
		}
	}

	if inputPath != "" {
		file, err := os.Open(inputPath)
		if err != nil {
			return nil, err
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 1024), 1024*1024)
		for scanner.Scan() {
			add(scanner.Text())
		}
		if err := scanner.Err(); err != nil {
			return nil, err
		}
	}
	for _, arg := range args {
		add(arg)
	}

	return urls, nil
}

// writeReports writes indented JSON to outputPath, or to stdout if it is empty.
func writeReports(outputPath string, reports []scanner.ScanReport) error {
	data, err := json.MarshalIndent(reports, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	if outputPath == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	if err := os.WriteFile(outputPath, data, 0o644); err != nil {
		return errors.Join(err)
	}
	return nil
}
