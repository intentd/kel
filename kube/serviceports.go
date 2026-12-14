package kube

import (
	"text/template"
)

// servicePortFuncs — Service
//
// Domain: service
//
// What a Service's spec means: its type (ClusterIP when unset), every port
// and node port, the container port a targetPort reaches (by number or by a
// container port's name), whether it is headless, has a selector, selects a
// pod, and opens ports on every node.
func servicePortFuncs() template.FuncMap {
	return template.FuncMap{
		"serviceType":        ServiceType,
		"serviceNodePorts":   ServiceNodePorts,
		"servicePort":        ServicePort,
		"serviceTargetPort":  ServiceTargetPort,
		"serviceIsHeadless":  ServiceIsHeadless,
		"serviceHasSelector": ServiceHasSelector,
		"serviceSelectsPod":  ServiceSelectsPod,
		"hasNodePorts":       HasNodePorts,
		"isNodePortInRange":  IsNodePortInRange,
	}
}

// Default NodePort range (the API server's --service-node-port-range).
const (
	nodePortMin = 30000
	nodePortMax = 32767
)

// ServiceType returns the Service's type: "ClusterIP" when unset.
//
// Keywords: service, type, ClusterIP, NodePort, LoadBalancer, ExternalName
//
// Example:
//
//	{{ serviceType .apiService }}  → "LoadBalancer"
//	{{ serviceType .service }}  → "ClusterIP"
func ServiceType(svc interface{}) string {
	if t := nestedString(object(svc), "spec", "type"); t != "" {
		return t
	}
	return "ClusterIP"
}

// servicePorts returns spec.ports.
func servicePorts(svc interface{}) []map[string]interface{} {
	return objectList(nested(object(svc), "spec", "ports"))
}

// ServiceNodePorts returns the node port of every Service port that has one.
//
// Keywords: service, nodePort, ports, NodePort, LoadBalancer
//
// Example:
//
//	{{ serviceNodePorts .apiService }}  → [31080 31090]
func ServiceNodePorts(svc interface{}) []int64 {
	out := []int64{}
	for _, p := range servicePorts(svc) {
		if n := toInt64(p["nodePort"]); n > 0 {
			out = append(out, n)
		}
	}
	return out
}

// servicePortEntry returns the Service port with the name, or the first one
// when no name is given.
func servicePortEntry(svc interface{}, name []string) map[string]interface{} {
	ports := servicePorts(svc)
	if len(name) == 0 || name[0] == "" {
		if len(ports) > 0 {
			return ports[0]
		}
		return nil
	}
	for _, p := range ports {
		if nestedString(p, "name") == name[0] {
			return p
		}
	}
	return nil
}

// ServicePort returns the port number of the Service port with the name, or
// of the first port when no name is given. 0 when there is none.
//
// Keywords: service, port, name, number
//
// Example:
//
//	{{ servicePort .apiService "metrics" }}  → 9090
func ServicePort(svc interface{}, name ...string) int {
	return int(toInt64(servicePortEntry(svc, name)["port"]))
}

// ServiceTargetPort returns the container port a Service port sends traffic
// to on a pod: targetPort when it is a number, the pod's container port of
// that name when it is a name (pods may differ), and port when targetPort is
// unset. The Service port is the named one, or the first. 0 when the name
// matches no container port. The pod may be a workload: its pod template is
// read.
//
// Keywords: service, targetPort, port, container, named port, routing
//
// Example:
//
//	{{ serviceTargetPort .apiService .api }}  → 8080
//	{{ serviceTargetPort .apiService .api "metrics" }}  → 9090
func ServiceTargetPort(svc interface{}, pod interface{}, name ...string) int {
	p := servicePortEntry(svc, name)
	if p == nil {
		return 0
	}
	switch tp := p["targetPort"].(type) {
	case nil:
		return int(toInt64(p["port"]))
	case string:
		for _, c := range allContainers(pod) {
			for _, cp := range objectList(c["ports"]) {
				if nestedString(cp, "name") == tp {
					return int(toInt64(cp["containerPort"]))
				}
			}
		}
		return 0
	default:
		return int(toInt64(tp))
	}
}

// ServiceIsHeadless reports whether the Service is headless (clusterIP
// None): DNS returns the pods' addresses and nothing load-balances.
//
// Keywords: service, headless, clusterIP, None, statefulset, dns
//
// Example:
//
//	{{ serviceIsHeadless .apiService }}  → false
func ServiceIsHeadless(svc interface{}) bool {
	return nestedString(object(svc), "spec", "clusterIP") == "None"
}

// ServiceHasSelector reports whether the Service selects pods. Without a
// selector Kubernetes manages no endpoints for it: someone else has to (an
// ExternalName Service has none at all).
//
// Keywords: service, selector, endpoints, pods, ExternalName
//
// Example:
//
//	{{ serviceHasSelector .apiService }}  → true
func ServiceHasSelector(svc interface{}) bool {
	if ServiceType(svc) == "ExternalName" {
		return false
	}
	sel, _ := nested(object(svc), "spec", "selector").(map[string]interface{})
	return len(sel) > 0
}

// ServiceSelectsPod reports whether the Service's selector selects the pod:
// every selector label matches. A Service selects only pods in its own
// namespace; when both name one, they must agree. The pod may be a workload:
// its pod template's labels are read.
//
// Keywords: service, selector, pod, labels, match, routing
//
// Example:
//
//	{{ serviceSelectsPod .apiService .api }}  → true
func ServiceSelectsPod(svc interface{}, pod interface{}) bool {
	if !ServiceHasSelector(svc) {
		return false
	}
	if a, b := Namespace(svc), Namespace(pod); a != "" && b != "" && a != b {
		return false
	}
	sel, _ := nested(object(svc), "spec", "selector").(map[string]interface{})
	return labelsContain(podLabels(pod), sel)
}

// HasNodePorts reports whether the Service opens a port on every
// node: a NodePort Service, or a LoadBalancer one unless
// allocateLoadBalancerNodePorts is false.
//
// Keywords: service, nodePort, NodePort, LoadBalancer, exposure, security
//
// Example:
//
//	{{ hasNodePorts .apiService }}  → true
func HasNodePorts(svc interface{}) bool {
	switch ServiceType(svc) {
	case "NodePort":
		return true
	case "LoadBalancer":
		b, set := nested(object(svc), "spec", "allocateLoadBalancerNodePorts").(bool)
		return !set || b
	}
	return false
}

// IsNodePortInRange reports whether a port is in Kubernetes' default NodePort
// range, 30000-32767. A cluster can change the range (the API server's
// --service-node-port-range).
//
// Keywords: service, nodePort, range, port, validate
//
// Example:
//
//	{{ isNodePortInRange 31080 }}  → true
//	{{ isNodePortInRange 8080 }}  → false
func IsNodePortInRange(port int) bool {
	return port >= nodePortMin && port <= nodePortMax
}
