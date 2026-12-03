package policy

import (
	"fmt"

	v1 "github.com/roohitkathiresan/policy-constrained-edge-batch-admission-window-planner/api/v1alpha1"
	"github.com/roohitkathiresan/policy-constrained-edge-batch-admission-window-planner/pkg/model"
)

func Evaluate(c v1.ClusterForecast, w v1.BatchWorkload, p v1.AdmissionPolicy) []model.Reason {
	var r []model.Reason
	if !contains(w.Placement.AllowedRegions, c.Region) || !contains(p.AllowedRegions, c.Region) {
		r = append(r, model.Reason{model.RegionNotAllowed, fmt.Sprintf("region '%s' is not allowed", c.Region)})
	}
	if !contains(w.Placement.AllowedClusterTypes, c.Type) || !contains(p.AllowedClusterTypes, c.Type) {
		r = append(r, model.Reason{model.ClusterTypeNotAllowed, fmt.Sprintf("cluster type '%s' is not allowed", c.Type)})
	}
	// day 15 - policy: edge and GPU limit rules
	if c.Type == "edge" && !p.AllowEdge {
		r = append(r, model.Reason{model.EdgeNotAllowed, "edge workloads are not permitted"})
	}
	if w.Resources.GPU.Cmp(p.MaximumGPU) > 0 {
		r = append(r, model.Reason{model.PolicyGPULimit, "GPU requirement exceeds policy maximum"})
	}

	return r
}
func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
