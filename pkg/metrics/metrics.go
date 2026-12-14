package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/roohitkathiresan/policy-constrained-edge-batch-admission-window-planner/pkg/model" // day 27
)

type Metrics struct {
	Evaluated, Feasible, Rejected, PolicyFailures, ConnectivityFailures, ResourceFailures prometheus.Counter
}

func New() *Metrics {
	counter := func(name, help string) prometheus.Counter {
		return prometheus.NewCounter(prometheus.CounterOpts{Name: name, Help: help})
	}
	return &Metrics{
		Evaluated:            counter("planner_windows_evaluated_total", "Windows evaluated."),
		Feasible:             counter("planner_windows_feasible_total", "Feasible windows."),
		Rejected:             counter("planner_windows_rejected_total", "Rejected windows."),
		PolicyFailures:       counter("planner_policy_failures_total", "Windows rejected by policy."),
		ConnectivityFailures: counter("planner_connectivity_failures_total", "Windows rejected by connectivity."),
		ResourceFailures:     counter("planner_resource_failures_total", "Windows rejected by resources."),
	}
}

func (m *Metrics) Register(reg *prometheus.Registry) error {
	for _, c := range []prometheus.Collector{m.Evaluated, m.Feasible, m.Rejected, m.PolicyFailures, m.ConnectivityFailures, m.ResourceFailures} {
		if err := reg.Register(c); err != nil {
			return err
		}
	}
	return nil
}

func (m *Metrics) Observe(r model.WindowResult) {
	m.Evaluated.Inc()
	if r.Feasible {
		m.Feasible.Inc()
		return
	}
	m.Rejected.Inc()
	for _, reason := range r.Reasons {
		switch reason.Code {
		case model.RegionNotAllowed, model.ClusterTypeNotAllowed, model.EdgeNotAllowed, model.PolicyGPULimit:
			m.PolicyFailures.Inc()
		case model.ConnectivityTooLow:
			m.ConnectivityFailures.Inc()
		case model.ResourceCPUInsufficient, model.ResourceMemoryInsufficient, model.GPUInsufficient:
			m.ResourceFailures.Inc()
		}
	}
}
