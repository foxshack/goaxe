package scanner

import "time"

type AxeNode struct {
	HTML           string   `json:"html"`
	Target         []string `json:"target"`
	FailureSummary string   `json:"failureSummary"`
}

type AxeViolation struct {
	ID          string    `json:"id"`
	Impact      string    `json:"impact"`
	Help        string    `json:"help"`
	Description string    `json:"description"`
	HelpURL     string    `json:"helpUrl"`
	Tags        []string  `json:"tags"`
	Nodes       []AxeNode `json:"nodes"`
}

type AxeResult struct {
	URL        string         `json:"url"`
	Violations []AxeViolation `json:"violations"`
	Incomplete []AxeViolation `json:"incomplete"`
}

type ScanReport struct {
	URL        string         `json:"url"`
	StatusCode int            `json:"statusCode,omitempty"`
	DurationMS int64          `json:"durationMs"`
	Error      string         `json:"error,omitempty"`
	Violations []AxeViolation `json:"violations,omitempty"`
	Incomplete []AxeViolation `json:"incomplete,omitempty"`
	Success    bool           `json:"success"`
	Title      string         `json:"title,omitempty"`
}

// SetDuration records the elapsed time since start in milliseconds.
func (r *ScanReport) SetDuration(start time.Time) {
	r.DurationMS = time.Since(start).Milliseconds()
}
