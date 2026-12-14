package kube

import (
	"fmt"
	"text/template"
)

// networkPolicyFuncs — NetworkPolicy
//
// Domain: networkpolicy
//
// Read a NetworkPolicy as the cluster applies it: the directions it covers
// when policyTypes is left out, and whether it denies all traffic in a
// direction to every pod in its namespace.
func networkPolicyFuncs() template.FuncMap {
	return template.FuncMap{
		"networkPolicyTypes": NetworkPolicyTypes,
		"isDefaultDeny":      IsDefaultDeny,
	}
}

// NetworkPolicyTypes returns the directions the policy covers. When
// policyTypes is unset, Kubernetes infers it: Ingress always, Egress only
// when the policy has egress rules. A policy written for egress alone without
// policyTypes also isolates ingress.
//
// Keywords: networkpolicy, policyTypes, ingress, egress, isolation, network
//
// Example:
//
//	{{ networkPolicyTypes .allowApi }}  → [Ingress Egress]
//	{{ networkPolicyTypes .ingressOnly }}  → [Ingress]
func NetworkPolicyTypes(np interface{}) []string {
	o := object(np)
	if list, _ := nested(o, "spec", "policyTypes").([]interface{}); len(list) > 0 {
		out := make([]string, 0, len(list))
		for _, v := range list {
			s, _ := v.(string)
			out = append(out, s)
		}
		return out
	}
	out := []string{"Ingress"}
	if egress, _ := nested(o, "spec", "egress").([]interface{}); len(egress) > 0 {
		out = append(out, "Egress")
	}
	return out
}

// IsDefaultDeny reports whether the policy denies all traffic to every pod
// in its namespace in a direction, "Ingress" or "Egress": its podSelector is
// empty, it covers the direction, and it has no rules for it. An empty rule
// list denies all; a list with one empty rule ([{}]) allows all. With no
// direction, every direction the policy covers must be denied.
//
// Keywords: networkpolicy, default deny, isolation, ingress, egress, zero trust
//
// Example:
//
//	{{ isDefaultDeny .denyAll }}  → true
//	{{ isDefaultDeny .allowApi "Ingress" }}  → false
func IsDefaultDeny(np interface{}, direction ...string) (bool, error) {
	o := object(np)
	sel, ok := nested(o, "spec", "podSelector").(map[string]interface{})
	if !ok || !emptySelector(sel) {
		return false, nil
	}
	types := NetworkPolicyTypes(np)
	dirs := direction
	if len(dirs) == 0 || dirs[0] == "" {
		dirs = types
	}
	for _, d := range dirs {
		field := ""
		switch d {
		case "Ingress":
			field = "ingress"
		case "Egress":
			field = "egress"
		default:
			return false, fmt.Errorf("direction %q: want Ingress or Egress", d)
		}
		if !contains(types, d) {
			return false, nil
		}
		if rules, _ := nested(o, "spec", field).([]interface{}); len(rules) > 0 {
			return false, nil
		}
	}
	return true, nil
}

// emptySelector reports whether a LabelSelector has no requirements.
func emptySelector(sel map[string]interface{}) bool {
	ml, _ := sel["matchLabels"].(map[string]interface{})
	me, _ := sel["matchExpressions"].([]interface{})
	return len(ml) == 0 && len(me) == 0
}
