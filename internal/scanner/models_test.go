package scanner

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestRuleTagsPreservedInReport checks that violation and incomplete rule tags
// survive decoding axe-core results and encoding the scan report.
func TestRuleTagsPreservedInReport(t *testing.T) {
	input := `{"violations":[{"id":"image-alt","tags":["cat.text-alternatives","wcag2a","wcag111"]}],"incomplete":[{"id":"region","tags":["cat.semantics","best-practice"]}]}`
	var result AxeResult
	if err := json.Unmarshal([]byte(input), &result); err != nil {
		t.Fatal(err)
	}

	report := ScanReport{Violations: result.Violations, Incomplete: result.Incomplete}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var output struct {
		Violations []struct {
			Tags []string `json:"tags"`
		} `json:"violations"`
		Incomplete []struct {
			Tags []string `json:"tags"`
		} `json:"incomplete"`
	}
	if err := json.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}
	if len(output.Violations) != 1 || !reflect.DeepEqual(output.Violations[0].Tags, []string{"cat.text-alternatives", "wcag2a", "wcag111"}) {
		t.Errorf("violation tags not preserved: %s", data)
	}
	if len(output.Incomplete) != 1 || !reflect.DeepEqual(output.Incomplete[0].Tags, []string{"cat.semantics", "best-practice"}) {
		t.Errorf("incomplete tags not preserved: %s", data)
	}
}
