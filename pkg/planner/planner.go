package planner

import (
	"fmt"
	"sort"

	v1 "github.com/roohitkathiresan/policy-constrained-edge-batch-admission-window-planner/api/v1alpha1"
	"github.com/roohitkathiresan/policy-constrained-edge-batch-admission-window-planner/pkg/model"
	"github.com/roohitkathiresan/policy-constrained-edge-batch-admission-window-planner/pkg/policy"
	"k8s.io/apimachinery/pkg/api/resource"
)

func Analyze(clusters []v1.ClusterForecast, w v1.BatchWorkload, p v1.AdmissionPolicy) model.Analysis {
	var out model.Analysis
	out.Workload = w.Name
	for _, c := range clusters {
		base := policy.Evaluate(c, w, p)
		slots := model.SlotMap(c)
		hours := sortedHours(slots)
		for i := 0; i+w.DurationHours <= len(hours); i++ {
			start := hours[i]
			end := start + w.DurationHours
			reasons := append([]model.Reason{}, base...)
			var ss []v1.TimeSlot
			complete := true
			for h := start; h < end; h++ {
				s, ok := slots[h]
				if !ok {
					reasons = append(reasons, model.Reason{model.MissingTimelineData, "timeline data is missing for a required hour"})
					complete = false
					break
				}
				ss = append(ss, s)
			}
			if complete {
				reasons = append(reasons, checkResources(ss, w)...)
				reasons = append(reasons, checkConnectivity(ss, w, p)...)
				for _, s := range ss {
					if s.WorkersAvailable < w.MinAvailable {
						reasons = append(reasons, model.Reason{model.MinAvailableNotSatisfied, fmt.Sprintf("only %d workers are available at %02d:00; %d required", s.WorkersAvailable, s.Hour, w.MinAvailable)})
					}
				}
			}

			r := model.WindowResult{Cluster: c.Name, Start: start, End: end, Feasible: len(reasons) == 0, Reasons: dedupe(reasons)}

			if r.Feasible {
				r.Components = score(ss, w, c)
				r.Score = .40*r.Components.ResourceHeadroom + .40*r.Components.Connectivity + .20*r.Components.PlacementPreference
			}

			out.Windows = append(out.Windows, r)
		}
	}

	sort.SliceStable(out.Windows, func(i, j int) bool {
		if out.Windows[i].Feasible != out.Windows[j].Feasible {
			return out.Windows[i].Feasible
		}
		return out.Windows[i].Score > out.Windows[j].Score
	})

	return out
}
func sortedHours(m map[int]v1.TimeSlot) []int {
	h := make([]int, 0, len(m))
	for x := range m {
		h = append(h, x)
	}
	sort.Ints(h)
	return h
}

func checkResources(ss []v1.TimeSlot, w v1.BatchWorkload) []model.Reason {
	var r []model.Reason
	for _, s := range ss {
		if s.CPUAvailable.Cmp(w.Resources.CPU) < 0 {
			r = append(r, model.Reason{model.ResourceCPUInsufficient, "CPU availability is below workload requirement"})
		}
		if s.MemoryAvail.Cmp(w.Resources.Memory) < 0 {
			r = append(r, model.Reason{model.ResourceMemoryInsufficient, "memory availability is below workload requirement"})
		}
		if s.GPUAvailable.Cmp(w.Resources.GPU) < 0 {
			r = append(r, model.Reason{model.GPUInsufficient, "GPU availability is below workload requirement"})
		}
	}
	return r
}

func checkConnectivity(ss []v1.TimeSlot, w v1.BatchWorkload, p v1.AdmissionPolicy) []model.Reason {
	min := w.Connectivity.Minimum
	if p.MinimumConnectivity > min {
		min = p.MinimumConnectivity
	}
	var r []model.Reason
	for _, s := range ss {
		if s.Connectivity < min {
			r = append(r, model.Reason{model.ConnectivityTooLow, formatConnectivity(s.Hour, s.Connectivity, min)})
		}
	}
	return r
}
func formatConnectivity(h, c, min int) string {
	return fmt.Sprintf("connectivity %d%% at %02d:00 is below required %d%%", c, h, min)
}

func score(ss []v1.TimeSlot, w v1.BatchWorkload, c v1.ClusterForecast) model.ScoreComponents {
	var head, conn float64
	for _, s := range ss {
		head += minRatio(s.CPUAvailable, w.Resources.CPU)
		head += minRatio(s.MemoryAvail, w.Resources.Memory)
		if !w.Resources.GPU.IsZero() {
			head += minRatio(s.GPUAvailable, w.Resources.GPU)
		} else {
			head += 1
		}
		conn += float64(s.Connectivity) / 100
	}
	n := float64(len(ss) * 3)
	if w.Resources.GPU.IsZero() {
		n = float64(len(ss) * 3)
	}
	pref := 0.5
	if c.Name == w.Placement.PreferredCluster && c.Name != "" {
		pref = 1
	}
	return model.ScoreComponents{ResourceHeadroom: clamp(head / n), Connectivity: clamp(conn / float64(len(ss))), PlacementPreference: pref}
}
func minRatio(a, b resource.Quantity) float64 {
	if b.IsZero() {
		return 1
	}
	x := a.AsApproximateFloat64() / b.AsApproximateFloat64()
	if x > 1 {
		x = 1
	}
	if x < 0 {
		x = 0
	}
	return x
}
func clamp(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func dedupe(rs []model.Reason) []model.Reason {
	seen := map[model.ReasonCode]bool{}
	out := rs[:0]
	for _, r := range rs {
		if !seen[r.Code] {
			seen[r.Code] = true
			out = append(out, r)
		}
	}
	return out
}
