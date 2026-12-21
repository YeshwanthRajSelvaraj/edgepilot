// Package planner evaluates jobs against a static capacity snapshot.
package planner

import (
	"errors"
	"sort"
)

// CPU uses millicores, Memory uses MiB, RTT uses milliseconds.
// Rate is illustrative milli-dollars per core-hour.
type Node struct {
	Name                   string
	CPU, Memory, RTT, Rate int
	Labels                 map[string]string
}
type Job struct {
	Name                          string
	CPU, Memory, MaxRTT, Priority int
	Selector                      map[string]string
}
type Input struct {
	Nodes      []Node
	Jobs       []Job
	CostWeight int
}
type Assignment struct {
	Job, Node    string
	RTT          int
	MicroDollars int64
	Rejected     map[string]int
}
type Plan struct {
	Assignments  []Assignment
	Remaining    []Node
	Placed       int
	MicroDollars int64
}

func reject(n Node, j Job) string {
	for k, v := range j.Selector {
		if label, ok := n.Labels[k]; !ok || label != v {
			return "labels"
		}
	}
	if n.RTT > j.MaxRTT {
		return "latency"
	}
	if n.CPU < j.CPU {
		return "cpu"
	}
	if n.Memory < j.Memory {
		return "memory"
	}
	return ""
}
func valid(x int) bool { return x >= 0 && x <= 100000000 }
func Solve(in Input) (Plan, error) {
	if in.CostWeight < 0 || in.CostWeight > 100 {
		return Plan{}, errors.New("cost weight must be in [0,100]")
	}
	out := Plan{Remaining: append([]Node{}, in.Nodes...), Assignments: []Assignment{}}
	seen := map[string]bool{}
	for _, n := range in.Nodes {
		if n.Name == "" || seen[n.Name] || !valid(n.CPU) || !valid(n.Memory) || !valid(n.RTT) || !valid(n.Rate) || n.Rate > 100000 {
			return Plan{}, errors.New("invalid or duplicate node")
		}
		seen[n.Name] = true
	}
	jobs := append([]Job{}, in.Jobs...)
	seen = map[string]bool{}
	for _, j := range jobs {
		if j.Name == "" || seen[j.Name] || j.CPU < 1 || j.Memory < 1 || !valid(j.CPU) || !valid(j.Memory) || !valid(j.MaxRTT) {
			return Plan{}, errors.New("invalid or duplicate job")
		}
		seen[j.Name] = true
	}
	sort.Slice(jobs, func(i, j int) bool {
		a, b := jobs[i], jobs[j]
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		if a.MaxRTT != b.MaxRTT {
			return a.MaxRTT < b.MaxRTT
		}
		return a.Name < b.Name
	})
	for _, j := range jobs {
		a := Assignment{Job: j.Name, Rejected: map[string]int{}}
		best := -1
		var score int64
		for i, n := range out.Remaining {
			if why := reject(n, j); why != "" {
				a.Rejected[why]++
				continue
			}
			s := int64(in.CostWeight)*int64(n.Rate) + int64(100-in.CostWeight)*int64(n.RTT)
			if best < 0 || s < score || (s == score && n.Name < out.Remaining[best].Name) {
				best = i
				score = s
			}
		}
		if best >= 0 {
			n := &out.Remaining[best]
			n.CPU -= j.CPU
			n.Memory -= j.Memory
			a.Node = n.Name
			a.RTT = n.RTT
			a.MicroDollars = int64(j.CPU) * int64(n.Rate)
			out.Placed++
			out.MicroDollars += a.MicroDollars
		}
		out.Assignments = append(out.Assignments, a)
	}
	return out, nil
}
