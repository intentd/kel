package kube

import (
	"text/template"
)

// pdbFuncs — PodDisruptionBudget
//
// Domain: pdb
//
// Read a PodDisruptionBudget the way a node drain meets it: how many pods may
// be evicted now, and whether the budget can never allow an eviction.
func pdbFuncs() template.FuncMap {
	return template.FuncMap{
		"pdbDisruptionsAllowed": PDBDisruptionsAllowed,
		"pdbBlocksDrain":        PDBBlocksDrain,
	}
}

// PDBDisruptionsAllowed returns how many of the budget's pods may be evicted
// now (status.disruptionsAllowed). 0 blocks every voluntary eviction, a node
// drain's included, until more pods are healthy.
//
// Keywords: pdb, poddisruptionbudget, disruptions, eviction, drain, availability
//
// Example:
//
//	{{ pdbDisruptionsAllowed .pdb }}  → 0
func PDBDisruptionsAllowed(pdb interface{}) int {
	return int(toInt64(nested(object(pdb), "status", "disruptionsAllowed")))
}

// PDBBlocksDrain reports whether the budget can never allow an eviction, so a
// node drain waits forever: maxUnavailable 0 or 0%, minAvailable 100%, or a
// minAvailable at or above the pods it covers (status.expectedPods; a
// percentage rounds up, so 60% of one pod is one). The usual upgrade-blocker:
// minAvailable equal to the replica count.
//
// Keywords: pdb, poddisruptionbudget, drain, eviction, upgrade, minAvailable, maxUnavailable
//
// Example:
//
//	{{ pdbBlocksDrain .pdb }}  → true
func PDBBlocksDrain(pdb interface{}) bool {
	o := object(pdb)
	if u := nested(o, "spec", "maxUnavailable"); u != nil {
		return scaledValue(u, 100, false) == 0
	}
	minAvailable := nested(o, "spec", "minAvailable")
	if minAvailable == nil {
		return false
	}
	if s, ok := minAvailable.(string); ok && s == "100%" {
		return true
	}
	expected := int(toInt64(nested(o, "status", "expectedPods")))
	return expected > 0 && scaledValue(minAvailable, expected, true) >= expected
}
