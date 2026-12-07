
package main

import (
	"fmt"
	"github.com/roohitkathiresan/policy-constrained-edge-batch-admission-window-planner/pkg/config"
	"github.com/roohitkathiresan/policy-constrained-edge-batch-admission-window-planner/pkg/model" // day 25
	"github.com/roohitkathiresan/policy-constrained-edge-batch-admission-window-planner/pkg/planner" // day 24
	"github.com/spf13/cobra"
	"os"
)

var version = "0.1.0"

func main() {
	root := &cobra.Command{Use: "planner"}
	root.AddCommand(analyze(), validate(), &cobra.Command{Use: "version", Run: func(*cobra.Command, []string) { fmt.Println(version) }})
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func analyze() *cobra.Command {
	var c, w, p string
	cmd := &cobra.Command{Use: "analyze", Short: "Analyze future batch admission windows", RunE: func(*cobra.Command, []string) error {
		var cf config.ClusterFile
		var wf config.WorkloadFile
		var pf config.PolicyFile
		if e := config.Load(c, &cf); e != nil {
			return e
		}
		if e := config.Load(w, &wf); e != nil {
			return e
		}
		if e := config.Load(p, &pf); e != nil {
			return e
		}
		if e := config.Validate(cf, wf, pf); e != nil {
			return e
		}
		a := planner.Analyze(cf.Clusters, wf.Workload, pf.Policy)
		printAnalysis(a, wf.Workload.DurationHours)
		return nil
	}}
	cmd.Flags().StringVar(&c, "clusters", "", "clusters YAML")
	cmd.Flags().StringVar(&w, "workload", "", "workload YAML")
	cmd.Flags().StringVar(&p, "policy", "", "policy YAML")
	_ = cmd.MarkFlagRequired("clusters")
	_ = cmd.MarkFlagRequired("workload")
	_ = cmd.MarkFlagRequired("policy")
	return cmd
}

func validate() *cobra.Command {
	var c, w, p string
	cmd := &cobra.Command{Use: "validate", Short: "Validate YAML inputs", RunE: func(*cobra.Command, []string) error {
		var cf config.ClusterFile
		var wf config.WorkloadFile
		var pf config.PolicyFile
		if err := config.Load(c, &cf); err != nil {
			return err
		}
		if err := config.Load(w, &wf); err != nil {
			return err
		}
		if err := config.Load(p, &pf); err != nil {
			return err
		}
		if err := config.Validate(cf, wf, pf); err != nil {
			return err
		}
		fmt.Println("configuration is valid")
		return nil
	}}
	cmd.Flags().StringVar(&c, "clusters", "", "clusters YAML")
	cmd.Flags().StringVar(&w, "workload", "", "workload YAML")
	cmd.Flags().StringVar(&p, "policy", "", "policy YAML")
	_ = cmd.MarkFlagRequired("clusters")
	_ = cmd.MarkFlagRequired("workload")
	_ = cmd.MarkFlagRequired("policy")
	return cmd
}

func printAnalysis(a model.Analysis, d int) {
	fmt.Println("========================================")
	fmt.Println("BATCH ADMISSION WINDOW ANALYSIS")
	fmt.Println("========================================")
	fmt.Println("Workload:", a.Workload)
	fmt.Println("Duration:", d, "hours")
	fmt.Println("\n----------------------------------------")
	for _, r := range a.Windows {
		fmt.Printf("%s %02d:00 - %02d:00\n", r.Cluster, r.Start, r.End)
		if r.Feasible {
			fmt.Printf("  Status: FEASIBLE\n  Score: %.2f\n", r.Score)
			fmt.Printf("  Resources: PASS\n  Connectivity: PASS\n  Policy: PASS\n  Gang requirement: PASS\n")
		} else {
			fmt.Println("  Status: REJECTED")
			for _, x := range r.Reasons {
				fmt.Println("  Reason:", x.Message)
			}
		}
	}
	fmt.Println("\n----------------------------------------")
	fmt.Println("RECOMMENDED WINDOWS")
	n := 0
	for _, r := range a.Windows {
		if r.Feasible {
			n++
			fmt.Printf("%d. %s: %02d:00 - %02d:00  Score: %.2f\n", n, r.Cluster, r.Start, r.End, r.Score)
		}
	}
}