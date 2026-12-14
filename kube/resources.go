package kube

import (
	"text/template"
)

// containerResourceFuncs — Container
//
// Domain: container
//
// Check a workload's resource requests and limits, container by container:
// whether every container sets them, and which containers don't, so a
// denial can name them.
func containerResourceFuncs() template.FuncMap {
	return template.FuncMap{
		"hasResources":                     HasResources,
		"hasResourceCPU":                   HasResourceCPU,
		"hasResourceMemory":                HasResourceMemory,
		"hasResourceCPURequest":            HasResourceCPURequest,
		"hasResourceCPULimit":              HasResourceCPULimit,
		"hasResourceMemoryRequest":         HasResourceMemoryRequest,
		"hasResourceMemoryLimit":           HasResourceMemoryLimit,
		"hasRequestAndLimit":               HasRequestAndLimit,
		"containersWithoutResources":       ContainersWithoutResources,
		"containersWithoutRequestAndLimit": ContainersWithoutRequestAndLimit,
	}
}

// defaultResources are what hasRequestAndLimit checks when given none.
var defaultResources = []string{"cpu", "memory"}

// resourceSet reports whether a container sets resources.<kind>.<name>
// (kind is requests or limits) to a non-empty value. A limit counts as the
// request too: when a container sets only the limit, Kubernetes sets the
// request to it when it creates the Pod (in a Deployment's pod template the
// request is still unset).
func resourceSet(c map[string]interface{}, kind, name string) bool {
	if kind == "requests" && quantitySet(c, "limits", name) {
		return true
	}
	return quantitySet(c, kind, name)
}

// quantitySet reports whether resources.<kind>.<name> is set, as written.
func quantitySet(c map[string]interface{}, kind, name string) bool {
	v := Get(c, "resources", kind, name)
	return v != nil && v != ""
}

// everyContainer reports whether obj has containers and every one passes ok.
// Init containers and native sidecars count.
func everyContainer(obj interface{}, ok func(map[string]interface{}) bool) bool {
	containers := allContainers(obj)
	if len(containers) == 0 {
		return false
	}
	for _, c := range containers {
		if !ok(c) {
			return false
		}
	}
	return true
}

// containersFailing returns the names of the containers that don't pass ok.
func containersFailing(obj interface{}, ok func(map[string]interface{}) bool) []string {
	out := []string{}
	for _, c := range allContainers(obj) {
		if !ok(c) {
			name, _ := c["name"].(string)
			out = append(out, name)
		}
	}
	return out
}

// declaresResources reports whether a container sets any request or limit.
func declaresResources(c map[string]interface{}) bool {
	requests, _ := Get(c, "resources", "requests").(map[string]interface{})
	limits, _ := Get(c, "resources", "limits").(map[string]interface{})
	return len(requests) > 0 || len(limits) > 0
}

// requestAndLimit returns a check that a container sets both a request and a
// limit for each resource.
func requestAndLimit(resources []string) func(map[string]interface{}) bool {
	if len(resources) == 0 {
		resources = defaultResources
	}
	return func(c map[string]interface{}) bool {
		for _, r := range resources {
			if !resourceSet(c, "requests", r) || !resourceSet(c, "limits", r) {
				return false
			}
		}
		return true
	}
}

// HasResources reports whether every container sets at least one request or
// limit. Init containers and native sidecars count; false when the object has
// no containers.
//
// Keywords: container, resources, requests, limits, admission, policy
//
// Example:
//
//	{{ hasResources .api }}  → false
//	{{ hasResources (withoutInitContainers .api) }}  → true
func HasResources(obj interface{}) bool {
	return everyContainer(obj, declaresResources)
}

// HasResourceCPU reports whether every container sets a CPU request or limit.
//
// Keywords: container, resources, cpu, requests, limits
//
// Example:
//
//	{{ hasResourceCPU (withoutInitContainers .api) }}  → true
func HasResourceCPU(obj interface{}) bool {
	return everyContainer(obj, func(c map[string]interface{}) bool {
		return resourceSet(c, "requests", "cpu") || resourceSet(c, "limits", "cpu")
	})
}

// HasResourceMemory reports whether every container sets a memory request or
// limit.
//
// Keywords: container, resources, memory, requests, limits
//
// Example:
//
//	{{ hasResourceMemory (withoutInitContainers .api) }}  → true
func HasResourceMemory(obj interface{}) bool {
	return everyContainer(obj, func(c map[string]interface{}) bool {
		return resourceSet(c, "requests", "memory") || resourceSet(c, "limits", "memory")
	})
}

// HasResourceCPURequest reports whether every container sets a CPU request.
// A CPU limit counts: Kubernetes sets the request to it when the request is
// unset.
//
// Keywords: container, resources, cpu, requests
//
// Example:
//
//	{{ hasResourceCPURequest (withoutInitContainers .api) }}  → true
func HasResourceCPURequest(obj interface{}) bool {
	return everyContainer(obj, func(c map[string]interface{}) bool { return resourceSet(c, "requests", "cpu") })
}

// HasResourceCPULimit reports whether every container sets a CPU limit.
//
// Keywords: container, resources, cpu, limits
//
// Example:
//
//	{{ hasResourceCPULimit (withoutInitContainers .api) }}  → false
func HasResourceCPULimit(obj interface{}) bool {
	return everyContainer(obj, func(c map[string]interface{}) bool { return resourceSet(c, "limits", "cpu") })
}

// HasResourceMemoryRequest reports whether every container sets a memory
// request. A memory limit counts, as for hasResourceCPURequest.
//
// Keywords: container, resources, memory, requests
//
// Example:
//
//	{{ hasResourceMemoryRequest (withoutInitContainers .api) }}  → true
func HasResourceMemoryRequest(obj interface{}) bool {
	return everyContainer(obj, func(c map[string]interface{}) bool { return resourceSet(c, "requests", "memory") })
}

// HasResourceMemoryLimit reports whether every container sets a memory limit.
//
// Keywords: container, resources, memory, limits
//
// Example:
//
//	{{ hasResourceMemoryLimit (withoutInitContainers .api) }}  → false
func HasResourceMemoryLimit(obj interface{}) bool {
	return everyContainer(obj, func(c map[string]interface{}) bool { return resourceSet(c, "limits", "memory") })
}

// HasRequestAndLimit reports whether every container sets both a request and
// a limit for each named resource; CPU and memory when none is named.
//
// Keywords: container, resources, requests, limits, cpu, memory, admission, policy
//
// Example:
//
//	{{ hasRequestAndLimit .api }}  → false
//	{{ hasRequestAndLimit (withoutInitAndSidecars .api) "memory" }}  → false
func HasRequestAndLimit(obj interface{}, resources ...string) bool {
	return everyContainer(obj, requestAndLimit(resources))
}

// ContainersWithoutResources returns the names of the containers that set no
// request or limit at all. Empty when every container sets one.
//
// Keywords: container, resources, requests, limits, missing, admission, policy
//
// Example:
//
//	{{ containersWithoutResources .api }}  → [migrate]
func ContainersWithoutResources(obj interface{}) []string {
	return containersFailing(obj, declaresResources)
}

// ContainersWithoutRequestAndLimit returns the names of the containers that
// lack a request or a limit for a named resource; CPU and memory when none is
// named. Empty when every container sets both.
//
// Keywords: container, resources, requests, limits, cpu, memory, missing, admission, policy
//
// Example:
//
//	{{ containersWithoutRequestAndLimit .api }}  → [migrate log-shipper worker]
//	{{ containersWithoutRequestAndLimit .api "memory" }}  → [migrate worker]
func ContainersWithoutRequestAndLimit(obj interface{}, resources ...string) []string {
	return containersFailing(obj, requestAndLimit(resources))
}
