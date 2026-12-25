package sizing

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/kubescape/sizing-checker/pkg/common"
)

// Every override now reaches Helm, so the file must not carry a limit below the chart default.
func TestRecommendedValuesDoNotLowerTheChartLimits(t *testing.T) {
	node := corev1.Node{Status: corev1.NodeStatus{
		Capacity: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse("8"),
			corev1.ResourceMemory: resource.MustParse("8Gi"),
		},
		Images: []corev1.ContainerImage{{SizeBytes: 4650 * 1024 * 1024}},
	}}
	result := RunSizingChecker(&common.ClusterData{Nodes: []corev1.Node{node}})

	got := common.BuildValuesYAML(&common.ReportData{
		DefaultResourceAllocations: result.DefaultResourceAllocations,
		FinalResourceAllocations:   result.FinalResourceAllocations,
	})
	want := `kubevuln:
  resources:
    limits:
      memory: 5050Mi
    requests:
      memory: 1262Mi
nodeAgent:
  resources:
    limits:
      cpu: 800m
    requests:
      cpu: 200m
      memory: 205Mi
`
	if got != want {
		t.Errorf("unexpected values:\n%s\nwant:\n%s", got, want)
	}
}
