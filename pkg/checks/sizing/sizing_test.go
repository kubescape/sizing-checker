package sizing

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/kubescape/sizing-checker/pkg/common"
)

// The limits are the defaults of the kubescape-operator chart (nodeAgent 1400Mi, kubevuln 5000Mi).
func TestRunSizingCheckerNeverLowersTheChartLimits(t *testing.T) {
	for _, tt := range []struct {
		name          string
		nodeMemory    string
		imageMB       int64
		wantNodeAgent string
		wantKubevuln  string
	}{
		{name: "recommendation below the chart default", nodeMemory: "8Gi", imageMB: 4000, wantNodeAgent: "1400Mi", wantKubevuln: "5000Mi"},
		{name: "kubevuln recommendation just above the chart default", nodeMemory: "8Gi", imageMB: 4650, wantNodeAgent: "1400Mi", wantKubevuln: "5050Mi"},
		{name: "recommendation above the chart default", nodeMemory: "32Gi", imageMB: 6000, wantNodeAgent: "3277Mi", wantKubevuln: "6400Mi"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			node := corev1.Node{Status: corev1.NodeStatus{
				Capacity: corev1.ResourceList{
					corev1.ResourceCPU:    resource.MustParse("2"),
					corev1.ResourceMemory: resource.MustParse(tt.nodeMemory),
				},
				Images: []corev1.ContainerImage{{SizeBytes: tt.imageMB * 1024 * 1024}},
			}}

			result := RunSizingChecker(&common.ClusterData{Nodes: []corev1.Node{node}})

			if got := result.FinalResourceAllocations["nodeAgent"]["memLim"]; got != tt.wantNodeAgent {
				t.Errorf("nodeAgent memory limit = %s, want %s", got, tt.wantNodeAgent)
			}
			if got := result.FinalResourceAllocations["kubevuln"]["memLim"]; got != tt.wantKubevuln {
				t.Errorf("kubevuln memory limit = %s, want %s", got, tt.wantKubevuln)
			}
		})
	}
}
