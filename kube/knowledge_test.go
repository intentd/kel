package kube

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mm = map[string]interface{}
type ll = []interface{}

// podWith returns a Pod with the given spec.
func podWith(spec mm) mm { return mm{"kind": "Pod", "spec": spec} }

func TestPodSecurityRestricted(t *testing.T) {
	restricted := podWith(mm{
		"securityContext": mm{"runAsNonRoot": true, "seccompProfile": mm{"type": "RuntimeDefault"}},
		"volumes":         ll{mm{"name": "cfg", "configMap": mm{"name": "c"}}},
		"containers": ll{mm{"name": "app", "securityContext": mm{
			"allowPrivilegeEscalation": false,
			"capabilities":             mm{"drop": ll{"ALL"}, "add": ll{"NET_BIND_SERVICE"}},
		}}},
	})
	assert.Equal(t, "restricted", PodSecurityLevel(restricted))
	v, err := PodSecurityViolations(restricted, "restricted")
	require.NoError(t, err)
	assert.Empty(t, v)

	// A container's securityContext overrides the pod's.
	c := restricted["spec"].(mm)["containers"].(ll)[0].(mm)
	c["securityContext"].(mm)["runAsNonRoot"] = false
	assert.Equal(t, "baseline", PodSecurityLevel(restricted))

	// Init containers are checked too.
	initPriv := podWith(mm{"initContainers": ll{mm{"name": "setup", "securityContext": mm{"privileged": true}}}, "containers": ll{mm{"name": "app"}}})
	assert.Equal(t, "privileged", PodSecurityLevel(initPriv))

	_, err = PodSecurityViolations(restricted, "strict")
	assert.Error(t, err)
}

func TestPodSecurityBaselineFindings(t *testing.T) {
	p := podWith(mm{
		"securityContext": mm{"sysctls": ll{mm{"name": "kernel.msgmax"}, mm{"name": "net.ipv4.tcp_syncookies"}}},
		"containers": ll{mm{"name": "app",
			"ports":           ll{mm{"containerPort": 80, "hostPort": 80}},
			"securityContext": mm{"seccompProfile": mm{"type": "Unconfined"}, "capabilities": mm{"add": ll{"cap_chown"}}},
		}},
	})
	v, _ := PodSecurityViolations(p, "baseline")
	assert.Equal(t, []string{"sysctl kernel.msgmax", "container app: hostPort 80", "container app: seccompProfile Unconfined"}, v)
}

func TestMayRunAsRoot(t *testing.T) {
	assert.True(t, MayRunAsRoot(podWith(mm{"containers": ll{mm{"name": "a"}}})), "nothing set: the image decides")
	assert.False(t, MayRunAsRoot(podWith(mm{"containers": ll{mm{"name": "a", "securityContext": mm{"runAsUser": 1000}}}})))
	assert.True(t, MayRunAsRoot(podWith(mm{"securityContext": mm{"runAsNonRoot": true}, "containers": ll{mm{"name": "a", "securityContext": mm{"runAsUser": 0}}}})))
}

func TestSelectorExpressions(t *testing.T) {
	obj := mm{"metadata": mm{"labels": mm{"app": "api", "tier": "backend"}}}
	sel := func(op string, values ...interface{}) mm {
		return mm{"matchExpressions": ll{mm{"key": "tier", "operator": op, "values": ll(values)}}}
	}
	assert.True(t, SelectorMatches(sel("In", "backend", "web"), obj))
	assert.False(t, SelectorMatches(sel("NotIn", "backend"), obj))
	assert.True(t, SelectorMatches(sel("Exists"), obj))
	assert.False(t, SelectorMatches(sel("DoesNotExist"), obj))
	assert.True(t, SelectorMatches(mm{"matchExpressions": ll{mm{"key": "zone", "operator": "NotIn", "values": ll{"a"}}}}, obj), "NotIn passes when the label is absent")
	assert.True(t, SelectorMatches(mm{}, obj), "an empty selector selects everything")
	assert.False(t, SelectorMatches(nil, obj), "a missing selector selects nothing")
	assert.True(t, SelectorMatches(mm{"app": "api"}, obj), "a plain map, as a Service's selector")
}

func TestTolerations(t *testing.T) {
	node := mm{"spec": mm{"taints": ll{
		mm{"key": "dedicated", "value": "gpu", "effect": "NoSchedule"},
		mm{"key": "soft", "effect": "PreferNoSchedule"},
	}}}
	tol := func(t ...interface{}) mm { return podWith(mm{"tolerations": ll(t)}) }
	assert.True(t, Tolerates(tol(mm{"operator": "Exists"}), node), "Exists with no key tolerates everything")
	assert.True(t, Tolerates(tol(mm{"key": "dedicated", "operator": "Exists"}), node))
	assert.False(t, Tolerates(tol(mm{"key": "dedicated", "value": "cpu"}), node))
	assert.False(t, Tolerates(tol(mm{"key": "dedicated", "value": "gpu", "effect": "NoExecute"}), node))
	assert.True(t, Tolerates(tol(mm{"key": "dedicated", "value": "gpu"}), node), "no effect matches every effect; PreferNoSchedule only steers")
}

func TestMatchesNodeAffinity(t *testing.T) {
	node := mm{"metadata": mm{"name": "n1", "labels": mm{"gpu-count": "4", "zone": "a"}}}
	pod := func(terms ...interface{}) mm {
		return podWith(mm{"affinity": mm{"nodeAffinity": mm{"requiredDuringSchedulingIgnoredDuringExecution": mm{"nodeSelectorTerms": ll(terms)}}}})
	}
	gt := mm{"matchExpressions": ll{mm{"key": "gpu-count", "operator": "Gt", "values": ll{"2"}}}}
	zoneB := mm{"matchExpressions": ll{mm{"key": "zone", "operator": "In", "values": ll{"b"}}}}
	byName := mm{"matchFields": ll{mm{"key": "metadata.name", "operator": "In", "values": ll{"n1"}}}}
	assert.True(t, MatchesNode(pod(gt), node))
	assert.False(t, MatchesNode(pod(zoneB), node))
	assert.True(t, MatchesNode(pod(zoneB, byName), node), "terms are ORed")
	assert.True(t, MatchesNode(podWith(mm{}), node))
}

func TestRolloutFenceposts(t *testing.T) {
	dep := func(replicas int, strategy mm) mm {
		return mm{"kind": "Deployment", "spec": mm{"replicas": replicas, "strategy": strategy}}
	}
	one := dep(1, mm{})
	assert.Equal(t, 0, RolloutMaxUnavailable(one), "25% of 1 rounds down")
	assert.Equal(t, 1, RolloutMaxSurge(one), "25% of 1 rounds up")
	assert.False(t, RolloutCausesDowntime(one))

	zero := dep(4, mm{"rollingUpdate": mm{"maxUnavailable": 0, "maxSurge": "0%"}})
	assert.Equal(t, 1, RolloutMaxUnavailable(zero), "both 0: the controller uses 1")

	assert.True(t, RolloutCausesDowntime(dep(3, mm{"type": "Recreate"})))
	assert.True(t, RolloutCausesDowntime(dep(1, mm{"rollingUpdate": mm{"maxSurge": 0}})))

	ds := mm{"kind": "DaemonSet", "spec": mm{}, "status": mm{"desiredNumberScheduled": 10}}
	assert.Equal(t, 1, RolloutMaxUnavailable(ds))
	assert.Equal(t, 0, RolloutMaxSurge(ds))
	sts := mm{"kind": "StatefulSet", "spec": mm{"replicas": 1, "updateStrategy": mm{"type": "OnDelete"}}}
	assert.False(t, RolloutCausesDowntime(sts))
}

func TestPDBBlocksDrain(t *testing.T) {
	pdb := func(spec mm, expected int) mm { return mm{"spec": spec, "status": mm{"expectedPods": expected}} }
	assert.True(t, PDBBlocksDrain(pdb(mm{"maxUnavailable": "0%"}, 3)))
	assert.False(t, PDBBlocksDrain(pdb(mm{"maxUnavailable": 1}, 3)))
	assert.True(t, PDBBlocksDrain(pdb(mm{"minAvailable": "60%"}, 1)), "60% of one pod rounds up to one")
	assert.False(t, PDBBlocksDrain(pdb(mm{"minAvailable": "50%"}, 4)))
	assert.False(t, PDBBlocksDrain(pdb(mm{"minAvailable": 2}, 0)), "no status yet")
}

func TestNetworkPolicyEmptyRules(t *testing.T) {
	allowAll := mm{"spec": mm{"podSelector": mm{}, "ingress": ll{mm{}}}}
	denyIngress := mm{"spec": mm{"podSelector": mm{}}}
	egressOnly := mm{"spec": mm{"podSelector": mm{}, "egress": ll{mm{"to": ll{}}}}}
	ok, err := IsDefaultDeny(allowAll)
	require.NoError(t, err)
	assert.False(t, ok, "[{}] allows all")
	ok, _ = IsDefaultDeny(denyIngress)
	assert.True(t, ok, "no policyTypes, no rules: Ingress is denied")
	assert.Equal(t, []string{"Ingress", "Egress"}, NetworkPolicyTypes(egressOnly), "egress rules alone still isolate ingress")
	ok, _ = IsDefaultDeny(egressOnly, "Ingress")
	assert.True(t, ok)
	_, err = IsDefaultDeny(denyIngress, "Sideways")
	assert.Error(t, err)
}

func TestQOSClass(t *testing.T) {
	c := func(requests, limits mm) mm {
		return mm{"name": "c", "resources": mm{"requests": requests, "limits": limits}}
	}
	full := mm{"cpu": "1", "memory": "1Gi"}
	assert.Equal(t, "BestEffort", QOSClass(podWith(mm{"containers": ll{mm{"name": "c"}}})))
	assert.Equal(t, "Guaranteed", QOSClass(podWith(mm{"containers": ll{c(mm{"cpu": "1000m", "memory": "1Gi"}, full)}})), "1 and 1000m are equal")
	assert.Equal(t, "Burstable", QOSClass(podWith(mm{"initContainers": ll{mm{"name": "i"}}, "containers": ll{c(nil, full)}})), "init containers count")
}

func TestGatewayUnreportedParent(t *testing.T) {
	route := mm{"spec": mm{"parentRefs": ll{mm{"name": "gw", "namespace": "infra"}}}}
	assert.False(t, RouteAccepted(route))
	assert.Equal(t, []string{"infra/gw"}, RouteParentsNotAccepted(route))
	route["status"] = mm{"parents": ll{mm{"parentRef": mm{"name": "gw", "namespace": "infra"}, "conditions": ll{
		mm{"type": "Accepted", "status": "True"}, mm{"type": "ResolvedRefs", "status": "False"},
	}}}}
	assert.False(t, RouteAccepted(route), "accepted but a backend doesn't resolve")
}

func TestIngressWildcardTLS(t *testing.T) {
	ing := mm{"spec": mm{
		"rules": ll{mm{"host": "www.example.com"}, mm{"host": "a.b.example.com"}},
		"tls":   ll{mm{"hosts": ll{"*.example.com"}}},
	}}
	assert.Equal(t, []string{"a.b.example.com"}, IngressHostsWithoutTLS(ing))
}

func TestServiceTargetPort(t *testing.T) {
	svc := mm{"spec": mm{"ports": ll{mm{"name": "web", "port": 80}, mm{"name": "named", "port": 81, "targetPort": "missing"}}}}
	assert.Equal(t, 80, ServiceTargetPort(svc, podWith(mm{})), "targetPort unset: port")
	assert.Equal(t, 0, ServiceTargetPort(svc, podWith(mm{}), "named"), "a name no container port has")
	assert.Equal(t, 0, ServicePort(svc, "nope"))
	lb := mm{"spec": mm{"type": "LoadBalancer", "allocateLoadBalancerNodePorts": false}}
	assert.False(t, HasNodePorts(lb))
	assert.False(t, ServiceHasSelector(mm{"spec": mm{"type": "ExternalName", "selector": mm{"a": "b"}}}))
}

func TestTLSSecretNotAfterErrors(t *testing.T) {
	got, err := TLSSecretNotAfter(mm{"data": mm{}})
	assert.NoError(t, err)
	assert.Empty(t, got)
	_, err = TLSSecretNotAfter(mm{"data": mm{"tls.crt": "bm90IGEgY2VydA=="}})
	assert.Error(t, err)
}

func TestCronJobMissed(t *testing.T) {
	now := time.Date(2026, 5, 19, 15, 30, 0, 0, time.UTC)
	cj := mm{"spec": mm{"schedule": "0 * * * *"}, "status": mm{"lastScheduleTime": "2026-05-19T10:00:00Z"}}
	n, err := cronJobMissed(cj, now)
	require.NoError(t, err)
	assert.Equal(t, 5, n, "11:00 to 15:00")
	cj["spec"].(mm)["startingDeadlineSeconds"] = 3600
	n, _ = cronJobMissed(cj, now)
	assert.Equal(t, 1, n, "only 15:00 is within the deadline")
	old := mm{"spec": mm{"schedule": "* * * * *"}, "status": mm{"lastScheduleTime": "2026-05-01T00:00:00Z"}}
	n, _ = cronJobMissed(old, now)
	assert.Equal(t, 101, n, "counting stops past 100")
}

func TestReferencesAcrossContainers(t *testing.T) {
	p := podWith(mm{
		"volumes":        ll{mm{"name": "p", "projected": mm{"sources": ll{mm{"secret": mm{"name": "s1"}}, mm{"configMap": mm{"name": "c1"}}}}}},
		"initContainers": ll{mm{"name": "i", "envFrom": ll{mm{"secretRef": mm{"name": "s2"}}}}},
		"containers":     ll{mm{"name": "a", "env": ll{mm{"name": "X", "valueFrom": mm{"secretKeyRef": mm{"name": "s1"}}}}}},
	})
	assert.Equal(t, []string{"s1", "s2"}, ReferencedSecrets(p))
	assert.Equal(t, []string{"c1"}, ReferencedConfigMaps(p))
}
