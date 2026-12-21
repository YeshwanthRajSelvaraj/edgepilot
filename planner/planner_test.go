package planner

import (
	"fmt"
	"reflect"
	"testing"
)

func fixture() Input {
	return Input{Nodes: []Node{{"edge", 1000, 512, 8, 60, map[string]string{"gpu": "yes"}}, {"cloud", 4000, 4096, 48, 12, nil}},
		Jobs: []Job{{"a", 1000, 512, 60, 0, nil}, {"b", 1000, 512, 10, 1, nil}}}
}
func TestPriorityAndCapacity(t *testing.T) {
	in := fixture()
	p, e := Solve(in)
	if e != nil || p.Placed != 2 || p.Assignments[0].Job != "b" || p.Assignments[1].Node != "cloud" || p.MicroDollars != 72000 || in.Nodes[0].CPU != 1000 {
		t.Fatal(p, e)
	}
}
func TestTradeoff(t *testing.T) {
	in := fixture()
	in.Jobs = in.Jobs[:1]
	a, _ := Solve(in)
	in.CostWeight = 100
	b, _ := Solve(in)
	if a.Assignments[0].Node != "edge" || b.Assignments[0].Node != "cloud" {
		t.Fatal(a, b)
	}
}
func TestConstraints(t *testing.T) {
	for reason, j := range map[string]Job{
		"cpu": {"x", 5000, 1, 90, 0, nil}, "memory": {"x", 1, 9000, 90, 0, nil}, "latency": {"x", 1, 1, 2, 0, nil}, "labels": {"x", 1, 1, 90, 0, map[string]string{"missing": ""}}} {
		in := fixture()
		in.Jobs = []Job{j}
		p, e := Solve(in)
		if e != nil || p.Placed != 0 || p.Assignments[0].Rejected[reason] != 2 {
			t.Fatal(reason, p, e)
		}
	}
}
func TestTieBreak(t *testing.T) {
	in := fixture()
	in.Jobs = in.Jobs[:1]
	in.Nodes[0].RTT = 48
	p, _ := Solve(in)
	in.Nodes[0], in.Nodes[1] = in.Nodes[1], in.Nodes[0]
	q, _ := Solve(in)
	if !reflect.DeepEqual(p.Assignments, q.Assignments) || p.Assignments[0].Node != "cloud" {
		t.Fatal(p, q)
	}
}
func TestValidation(t *testing.T) {
	i := fixture()
	i.Nodes[1].Name = "edge"
	if _, e := Solve(i); e == nil {
		t.Fatal("accepted duplicate")
	}
	i = fixture()
	i.Jobs[0].CPU = -1
	if _, e := Solve(i); e == nil {
		t.Fatal("negative CPU")
	}
}
func BenchmarkBatch(b *testing.B) {
	for _, size := range []int{10, 100, 500} {
		b.Run(fmt.Sprintf("%dnodes", size), func(b *testing.B) {
			in := Input{CostWeight: 50}
			for i := range size {
				in.Nodes = append(in.Nodes, Node{fmt.Sprint(i), 32000, 65536, i % 70, 70 - i%60, nil})
			}
			for i := range 1000 {
				in.Jobs = append(in.Jobs, Job{fmt.Sprint(i), 250, 512, 15 + i%60, i % 4, nil})
			}
			for b.Loop() {
				if _, e := Solve(in); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
