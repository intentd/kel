package kube

import (
	"text/template"
)

// containerFuncs — Container
//
// Domain: container
//
// Read the containers of a workload: a Pod, a PodTemplate, a CronJob, or
// anything with a pod template at spec.template (Deployment, StatefulSet,
// DaemonSet, ReplicaSet, Job). Functions that look at every container include
// init containers and native sidecars; pass the object through
// withoutInitContainers or withoutInitAndSidecars to leave them out. A
// container index counts spec.containers only.
func containerFuncs() template.FuncMap {
	return template.FuncMap{
		"containerImage":         ContainerImage,
		"containerEnv":           ContainerEnv,
		"containerPort":          ContainerPort,
		"hasContainerPort":       HasContainerPort,
		"containerPortByName":    ContainerPortByName,
		"containerPorts":         ContainerPorts,
		"containerCount":         ContainerCount,
		"withoutInitContainers":  WithoutInitContainers,
		"withoutInitAndSidecars": WithoutInitAndSidecars,
	}
}

// ContainerImage returns the container image at the given index.
//
// Keywords: container, image, deployment, pod, version, runtime
//
// Example:
//
//	{{ containerImage .deployment }}    → "nginx:1.25"
//	{{ containerImage .deployment 1 }}  → "envoyproxy/envoy:v1.30"
func ContainerImage(obj interface{}, args ...int) string {
	idx := 0
	if len(args) > 0 {
		idx = args[0]
	}

	containers := getContainers(obj)
	if idx < 0 || idx >= len(containers) {
		return ""
	}
	cm, ok := containers[idx].(map[string]interface{})
	if !ok {
		return ""
	}
	img, _ := cm["image"].(string)
	return img
}

// ContainerEnv returns the value of a named environment variable from the
// container at the given index.
//
// Keywords: container, environment, env, variable, deployment, pod, config
//
// Example:
//
//	{{ containerEnv .deployment "APP_ENV" }}  → "production"
func ContainerEnv(obj interface{}, key string, args ...int) string {
	idx := 0
	if len(args) > 0 {
		idx = args[0]
	}

	containers := getContainers(obj)
	if idx < 0 || idx >= len(containers) {
		return ""
	}
	cm, ok := containers[idx].(map[string]interface{})
	if !ok {
		return ""
	}
	envList, ok := cm["env"].([]interface{})
	if !ok {
		return ""
	}
	for _, e := range envList {
		if em, ok := e.(map[string]interface{}); ok {
			if name, ok := em["name"].(string); ok && name == key {
				if val, ok := em["value"].(string); ok {
					return val
				}
			}
		}
	}
	return ""
}

// ContainerPort returns a containerPort number: by default the first port of
// the first container; an optional container index and port index choose
// another. 0 when there is no such port.
//
// Keywords: container, port, expose, deployment, pod, int, network
//
// Example:
//
//	{{ containerPort .deployment }}  → 8080
func ContainerPort(obj interface{}, indices ...int) int {
	containerIdx := 0
	portIdx := 0
	if len(indices) > 0 {
		containerIdx = indices[0]
	}
	if len(indices) > 1 {
		portIdx = indices[1]
	}

	containers := getContainers(obj)
	if containerIdx < 0 || containerIdx >= len(containers) {
		return 0
	}
	cm, ok := containers[containerIdx].(map[string]interface{})
	if !ok {
		return 0
	}
	ports, ok := cm["ports"].([]interface{})
	if !ok || portIdx < 0 || portIdx >= len(ports) {
		return 0
	}
	pm, ok := ports[portIdx].(map[string]interface{})
	if !ok {
		return 0
	}
	return int(toInt64(pm["containerPort"]))
}

// HasContainerPort reports whether the container exposes a specific port
// number.
//
// Keywords: container, has, port
//
// Example:
//
//	{{ hasContainerPort .deployment 0 9090 }}  → true
func HasContainerPort(obj interface{}, containerIndex int, port int) bool {
	containers := getContainers(obj)
	if containerIndex < 0 || containerIndex >= len(containers) {
		return false
	}
	cm, ok := containers[containerIndex].(map[string]interface{})
	if !ok {
		return false
	}
	ports, ok := cm["ports"].([]interface{})
	if !ok {
		return false
	}
	for _, p := range ports {
		pm, ok := p.(map[string]interface{})
		if !ok {
			continue
		}
		if int(toInt64(pm["containerPort"])) == port {
			return true
		}
	}
	return false
}

// ContainerPortByName returns the port number for a named container port.
// Returns 0 when not found.
//
// Keywords: by, container, name, port
//
// Example:
//
//	{{ containerPortByName .deployment 0 "metrics" }}  → 9090
func ContainerPortByName(obj interface{}, index int, name string) int {
	if name == "" {
		return 0
	}
	containers := getContainers(obj)
	if index < 0 || index >= len(containers) {
		return 0
	}
	cm, ok := containers[index].(map[string]interface{})
	if !ok {
		return 0
	}
	ports, ok := cm["ports"].([]interface{})
	if !ok {
		return 0
	}
	for _, p := range ports {
		pm, ok := p.(map[string]interface{})
		if !ok {
			continue
		}
		if n, _ := pm["name"].(string); n == name {
			return int(toInt64(pm["containerPort"]))
		}
	}
	return 0
}

// ContainerPorts returns the containerPort numbers the container at index
// exposes.
//
// Keywords: container, ports
//
// Example:
//
//	{{ containerPorts .deployment 0 }}  → [8080 9090]
func ContainerPorts(obj interface{}, index int) []int64 {
	containers := getContainers(obj)
	if index < 0 || index >= len(containers) {
		return nil
	}
	ports, _ := object(containers[index])["ports"].([]interface{})
	var out []int64
	for _, p := range ports {
		if n := toInt64(object(p)["containerPort"]); n > 0 {
			out = append(out, n)
		}
	}
	return out
}

// ContainerCount returns the number of containers in the pod spec, init
// containers and native sidecars included.
//
// Keywords: container, count, init, sidecar
//
// Example:
//
//	{{ containerCount .deployment }}  → 2
//	{{ containerCount .api }}  → 4
func ContainerCount(obj interface{}) int {
	return len(allContainers(obj))
}

// WithoutInitContainers returns the object without the init containers that
// run to completion. Native sidecars (init containers with restartPolicy
// Always) stay: they run next to the app's containers. Pass the result to any
// container function to leave init containers out.
//
// Keywords: container, init, initContainers, sidecar, filter, exclude
//
// Example:
//
//	{{ containerImages (withoutInitContainers .api) }}  → [fluent/fluent-bit:3.1 us-docker.pkg.dev/acme/release/api@sha256:0f2f4ddb docker.io/library/redis:latest]
func WithoutInitContainers(obj interface{}) map[string]interface{} {
	return withInitContainers(obj, func(c map[string]interface{}) bool { return isSidecar(c) })
}

// WithoutInitAndSidecars returns the object without any init containers,
// native sidecars included: only spec.containers remain.
//
// Keywords: container, init, initContainers, sidecar, filter, exclude
//
// Example:
//
//	{{ containerImages (withoutInitAndSidecars .api) }}  → [us-docker.pkg.dev/acme/release/api@sha256:0f2f4ddb docker.io/library/redis:latest]
func WithoutInitAndSidecars(obj interface{}) map[string]interface{} {
	return withInitContainers(obj, func(map[string]interface{}) bool { return false })
}

// withInitContainers returns a copy of obj whose init containers are those
// keep accepts. The maps on the way to the pod spec are copied; obj is not
// changed.
func withInitContainers(obj interface{}, keep func(map[string]interface{}) bool) map[string]interface{} {
	o := object(obj)
	if o == nil {
		return nil
	}
	path := podSpecPath(o)
	spec, _ := Get(o, path...).(map[string]interface{})
	if path == nil || spec == nil {
		return o
	}
	var kept []interface{}
	for _, c := range objectList(spec["initContainers"]) {
		if keep(c) {
			kept = append(kept, c)
		}
	}
	newSpec := make(map[string]interface{}, len(spec))
	for k, v := range spec {
		newSpec[k] = v
	}
	if len(kept) > 0 {
		newSpec["initContainers"] = kept
	} else {
		delete(newSpec, "initContainers")
	}
	return setAlong(o, path, newSpec)
}

// setAlong returns a copy of m with the value at path replaced, copying each
// map on the way.
func setAlong(m map[string]interface{}, path []string, v interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(m))
	for k, val := range m {
		out[k] = val
	}
	if len(path) == 1 {
		out[path[0]] = v
		return out
	}
	child, _ := m[path[0]].(map[string]interface{})
	out[path[0]] = setAlong(child, path[1:], v)
	return out
}

// isSidecar reports whether an init container is a native sidecar.
func isSidecar(c map[string]interface{}) bool {
	p, _ := c["restartPolicy"].(string)
	return p == "Always"
}

// podSpecPath returns the path to obj's pod spec: spec for a Pod,
// template.spec for a PodTemplate, spec.jobTemplate.spec.template.spec for a
// CronJob, spec.template.spec for the other workloads. Without a kind, the
// shape decides: a spec that holds containers is a Pod's. Nil when obj has
// none of them.
func podSpecPath(o map[string]interface{}) []string {
	spec, _ := o["spec"].(map[string]interface{})
	switch nestedString(o, "kind") {
	case "Pod":
		return []string{"spec"}
	case "PodTemplate":
		return []string{"template", "spec"}
	case "CronJob":
		return []string{"spec", "jobTemplate", "spec", "template", "spec"}
	case "Deployment", "StatefulSet", "DaemonSet", "ReplicaSet", "Job", "ReplicationController":
		return []string{"spec", "template", "spec"}
	}
	switch {
	case spec != nil && spec["containers"] != nil:
		return []string{"spec"}
	case spec != nil && spec["jobTemplate"] != nil:
		return []string{"spec", "jobTemplate", "spec", "template", "spec"}
	case spec != nil && spec["template"] != nil:
		return []string{"spec", "template", "spec"}
	case o["template"] != nil:
		return []string{"template", "spec"}
	}
	return nil
}

// podSpec returns obj's pod spec, nil when it has none.
func podSpec(obj interface{}) map[string]interface{} {
	o := object(obj)
	if o == nil {
		return nil
	}
	path := podSpecPath(o)
	if path == nil {
		return nil
	}
	spec, _ := Get(o, path...).(map[string]interface{})
	return spec
}

// getContainers returns spec.containers: what a container index counts.
func getContainers(obj interface{}) []interface{} {
	containers, _ := podSpec(obj)["containers"].([]interface{})
	return containers
}

// allContainers returns every container in obj's pod spec: init containers
// (native sidecars included) first, in the order they start, then
// spec.containers.
func allContainers(obj interface{}) []map[string]interface{} {
	spec := podSpec(obj)
	if spec == nil {
		return nil
	}
	return append(objectList(spec["initContainers"]), objectList(spec["containers"])...)
}
