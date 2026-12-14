package kube

import (
	"fmt"
	"strconv"
	"text/template"
)

// workloadFuncs — Workload
//
// Domain: workload
//
// Read a workload's pod spec as Kubernetes runs it: probes, its QoS class,
// the service account and its token, the Secrets, ConfigMaps and claims it
// reads, and where it may be scheduled. Works on a Pod, a PodTemplate, a
// CronJob or any workload with a pod template.
func workloadFuncs() template.FuncMap {
	return template.FuncMap{
		"hasReadinessProbe":      HasReadinessProbe,
		"hasLivenessProbe":       HasLivenessProbe,
		"containersWithoutProbe": ContainersWithoutProbe,
		"qosClass":               QOSClass,
		"serviceAccountName":     ServiceAccountName,
		"automountsToken":        AutomountsToken,
		"referencedSecrets":      ReferencedSecrets,
		"referencedConfigMaps":   ReferencedConfigMaps,
		"referencedPVCs":         ReferencedPVCs,
		"tolerates":              Tolerates,
		"untoleratedTaints":      UntoleratedTaints,
		"matchesNode":            MatchesNode,
		"spreadsAcrossZones":     SpreadsAcrossZones,
	}
}

// zoneKey is the well-known label for a node's zone.
const zoneKey = "topology.kubernetes.io/zone"

// probedContainers returns the containers that can have probes: the app
// containers and native sidecars. Init containers that run to completion
// can't.
func probedContainers(obj interface{}) []map[string]interface{} {
	spec := podSpec(obj)
	var out []map[string]interface{}
	for _, c := range objectList(spec["initContainers"]) {
		if isSidecar(c) {
			out = append(out, c)
		}
	}
	return append(out, objectList(spec["containers"])...)
}

// probeField maps a probe kind to its container field.
func probeField(kind string) (string, error) {
	switch kind {
	case "readiness", "liveness", "startup":
		return kind + "Probe", nil
	}
	return "", fmt.Errorf("probe %q: want readiness, liveness or startup", kind)
}

// HasReadinessProbe reports whether every container that can have one has a
// readiness probe: the app containers and native sidecars. Without one, a pod
// is counted ready, and sent traffic, as soon as its containers start.
//
// Keywords: probe, readiness, ready, health, traffic, container
//
// Example:
//
//	{{ hasReadinessProbe .api }}  → false
func HasReadinessProbe(obj interface{}) bool {
	names, _ := ContainersWithoutProbe(obj, "readiness")
	return len(probedContainers(obj)) > 0 && len(names) == 0
}

// HasLivenessProbe reports whether every container that can have one has a
// liveness probe.
//
// Keywords: probe, liveness, restart, health, container
//
// Example:
//
//	{{ hasLivenessProbe .api }}  → false
func HasLivenessProbe(obj interface{}) bool {
	names, _ := ContainersWithoutProbe(obj, "liveness")
	return len(probedContainers(obj)) > 0 && len(names) == 0
}

// ContainersWithoutProbe returns the names of the containers without a probe
// of a kind: "readiness", "liveness" or "startup". Only app containers and
// native sidecars are checked: other init containers can't have probes.
//
// Keywords: probe, readiness, liveness, startup, missing, container, admission
//
// Example:
//
//	{{ containersWithoutProbe .api "readiness" }}  → [log-shipper worker]
func ContainersWithoutProbe(obj interface{}, kind string) ([]string, error) {
	field, err := probeField(kind)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, c := range probedContainers(obj) {
		if c[field] == nil {
			name, _ := c["name"].(string)
			out = append(out, name)
		}
	}
	return out, nil
}

// QOSClass returns the QoS class Kubernetes gives the pod, which decides what
// is evicted first when a node runs short: "Guaranteed" when every container
// sets CPU and memory limits equal to its requests, "BestEffort" when none
// sets any request or limit, "Burstable" otherwise. A limit without a request
// counts as both, as Kubernetes defaults the request to it.
//
// Keywords: qos, quality of service, guaranteed, burstable, besteffort, eviction, resources
//
// Example:
//
//	{{ qosClass .api }}  → "Burstable"
//	{{ qosClass .debug }}  → "Guaranteed"
func QOSClass(obj interface{}) string {
	containers := allContainers(obj)
	if len(containers) == 0 {
		return ""
	}
	anySet, guaranteed := false, true
	for _, c := range containers {
		for _, r := range defaultResources {
			req, lim := quantityString(c, "requests", r), quantityString(c, "limits", r)
			if req == "" {
				req = lim
			}
			if req != "" || lim != "" {
				anySet = true
			}
			if lim == "" || !sameQuantity(req, lim) {
				guaranteed = false
			}
		}
		requests, _ := Get(c, "resources", "requests").(map[string]interface{})
		limits, _ := Get(c, "resources", "limits").(map[string]interface{})
		if len(requests) > 0 || len(limits) > 0 {
			anySet = true
		}
	}
	switch {
	case guaranteed:
		return "Guaranteed"
	case !anySet:
		return "BestEffort"
	}
	return "Burstable"
}

// quantityString returns resources.<kind>.<name> as a string ("" when unset).
func quantityString(c map[string]interface{}, kind, name string) string {
	switch v := Get(c, "resources", kind, name).(type) {
	case nil:
		return ""
	case string:
		return v
	default:
		return strconv.FormatInt(toInt64(v), 10)
	}
}

// sameQuantity reports whether two quantities are equal ("1" and "1000m" are).
func sameQuantity(a, b string) bool {
	if a == b {
		return true
	}
	fa, errA := ParseQuantity(a)
	fb, errB := ParseQuantity(b)
	return errA == nil && errB == nil && fa == fb
}

// ServiceAccountName returns the service account the pod runs as: "default"
// when none is named.
//
// Keywords: serviceaccount, service account, identity, rbac, default
//
// Example:
//
//	{{ serviceAccountName .api }}  → "api"
//	{{ serviceAccountName .debug }}  → "default"
func ServiceAccountName(obj interface{}) string {
	spec := podSpec(obj)
	if spec == nil {
		return ""
	}
	if n, _ := spec["serviceAccountName"].(string); n != "" {
		return n
	}
	if n, _ := spec["serviceAccount"].(string); n != "" {
		return n
	}
	return "default"
}

// AutomountsToken reports whether the pod gets its service account's API
// token mounted. It does unless automountServiceAccountToken is false on the
// pod. (The ServiceAccount's own setting applies when the pod leaves it unset;
// pass the ServiceAccount to take it into account.)
//
// Keywords: serviceaccount, token, automount, api, credentials, security
//
// Example:
//
//	{{ automountsToken .api }}  → true
func AutomountsToken(obj interface{}, serviceAccount ...map[string]interface{}) bool {
	spec := podSpec(obj)
	if spec == nil {
		return false
	}
	if b, ok := spec["automountServiceAccountToken"].(bool); ok {
		return b
	}
	if len(serviceAccount) > 0 {
		if b, ok := serviceAccount[0]["automountServiceAccountToken"].(bool); ok {
			return b
		}
	}
	return true
}

// references collects the names a pod spec refers to, in order, without
// duplicates.
type references struct {
	seen map[string]bool
	out  []string
}

func (r *references) add(name string) {
	if name == "" || r.seen[name] {
		return
	}
	if r.seen == nil {
		r.seen = map[string]bool{}
	}
	r.seen[name] = true
	r.out = append(r.out, name)
}

func (r *references) list() []string {
	if r.out == nil {
		return []string{}
	}
	return r.out
}

// ReferencedSecrets returns the Secrets the pod reads: image pull secrets,
// secret and projected volumes, env secretKeyRef and envFrom secretRef, in
// every container.
//
// Keywords: secret, secrets, references, env, envFrom, volumes, imagePullSecrets, dependencies
//
// Example:
//
//	{{ referencedSecrets .api }}  → [registry-creds api-tls api-db]
func ReferencedSecrets(obj interface{}) []string {
	spec := podSpec(obj)
	var r references
	for _, s := range objectList(spec["imagePullSecrets"]) {
		r.add(nestedString(s, "name"))
	}
	for _, v := range objectList(spec["volumes"]) {
		r.add(nestedString(v, "secret", "secretName"))
		for _, src := range objectList(nested(v, "projected", "sources")) {
			r.add(nestedString(src, "secret", "name"))
		}
	}
	for _, c := range securityContainers(spec) {
		for _, e := range objectList(c["env"]) {
			r.add(nestedString(e, "valueFrom", "secretKeyRef", "name"))
		}
		for _, e := range objectList(c["envFrom"]) {
			r.add(nestedString(e, "secretRef", "name"))
		}
	}
	return r.list()
}

// ReferencedConfigMaps returns the ConfigMaps the pod reads: configMap and
// projected volumes, env configMapKeyRef and envFrom configMapRef, in every
// container.
//
// Keywords: configmap, configmaps, references, env, envFrom, volumes, dependencies
//
// Example:
//
//	{{ referencedConfigMaps .api }}  → [api-config api-env]
func ReferencedConfigMaps(obj interface{}) []string {
	spec := podSpec(obj)
	var r references
	for _, v := range objectList(spec["volumes"]) {
		r.add(nestedString(v, "configMap", "name"))
		for _, src := range objectList(nested(v, "projected", "sources")) {
			r.add(nestedString(src, "configMap", "name"))
		}
	}
	for _, c := range securityContainers(spec) {
		for _, e := range objectList(c["env"]) {
			r.add(nestedString(e, "valueFrom", "configMapKeyRef", "name"))
		}
		for _, e := range objectList(c["envFrom"]) {
			r.add(nestedString(e, "configMapRef", "name"))
		}
	}
	return r.list()
}

// ReferencedPVCs returns the PersistentVolumeClaims the pod's volumes name.
// A StatefulSet's volumeClaimTemplates and ephemeral volumes create their
// claims, named after the pod, and aren't listed.
//
// Keywords: pvc, persistentvolumeclaim, claims, volumes, storage, references
//
// Example:
//
//	{{ referencedPVCs .api }}  → [api-data]
func ReferencedPVCs(obj interface{}) []string {
	var r references
	for _, v := range objectList(podSpec(obj)["volumes"]) {
		r.add(nestedString(v, "persistentVolumeClaim", "claimName"))
	}
	return r.list()
}

// Tolerates reports whether the pod tolerates every taint on the node that
// keeps pods off it (NoSchedule and NoExecute; PreferNoSchedule only steers).
// A toleration with operator Exists and no key tolerates every taint; one
// with no effect matches every effect.
//
// Keywords: tolerations, taints, node, scheduling, NoSchedule, NoExecute
//
// Example:
//
//	{{ tolerates .api .node }}  → true
//	{{ tolerates .debug .node }}  → false
func Tolerates(pod interface{}, node interface{}) bool {
	return len(UntoleratedTaints(pod, node)) == 0
}

// UntoleratedTaints returns the node's NoSchedule and NoExecute taints the
// pod doesn't tolerate, as key=value:effect.
//
// Keywords: tolerations, taints, node, scheduling, NoSchedule, NoExecute
//
// Example:
//
//	{{ untoleratedTaints .debug .node }}  → [dedicated=payments:NoSchedule]
func UntoleratedTaints(pod interface{}, node interface{}) []string {
	tolerations := objectList(podSpec(pod)["tolerations"])
	out := []string{}
	for _, t := range objectList(nested(object(node), "spec", "taints")) {
		effect := nestedString(t, "effect")
		if effect != "NoSchedule" && effect != "NoExecute" {
			continue
		}
		tolerated := false
		for _, tol := range tolerations {
			if toleratesTaint(tol, t) {
				tolerated = true
				break
			}
		}
		if !tolerated {
			out = append(out, nestedString(t, "key")+"="+nestedString(t, "value")+":"+effect)
		}
	}
	return out
}

// toleratesTaint reports whether one toleration matches one taint.
func toleratesTaint(tol, taint map[string]interface{}) bool {
	if e := nestedString(tol, "effect"); e != "" && e != nestedString(taint, "effect") {
		return false
	}
	key, op := nestedString(tol, "key"), nestedString(tol, "operator")
	if key == "" {
		return op == "Exists"
	}
	if key != nestedString(taint, "key") {
		return false
	}
	if op == "Exists" {
		return true
	}
	return nestedString(tol, "value") == nestedString(taint, "value")
}

// MatchesNode reports whether the node's labels satisfy the pod's
// nodeSelector and its required node affinity (any one of the
// nodeSelectorTerms; In, NotIn, Exists, DoesNotExist, Gt, Lt). Taints are
// separate: see tolerates.
//
// Keywords: nodeSelector, affinity, node, scheduling, labels, placement
//
// Example:
//
//	{{ matchesNode .api .node }}  → true
func MatchesNode(pod interface{}, node interface{}) bool {
	spec := podSpec(pod)
	n := object(node)
	labels, _ := nested(n, "metadata", "labels").(map[string]interface{})
	ns, _ := spec["nodeSelector"].(map[string]interface{})
	if !labelsContain(labels, ns) {
		return false
	}
	terms := objectList(nested(spec, "affinity", "nodeAffinity", "requiredDuringSchedulingIgnoredDuringExecution", "nodeSelectorTerms"))
	if len(terms) == 0 {
		return true
	}
	fields := map[string]interface{}{"metadata.name": nestedString(n, "metadata", "name")}
	for _, term := range terms {
		if nodeTermMatches(term, labels, fields) {
			return true
		}
	}
	return false
}

// nodeTermMatches evaluates one nodeSelectorTerm: all of its expressions.
func nodeTermMatches(term, labels, fields map[string]interface{}) bool {
	exprs, fieldExprs := objectList(term["matchExpressions"]), objectList(term["matchFields"])
	if len(exprs) == 0 && len(fieldExprs) == 0 {
		return false
	}
	for _, e := range exprs {
		if !nodeExpressionMatches(e, labels) {
			return false
		}
	}
	for _, e := range fieldExprs {
		if !nodeExpressionMatches(e, fields) {
			return false
		}
	}
	return true
}

// nodeExpressionMatches is a label selector expression plus Gt and Lt.
func nodeExpressionMatches(e, labels map[string]interface{}) bool {
	op, _ := e["operator"].(string)
	if op != "Gt" && op != "Lt" {
		return expressionMatches(e, labels)
	}
	got, has := labels[nestedString(e, "key")]
	values, _ := e["values"].([]interface{})
	if !has || len(values) != 1 {
		return false
	}
	gv, err1 := strconv.ParseInt(labelString(got), 10, 64)
	wv, err2 := strconv.ParseInt(labelString(values[0]), 10, 64)
	if err1 != nil || err2 != nil {
		return false
	}
	if op == "Gt" {
		return gv > wv
	}
	return gv < wv
}

// SpreadsAcrossZones reports whether the pod spreads its replicas over zones:
// a topology spread constraint or a pod anti-affinity term on
// topology.kubernetes.io/zone.
//
// Keywords: topology, spread, zones, anti-affinity, availability, scheduling
//
// Example:
//
//	{{ spreadsAcrossZones .api }}  → true
func SpreadsAcrossZones(obj interface{}) bool {
	spec := podSpec(obj)
	for _, c := range objectList(spec["topologySpreadConstraints"]) {
		if nestedString(c, "topologyKey") == zoneKey {
			return true
		}
	}
	anti := nested(spec, "affinity", "podAntiAffinity")
	for _, t := range objectList(nested(object(anti), "requiredDuringSchedulingIgnoredDuringExecution")) {
		if nestedString(t, "topologyKey") == zoneKey {
			return true
		}
	}
	for _, t := range objectList(nested(object(anti), "preferredDuringSchedulingIgnoredDuringExecution")) {
		if nestedString(t, "podAffinityTerm", "topologyKey") == zoneKey {
			return true
		}
	}
	return false
}
