package kube

import (
	"math"
	"strconv"
	"strings"
	"text/template"
)

// rolloutFuncs — Replica
//
// Domain: replica
//
// How a workload's update strategy plays out: how many replicas a rollout
// may take down and add at once, with percentages resolved the way the
// controllers do, and whether a rollout takes the workload down.
func rolloutFuncs() template.FuncMap {
	return template.FuncMap{
		"rolloutMaxUnavailable": RolloutMaxUnavailable,
		"rolloutMaxSurge":       RolloutMaxSurge,
		"rolloutCausesDowntime": RolloutCausesDowntime,
	}
}

// rolloutBudget returns how many replicas a rollout may take down and add at
// once, and the replica count they are taken from.
func rolloutBudget(obj interface{}) (unavailable, surge, total int) {
	o := object(obj)
	if o == nil {
		return 0, 0, 0
	}
	kind := workloadKind(o)
	total = DesiredReplicas(o)
	if kind == "DaemonSet" {
		total = int(toInt64(nested(o, "status", "desiredNumberScheduled")))
	}
	strategy, _ := nested(o, "spec", "strategy").(map[string]interface{})
	if kind == "StatefulSet" || kind == "DaemonSet" {
		strategy, _ = nested(o, "spec", "updateStrategy").(map[string]interface{})
	}
	switch nestedString(strategy, "type") {
	case "Recreate":
		return total, 0, total
	case "OnDelete":
		return 0, 0, total
	}
	ru, _ := strategy["rollingUpdate"].(map[string]interface{})
	defUnavailable, defSurge := interface{}("25%"), interface{}("25%")
	if kind == "StatefulSet" || kind == "DaemonSet" {
		defUnavailable, defSurge = 1, 0
	}
	u, ok := ru["maxUnavailable"]
	if !ok || u == nil {
		u = defUnavailable
	}
	s, ok := ru["maxSurge"]
	if !ok || s == nil || kind == "StatefulSet" {
		s = defSurge
	}
	unavailable = scaledValue(u, total, false)
	surge = scaledValue(s, total, true)
	if kind != "StatefulSet" && unavailable == 0 && surge == 0 {
		unavailable = 1
	}
	return unavailable, surge, total
}

// scaledValue resolves an int-or-percent against total: a percentage rounds
// up for surge and down for unavailable, as the controllers do.
func scaledValue(v interface{}, total int, roundUp bool) int {
	s, isString := v.(string)
	if !isString {
		return int(toInt64(v))
	}
	if !strings.HasSuffix(s, "%") {
		n, _ := strconv.Atoi(s)
		return n
	}
	pct, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
	if err != nil {
		return 0
	}
	f := pct * float64(total) / 100
	if roundUp {
		return int(math.Ceil(f))
	}
	return int(math.Floor(f))
}

// RolloutMaxUnavailable returns how many replicas a rollout may take down at
// once. Percentages round down. A Deployment defaults to 25%; a StatefulSet
// and a DaemonSet to 1. When a Deployment's or DaemonSet's maxUnavailable and
// maxSurge both resolve to 0, the controller uses 1. Recreate takes them all
// down; OnDelete takes none down by itself.
//
// Keywords: rollout, maxUnavailable, strategy, rollingUpdate, deployment, availability
//
// Example:
//
//	{{ rolloutMaxUnavailable .api }}  → 0
//	{{ rolloutMaxUnavailable .statefulset }}  → 1
func RolloutMaxUnavailable(obj interface{}) int {
	u, _, _ := rolloutBudget(obj)
	return u
}

// RolloutMaxSurge returns how many replicas above the desired count a
// rollout may add at once. Percentages round up. A Deployment defaults to
// 25%; a DaemonSet to 0; a StatefulSet never surges.
//
// Keywords: rollout, maxSurge, strategy, rollingUpdate, deployment, capacity
//
// Example:
//
//	{{ rolloutMaxSurge .api }}  → 1
func RolloutMaxSurge(obj interface{}) int {
	_, s, _ := rolloutBudget(obj)
	return s
}

// RolloutCausesDowntime reports whether a rollout may take every replica down
// at once: a Recreate strategy, or a maxUnavailable that resolves to all of
// them (a single replica with maxSurge 0, for one).
//
// Keywords: rollout, downtime, availability, Recreate, maxUnavailable, strategy
//
// Example:
//
//	{{ rolloutCausesDowntime .api }}  → false
func RolloutCausesDowntime(obj interface{}) bool {
	u, _, total := rolloutBudget(obj)
	return total > 0 && u >= total
}
