package kube

import (
	"strconv"
	"text/template"
)

// selectorFuncs — Selector
//
// Domain: selector
//
// Evaluate label selectors as Kubernetes does: matchLabels and
// matchExpressions (In, NotIn, Exists, DoesNotExist), the shape Deployments,
// StatefulSets, PodDisruptionBudgets, NetworkPolicies and topology spread
// use. An empty selector selects everything; a missing one selects nothing.
func selectorFuncs() template.FuncMap {
	return template.FuncMap{
		"selectorMatches":         SelectorMatches,
		"selectedNames":           SelectedNames,
		"selectorMatchesTemplate": SelectorMatchesTemplate,
	}
}

// SelectorMatches reports whether a label selector selects obj. The selector
// is a LabelSelector (matchLabels, matchExpressions) or a plain map of labels,
// as a Service's selector is. An empty selector selects every object; a
// missing (nil) one selects none. obj's labels are its pod template's for a
// workload, its own otherwise.
//
// Keywords: selector, labels, matchLabels, matchExpressions, match, select
//
// Example:
//
//	{{ selectorMatches .pdb.spec.selector .api }}  → true
//	{{ selectorMatches (map "matchExpressions" (list (map "key" "app" "operator" "NotIn" "values" (list "api")))) .api }}  → false
func SelectorMatches(selector interface{}, obj interface{}) bool {
	return selectorMatchesLabels(selector, podLabels(obj))
}

// SelectedNames returns the names of the objects a label selector selects,
// in order (see selectorMatches).
//
// Keywords: selector, labels, select, names, pods, filter
//
// Example:
//
//	{{ selectedNames (map "matchLabels" (map "app" "web")) .pods }}  → [web-0 web-1 web-2]
func SelectedNames(selector interface{}, objs interface{}) []string {
	out := []string{}
	for _, o := range objectList(objs) {
		if selectorMatchesLabels(selector, podLabels(o)) {
			out = append(out, Name(o))
		}
	}
	return out
}

// SelectorMatchesTemplate reports whether a workload's spec.selector selects
// its own pod template's labels. The API server rejects a Deployment whose
// selector doesn't; a manifest can be checked before it is applied.
//
// Keywords: selector, template, labels, deployment, statefulset, validate
//
// Example:
//
//	{{ selectorMatchesTemplate .api }}  → true
func SelectorMatchesTemplate(obj interface{}) bool {
	o := object(obj)
	selector, ok := nested(o, "spec", "selector").(map[string]interface{})
	if !ok {
		return false
	}
	labels, _ := nested(o, "spec", "template", "metadata", "labels").(map[string]interface{})
	return selectorMatchesLabels(selector, labels)
}

// podLabels returns the labels a selector is matched against: a workload's
// pod template labels, or the object's own.
func podLabels(obj interface{}) map[string]interface{} {
	o := object(obj)
	if o == nil {
		return nil
	}
	var path []string
	switch p := podSpecPath(o); {
	case len(p) > 1 && p[len(p)-1] == "spec":
		path = append(append([]string{}, p[:len(p)-1]...), "metadata", "labels")
	default:
		path = []string{"metadata", "labels"}
	}
	labels, _ := nested(o, path...).(map[string]interface{})
	if labels == nil && len(path) > 2 {
		labels, _ = nested(o, "metadata", "labels").(map[string]interface{})
	}
	return labels
}

// selectorMatchesLabels evaluates a LabelSelector, or a plain label map,
// against labels.
func selectorMatchesLabels(selector interface{}, labels map[string]interface{}) bool {
	sel := object(selector)
	if sel == nil {
		return false
	}
	_, hasML := sel["matchLabels"]
	_, hasME := sel["matchExpressions"]
	if !hasML && !hasME {
		return labelsContain(labels, sel)
	}
	ml, _ := sel["matchLabels"].(map[string]interface{})
	if !labelsContain(labels, ml) {
		return false
	}
	for _, e := range objectList(sel["matchExpressions"]) {
		if !expressionMatches(e, labels) {
			return false
		}
	}
	return true
}

// labelsContain reports whether labels has every key=value in want.
func labelsContain(labels, want map[string]interface{}) bool {
	for k, v := range want {
		got, ok := labels[k]
		if !ok || labelString(got) != labelString(v) {
			return false
		}
	}
	return true
}

// expressionMatches evaluates one matchExpressions requirement (In, NotIn,
// Exists, DoesNotExist) against labels.
func expressionMatches(e map[string]interface{}, labels map[string]interface{}) bool {
	key, _ := e["key"].(string)
	op, _ := e["operator"].(string)
	got, has := labels[key]
	switch op {
	case "In":
		return has && inValues(labelString(got), e["values"])
	case "NotIn":
		return !has || !inValues(labelString(got), e["values"])
	case "Exists":
		return has
	case "DoesNotExist":
		return !has
	}
	return false
}

// inValues reports whether s is one of values.
func inValues(s string, values interface{}) bool {
	list, _ := values.([]interface{})
	for _, v := range list {
		if labelString(v) == s {
			return true
		}
	}
	if strs, ok := values.([]string); ok {
		for _, v := range strs {
			if v == s {
				return true
			}
		}
	}
	return false
}

// labelString is a label value as a string; YAML may have decoded "true" or
// "4" as another type.
func labelString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case nil:
		return ""
	}
	return strconv.FormatInt(toInt64(v), 10)
}
