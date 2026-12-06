package app

import (
	"fmt"
	"math/rand"
)

const ProjectSlug = "k8s-cost-radar"
const ProjectName = "K8s Cost Radar"
const ProjectTagline = "Find the money hiding in over-provisioned workloads"
const ProjectDescription = "Track workload spend and utilisation, rank rightsizing opportunities, and apply a safe recommendation."
const ResourceName = "Workload"

var Actions = []Action{
	{Key: "rightsize", Label: "Rightsize"},
	{Key: "analyze", Label: "Analyze"},
}

func Seed() []Item {
	return []Item{
		{Name: "checkout-deployment", Owner: "payments", Fields: map[string]any{"workload": "checkout", "cpuReq": 4, "memReq": 8, "monthlyCost": 820, "utilization": 22}},
		{Name: "search-deployment", Owner: "discovery", Fields: map[string]any{"workload": "search", "cpuReq": 8, "memReq": 16, "monthlyCost": 1640, "utilization": 38}},
		{Name: "ledger-worker", Owner: "data", Fields: map[string]any{"workload": "ledger", "cpuReq": 2, "memReq": 4, "monthlyCost": 410, "utilization": 71}},
	}
}

func Defaults(it *Item) {
	if Str(it, "workload") == "" {
		SetStr(it, "workload", it.Name)
	}
	if Num(it, "monthlyCost") == 0 {
		SetNum(it, "monthlyCost", 100)
	}
	if Num(it, "utilization") == 0 {
		SetNum(it, "utilization", 50)
	}
}

func Evaluate(it *Item) error {
	cost := Num(it, "monthlyCost")
	util := Clamp(Num(it, "utilization"), 0, 100)
	waste := cost * (1 - util/100)
	SetNum(it, "wastePerMonth", Round(waste, 2))
	it.Score = Round(waste, 2)
	switch {
	case util < 30:
		it.Status = "OVERPROVISIONED"
	case util < 60:
		it.Status = "RIGHTSIZE"
	default:
		it.Status = "OPTIMAL"
	}
	SetNum(it, "utilization", util)
	return nil
}

func Act(it *Item, action string) (string, error) {
	switch action {
	case "rightsize":
		SetNum(it, "monthlyCost", Round(Num(it, "monthlyCost")*0.7, 2))
		SetNum(it, "utilization", Clamp(Num(it, "utilization")*1.3, 0, 100))
		return "workload rightsized", nil
	case "analyze":
		return "analysis refreshed", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	SetNum(it, "utilization", Clamp(Num(it, "utilization")+(rand.Float64()-0.5)*20, 0, 100))
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	waste := 0.0
	for _, it := range items {
		counts[it.Status]++
		waste += Num(&it, "wastePerMonth")
	}
	for k, v := range counts {
		out[k] = v
	}
	out["monthlyWaste"] = Round(waste, 2)
	return out
}
