package engine

import (
	"encoding/json"
	"testing"
)

// TestResultJSONTags memastikan kontrak JSON snake_case dari design.md tidak
// berubah tanpa sengaja (server dan web bergantung pada nama field ini).
func TestResultJSONTags(t *testing.T) {
	t.Parallel()

	findingJSON, err := json.Marshal(Finding{
		ID: "F01", Name: "Host berupa IP address", Triggered: true, Weight: 25, Evidence: "x",
	})
	if err != nil {
		t.Fatalf("marshal Finding: %v", err)
	}
	var gotFinding map[string]any
	if err := json.Unmarshal(findingJSON, &gotFinding); err != nil {
		t.Fatalf("unmarshal Finding: %v", err)
	}
	for _, key := range []string{"id", "name", "triggered", "weight", "evidence"} {
		if _, ok := gotFinding[key]; !ok {
			t.Errorf("Finding JSON tidak punya key %q: %s", key, findingJSON)
		}
	}

	resultJSON, err := json.Marshal(Result{
		URL: "https://bca.co.id", Score: 0, Label: "safe", Findings: []Finding{}, ConfigVer: 1,
	})
	if err != nil {
		t.Fatalf("marshal Result: %v", err)
	}
	var gotResult map[string]any
	if err := json.Unmarshal(resultJSON, &gotResult); err != nil {
		t.Fatalf("unmarshal Result: %v", err)
	}
	for _, key := range []string{"url", "score", "label", "findings", "config_ver"} {
		if _, ok := gotResult[key]; !ok {
			t.Errorf("Result JSON tidak punya key %q: %s", key, resultJSON)
		}
	}
}
