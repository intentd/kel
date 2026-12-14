package kube

import (
	"strings"
	"text/template"
)

// rbacFuncs — RBAC
//
// Domain: rbac
//
// Read Roles, ClusterRoles and their bindings for what they really grant:
// wildcards, the verbs and resources that lead to more access than they
// name (escalate, bind, impersonate, reading Secrets, exec into pods), and
// bindings to cluster-admin.
func rbacFuncs() template.FuncMap {
	return template.FuncMap{
		"rbacWildcards":      RBACWildcards,
		"rbacDangerousRules": RBACDangerousRules,
		"bindsClusterAdmin":  BindsClusterAdmin,
	}
}

// ruleStrings returns a policy rule's field as strings.
func ruleStrings(rule map[string]interface{}, field string) []string {
	list, _ := rule[field].([]interface{})
	out := make([]string, 0, len(list))
	for _, v := range list {
		s, _ := v.(string)
		out = append(out, s)
	}
	return out
}

// describeRule writes a rule as "verbs on resources", with the API groups
// when they aren't only the core group.
func describeRule(rule map[string]interface{}) string {
	verbs := strings.Join(ruleStrings(rule, "verbs"), ",")
	resources := strings.Join(ruleStrings(rule, "resources"), ",")
	if urls := ruleStrings(rule, "nonResourceURLs"); len(urls) > 0 {
		resources = strings.Join(urls, ",")
	}
	groups := ruleStrings(rule, "apiGroups")
	if len(groups) == 0 || (len(groups) == 1 && groups[0] == "") {
		return verbs + " on " + resources
	}
	return verbs + " on " + resources + " (" + strings.Join(groups, ",") + ")"
}

// RBACWildcards returns the rules of a Role or ClusterRole that use "*" in
// verbs, resources or API groups, as "verbs on resources (groups)". A
// wildcard also grants whatever is added to the cluster later.
//
// Keywords: rbac, role, clusterrole, wildcard, star, permissions, least privilege
//
// Example:
//
//	{{ rbacWildcards .role }}  → [get on * (*)]
func RBACWildcards(role interface{}) []string {
	out := []string{}
	for _, r := range objectList(object(role)["rules"]) {
		for _, f := range []string{"verbs", "resources", "apiGroups"} {
			if contains(ruleStrings(r, f), "*") {
				out = append(out, describeRule(r))
				break
			}
		}
	}
	return out
}

// RBACDangerousRules returns the rules that grant more than they name:
//   - escalate, bind or impersonate (on anything);
//   - get, list or watch on secrets (list returns every Secret's data);
//   - create on pods/exec or pods/attach, get on nodes/proxy;
//   - create on serviceaccounts/token;
//   - any verb on any resource ("*" on "*").
//
// Keywords: rbac, role, clusterrole, escalate, impersonate, secrets, exec, security
//
// Example:
//
//	{{ rbacDangerousRules .role }}  → [get,list on secrets get on * (*) create on pods/exec]
func RBACDangerousRules(role interface{}) []string {
	out := []string{}
	for _, r := range objectList(object(role)["rules"]) {
		if ruleIsDangerous(r) {
			out = append(out, describeRule(r))
		}
	}
	return out
}

// ruleIsDangerous reports whether one rule grants more than it names.
func ruleIsDangerous(r map[string]interface{}) bool {
	verbs, resources := ruleStrings(r, "verbs"), ruleStrings(r, "resources")
	has := func(list []string, items ...string) bool {
		for _, i := range items {
			if contains(list, i) || contains(list, "*") {
				return true
			}
		}
		return false
	}
	switch {
	case has(verbs, "escalate", "bind", "impersonate"):
		return true
	case has(resources, "secrets") && has(verbs, "get", "list", "watch"):
		return true
	case has(resources, "pods/exec", "pods/attach") && has(verbs, "create", "get"):
		return true
	case has(resources, "nodes/proxy") && has(verbs, "get", "create"):
		return true
	case has(resources, "serviceaccounts/token") && has(verbs, "create"):
		return true
	}
	return false
}

// BindsClusterAdmin reports whether a RoleBinding or ClusterRoleBinding
// grants the cluster-admin ClusterRole. Through a RoleBinding it is full
// control of that namespace; through a ClusterRoleBinding, of the cluster.
//
// Keywords: rbac, rolebinding, clusterrolebinding, cluster-admin, admin, security
//
// Example:
//
//	{{ bindsClusterAdmin .roleBinding }}  → true
func BindsClusterAdmin(binding interface{}) bool {
	o := object(binding)
	return nestedString(o, "roleRef", "kind") == "ClusterRole" && nestedString(o, "roleRef", "name") == "cluster-admin"
}
