package statistic

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestTrackerInfo_PushToManagerSerialization verifies that the PushToManager
// field is correctly serialized in TrackerInfo JSON output. This is the
// authoritative metadata that allows Flutter consumers to distinguish
// trackers that contribute to Manager totals from internal sub-trackers
// (DNS, dialer-proxy nested trackers) whose TrackerInfo accumulates locally
// but never enters global totals.
func TestTrackerInfo_PushToManagerSerialization(t *testing.T) {
	cases := []struct {
		name           string
		pushToManager  bool
		expectInJSON   bool
		expectValue    bool
	}{
		{
			name:          "top-level tracker pushToManager=true",
			pushToManager: true,
			expectInJSON:  true,
			expectValue:   true,
		},
		{
			name:          "internal sub-tracker pushToManager=false",
			pushToManager: false,
			expectInJSON:  true,
			expectValue:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ti := &TrackerInfo{
				PushToManager: tc.pushToManager,
			}
			data, err := json.Marshal(ti)
			if err != nil {
				t.Fatalf("json.Marshal failed: %v", err)
			}
			s := string(data)
			if !tc.expectInJSON {
				// Field should still be present (zero value false), but verify
				// it is not omitted when false (no omitempty tag).
				if !strings.Contains(s, "pushToManager") {
					t.Fatalf("expected pushToManager in JSON, got: %s", s)
				}
				return
			}
			if !strings.Contains(s, "pushToManager") {
				t.Fatalf("expected pushToManager in JSON, got: %s", s)
			}
			// Parse back and verify value
			var parsed map[string]any
			if err := json.Unmarshal(data, &parsed); err != nil {
				t.Fatalf("json.Unmarshal failed: %v", err)
			}
			v, ok := parsed["pushToManager"]
			if !ok {
				t.Fatalf("pushToManager missing in parsed JSON: %s", s)
			}
			b, ok := v.(bool)
			if !ok {
				t.Fatalf("pushToManager not bool: %v (%T)", v, v)
			}
			if b != tc.expectValue {
				t.Fatalf("pushToManager = %v, want %v", b, tc.expectValue)
			}
		})
	}
}

// TestTrackerInfo_ExistingFieldsPreserved verifies that adding the
// PushToManager field does not break existing JSON field names.
func TestTrackerInfo_ExistingFieldsPreserved(t *testing.T) {
	ti := &TrackerInfo{
		PushToManager: true,
	}
	data, err := json.Marshal(ti)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	s := string(data)
	// Existing fields that must remain present (even with zero values).
	requiredFields := []string{
		`"id"`,
		`"metadata"`,
		`"upload"`,
		`"download"`,
		`"start"`,
		`"chains"`,
		`"providerChains"`,
		`"rule"`,
		`"rulePayload"`,
		`"pushToManager"`,
	}
	for _, f := range requiredFields {
		if !strings.Contains(s, f) {
			t.Errorf("missing required field %s in JSON: %s", f, s)
		}
	}
}
