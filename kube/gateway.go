package kube

import (
	"text/template"
)

// gatewayFuncs — Gateway API
//
// Domain: gateway
//
// Read Gateway API routes (HTTPRoute, GRPCRoute, TLSRoute, …). A route
// reports its conditions per parent Gateway in status.parents, not in
// status.conditions, so the standard condition functions don't see them.
func gatewayFuncs() template.FuncMap {
	return template.FuncMap{
		"routeAccepted":           RouteAccepted,
		"routeParentsNotAccepted": RouteParentsNotAccepted,
	}
}

// routeParentStatus returns status.parents.
func routeParentStatus(route interface{}) []map[string]interface{} {
	return objectList(nested(object(route), "status", "parents"))
}

// parentAccepted reports whether a parent's status has Accepted True and
// ResolvedRefs not False.
func parentAccepted(p map[string]interface{}) bool {
	accepted := false
	for _, c := range objectList(p["conditions"]) {
		t, s := nestedString(c, "type"), nestedString(c, "status")
		if t == "Accepted" && s == "True" {
			accepted = true
		}
		if t == "ResolvedRefs" && s == "False" {
			return false
		}
	}
	return accepted
}

// parentName writes a parentRef as [namespace/]name[/section].
func parentName(ref map[string]interface{}) string {
	name := nestedString(ref, "name")
	if ns := nestedString(ref, "namespace"); ns != "" {
		name = ns + "/" + name
	}
	if s := nestedString(ref, "sectionName"); s != "" {
		name += "/" + s
	}
	return name
}

// RouteAccepted reports whether every parent the route names has accepted it
// (Accepted True) and resolved its backends (ResolvedRefs not False). A parent
// that hasn't reported yet counts as not accepted.
//
// Keywords: gateway, httproute, route, accepted, resolvedRefs, parents, ingress
//
// Example:
//
//	{{ routeAccepted .route }}  → false
func RouteAccepted(route interface{}) bool {
	refs := objectList(nested(object(route), "spec", "parentRefs"))
	return len(refs) > 0 && len(RouteParentsNotAccepted(route)) == 0
}

// RouteParentsNotAccepted returns the parents, as [namespace/]name[/section],
// that haven't accepted the route or can't resolve its backends, including
// parents that haven't reported at all.
//
// Keywords: gateway, httproute, route, parents, rejected, accepted, debug
//
// Example:
//
//	{{ routeParentsNotAccepted .route }}  → [internal]
func RouteParentsNotAccepted(route interface{}) []string {
	statuses := routeParentStatus(route)
	out := []string{}
	for _, ref := range objectList(nested(object(route), "spec", "parentRefs")) {
		name := parentName(ref)
		ok := false
		for _, st := range statuses {
			pr, _ := st["parentRef"].(map[string]interface{})
			if parentName(pr) == name && parentAccepted(st) {
				ok = true
				break
			}
		}
		if !ok {
			out = append(out, name)
		}
	}
	return out
}
