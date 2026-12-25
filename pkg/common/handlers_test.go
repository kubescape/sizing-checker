package common

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestBuildValuesYAMLKeepsEveryOverride(t *testing.T) {
	report := &ReportData{
		DefaultResourceAllocations: map[string]map[string]string{
			"nodeAgent": {"cpuReq": "100m", "cpuLim": "500m", "memReq": "180Mi", "memLim": "1400Mi"},
			"storage":   {"memReq": "400Mi", "memLim": "1500Mi"},
			"kubevuln":  {"memReq": "1000Mi", "memLim": "5000Mi"},
		},
		FinalResourceAllocations: map[string]map[string]string{
			"nodeAgent": {"cpuReq": "400m", "cpuLim": "1600m", "memReq": "1638Mi", "memLim": "6554Mi"},
			"storage":   {"memReq": "2000Mi", "memLim": "8000Mi"},
			"kubevuln":  {"memReq": "1000Mi", "memLim": "5000Mi"},
		},
		PVProvisioningMessage: "Failed",
	}
	want := `configurations:
  persistence: disable
nodeAgent:
  resources:
    limits:
      cpu: 1600m
      memory: 6554Mi
    requests:
      cpu: 400m
      memory: 1638Mi
storage:
  resources:
    limits:
      memory: 8000Mi
    requests:
      memory: 2000Mi
`

	got := BuildValuesYAML(report)
	if got != want {
		t.Errorf("unexpected values:\n%s\nwant:\n%s", got, want)
	}
	// yaml.v3 refuses a mapping that has the same key twice.
	var values map[string]any
	if err := yaml.Unmarshal([]byte(got), &values); err != nil {
		t.Errorf("the recommended values are not valid YAML: %v", err)
	}
}
