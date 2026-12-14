package kube

import (
	"fmt"
	"sort"
	"strings"
	"text/template"
)

// securityFuncs — Security
//
// Domain: security
//
// Check a workload against the Pod Security Standards Kubernetes defines
// (privileged, baseline, restricted), and read the settings they look at:
// privileged containers, added capabilities, host namespaces, hostPath
// volumes, running as root. A container's securityContext overrides its pod's;
// init and ephemeral containers are checked too.
func securityFuncs() template.FuncMap {
	return template.FuncMap{
		"podSecurityLevel":      PodSecurityLevel,
		"podSecurityViolations": PodSecurityViolations,
		"mayRunAsRoot":          MayRunAsRoot,
		"isPrivileged":          IsPrivileged,
		"addedCapabilities":     AddedCapabilities,
		"usesHostNamespaces":    UsesHostNamespaces,
		"hostPathVolumes":       HostPathVolumes,
		"namespacePodSecurity":  NamespacePodSecurity,
	}
}

// Pod Security Standards levels.
const (
	levelPrivileged = "privileged"
	levelBaseline   = "baseline"
	levelRestricted = "restricted"
)

// baselineCapabilities are the capabilities baseline allows a container to add.
var baselineCapabilities = map[string]bool{
	"AUDIT_WRITE": true, "CHOWN": true, "DAC_OVERRIDE": true, "FOWNER": true, "FSETID": true, "KILL": true,
	"MKNOD": true, "NET_BIND_SERVICE": true, "SETFCAP": true, "SETGID": true, "SETPCAP": true, "SETUID": true,
	"SYS_CHROOT": true,
}

// safeSysctls are the sysctls baseline allows.
var safeSysctls = map[string]bool{
	"kernel.shm_rmid_forced": true, "net.ipv4.ip_local_port_range": true, "net.ipv4.ip_unprivileged_port_start": true,
	"net.ipv4.tcp_syncookies": true, "net.ipv4.ping_group_range": true, "net.ipv4.ip_local_reserved_ports": true,
	"net.ipv4.tcp_keepalive_time": true, "net.ipv4.tcp_fin_timeout": true, "net.ipv4.tcp_keepalive_intvl": true,
	"net.ipv4.tcp_keepalive_probes": true,
}

// baselineSELinuxTypes are the SELinux types baseline allows ("" is unset).
var baselineSELinuxTypes = map[string]bool{
	"": true, "container_t": true, "container_init_t": true, "container_kvm_t": true, "container_engine_t": true,
}

// restrictedVolumes are the volume types restricted allows.
var restrictedVolumes = []string{"configMap", "csi", "downwardAPI", "emptyDir", "ephemeral", "persistentVolumeClaim", "projected", "secret"}

// PodSecurityLevel returns the strictest Pod Security Standards level the
// workload meets: "restricted", "baseline" or "privileged".
//
// Keywords: security, pod security, psa, pss, baseline, restricted, privileged, admission, policy
//
// Example:
//
//	{{ podSecurityLevel .api }}  → "baseline"
//	{{ podSecurityLevel .debug }}  → "privileged"
func PodSecurityLevel(obj interface{}) string {
	if len(podSecurityViolations(obj, levelRestricted)) == 0 {
		return levelRestricted
	}
	if len(podSecurityViolations(obj, levelBaseline)) == 0 {
		return levelBaseline
	}
	return levelPrivileged
}

// PodSecurityViolations returns what keeps a workload from a Pod Security
// Standards level ("baseline" or "restricted"; restricted includes baseline),
// one entry per finding, naming the container when it is about one. Empty when
// the workload meets the level; an error for an unknown level.
//
// Keywords: security, pod security, psa, pss, baseline, restricted, violations, admission, policy
//
// Example:
//
//	{{ podSecurityViolations .debug "baseline" }}  → [hostNetwork volume root: hostPath container shell: privileged container shell: capability NET_ADMIN container shell: capability SYS_TIME]
func PodSecurityViolations(obj interface{}, level string) ([]string, error) {
	switch level {
	case levelBaseline, levelRestricted:
		return podSecurityViolations(obj, level), nil
	case levelPrivileged:
		return []string{}, nil
	}
	return nil, fmt.Errorf("pod security level %q: want baseline or restricted", level)
}

// securityContainers returns every container the standards check: init
// (native sidecars included), app and ephemeral containers.
func securityContainers(spec map[string]interface{}) []map[string]interface{} {
	out := append(objectList(spec["initContainers"]), objectList(spec["containers"])...)
	return append(out, objectList(spec["ephemeralContainers"])...)
}

// podSecurityViolations checks the spec against a level.
func podSecurityViolations(obj interface{}, level string) []string {
	out := []string{}
	spec := podSpec(obj)
	if spec == nil {
		return out
	}
	podSC, _ := spec["securityContext"].(map[string]interface{})
	add := func(c map[string]interface{}, msg string) {
		if c != nil {
			name, _ := c["name"].(string)
			msg = "container " + name + ": " + msg
		}
		out = append(out, msg)
	}

	// Baseline: the pod.
	for _, ns := range []string{"hostNetwork", "hostPID", "hostIPC"} {
		if b, _ := spec[ns].(bool); b {
			add(nil, ns)
		}
	}
	if b, _ := nested(podSC, "windowsOptions", "hostProcess").(bool); b {
		add(nil, "hostProcess")
	}
	for _, v := range objectList(spec["volumes"]) {
		if v["hostPath"] != nil {
			add(nil, fmt.Sprintf("volume %s: hostPath", v["name"]))
		}
	}
	for _, s := range objectList(nested(podSC, "sysctls")) {
		if name, _ := s["name"].(string); !safeSysctls[name] {
			add(nil, "sysctl "+name)
		}
	}
	if msg := seccompBaseline(podSC); msg != "" {
		add(nil, msg)
	}
	if msg := seLinuxBaseline(podSC); msg != "" {
		add(nil, msg)
	}
	if t := nestedString(podSC, "appArmorProfile", "type"); t == "Unconfined" {
		add(nil, "appArmor Unconfined")
	}

	// Baseline: each container.
	containers := securityContainers(spec)
	for _, c := range containers {
		sc, _ := c["securityContext"].(map[string]interface{})
		if b, _ := sc["privileged"].(bool); b {
			add(c, "privileged")
		}
		if b, _ := nested(sc, "windowsOptions", "hostProcess").(bool); b {
			add(c, "hostProcess")
		}
		for _, capName := range capabilityList(sc, "add") {
			if !baselineCapabilities[capName] {
				add(c, "capability "+capName)
			}
		}
		for _, p := range objectList(c["ports"]) {
			if toInt64(p["hostPort"]) != 0 {
				add(c, fmt.Sprintf("hostPort %d", toInt64(p["hostPort"])))
			}
		}
		if pm, _ := sc["procMount"].(string); pm != "" && pm != "Default" {
			add(c, "procMount "+pm)
		}
		if msg := seccompBaseline(sc); msg != "" {
			add(c, msg)
		}
		if msg := seLinuxBaseline(sc); msg != "" {
			add(c, msg)
		}
		if t := nestedString(sc, "appArmorProfile", "type"); t == "Unconfined" {
			add(c, "appArmor Unconfined")
		}
	}
	for key, val := range Annotations(obj) {
		if strings.HasPrefix(key, "container.apparmor.security.beta.kubernetes.io/") && val == "unconfined" {
			add(nil, "appArmor unconfined ("+key+")")
		}
	}
	if level == levelBaseline {
		return out
	}

	// Restricted.
	for _, v := range objectList(spec["volumes"]) {
		if t := volumeType(v); t != "" && t != "hostPath" && !contains(restrictedVolumes, t) {
			add(nil, fmt.Sprintf("volume %s: %s", v["name"], t))
		}
	}
	podNonRoot, _ := podSC["runAsNonRoot"].(bool)
	podUser, podUserSet := podSC["runAsUser"]
	if podUserSet && toInt64(podUser) == 0 {
		add(nil, "runAsUser 0")
	}
	podSeccomp := nestedString(podSC, "seccompProfile", "type")
	for _, c := range containers {
		sc, _ := c["securityContext"].(map[string]interface{})
		if ape, ok := sc["allowPrivilegeEscalation"].(bool); !ok || ape {
			add(c, "allowPrivilegeEscalation not false")
		}
		nonRoot, set := sc["runAsNonRoot"].(bool)
		if !set {
			nonRoot = podNonRoot
		}
		if !nonRoot {
			add(c, "runAsNonRoot not true")
		}
		if u, ok := sc["runAsUser"]; ok && toInt64(u) == 0 {
			add(c, "runAsUser 0")
		}
		seccomp := nestedString(sc, "seccompProfile", "type")
		if seccomp == "" {
			seccomp = podSeccomp
		}
		if seccomp != "RuntimeDefault" && seccomp != "Localhost" {
			add(c, "seccompProfile not RuntimeDefault or Localhost")
		}
		if !contains(capabilityList(sc, "drop"), "ALL") {
			add(c, "capabilities don't drop ALL")
		}
		for _, capName := range capabilityList(sc, "add") {
			if capName != "NET_BIND_SERVICE" && baselineCapabilities[capName] {
				add(c, "capability "+capName)
			}
		}
	}
	return out
}

// seccompBaseline is the baseline finding for a securityContext's seccomp
// profile, "" when it passes.
func seccompBaseline(sc map[string]interface{}) string {
	if t := nestedString(sc, "seccompProfile", "type"); t == "Unconfined" {
		return "seccompProfile Unconfined"
	}
	return ""
}

// seLinuxBaseline is the baseline finding for a securityContext's SELinux
// options, "" when they pass.
func seLinuxBaseline(sc map[string]interface{}) string {
	opts, _ := sc["seLinuxOptions"].(map[string]interface{})
	if opts == nil {
		return ""
	}
	if t, _ := opts["type"].(string); !baselineSELinuxTypes[t] {
		return "seLinux type " + t
	}
	if u, _ := opts["user"].(string); u != "" {
		return "seLinux user " + u
	}
	if r, _ := opts["role"].(string); r != "" {
		return "seLinux role " + r
	}
	return ""
}

// capabilityList returns securityContext.capabilities.<field> (add or drop),
// upper-cased without a CAP_ prefix.
func capabilityList(sc map[string]interface{}, field string) []string {
	list, _ := nested(sc, "capabilities", field).([]interface{})
	out := make([]string, 0, len(list))
	for _, v := range list {
		s, _ := v.(string)
		out = append(out, strings.TrimPrefix(strings.ToUpper(s), "CAP_"))
	}
	return out
}

// volumeType returns the source a volume uses (hostPath, configMap, …).
func volumeType(v map[string]interface{}) string {
	keys := make([]string, 0, len(v))
	for k := range v {
		if k != "name" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return ""
	}
	return keys[0]
}

// contains reports whether list has s.
func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// MayRunAsRoot reports whether any container may run as root: its effective
// runAsUser is 0, or nothing sets runAsNonRoot or a non-zero runAsUser, so the
// image's USER decides. The container's securityContext overrides the pod's.
//
// Keywords: security, root, runAsNonRoot, runAsUser, user, uid, admission
//
// Example:
//
//	{{ mayRunAsRoot .api }}  → false
//	{{ mayRunAsRoot .debug }}  → true
func MayRunAsRoot(obj interface{}) bool {
	spec := podSpec(obj)
	if spec == nil {
		return false
	}
	podSC, _ := spec["securityContext"].(map[string]interface{})
	for _, c := range securityContainers(spec) {
		sc, _ := c["securityContext"].(map[string]interface{})
		user, userSet := sc["runAsUser"]
		if !userSet {
			user, userSet = podSC["runAsUser"]
		}
		if userSet && toInt64(user) == 0 {
			return true
		}
		nonRoot, set := sc["runAsNonRoot"].(bool)
		if !set {
			nonRoot, _ = podSC["runAsNonRoot"].(bool)
		}
		if !nonRoot && !userSet {
			return true
		}
	}
	return false
}

// IsPrivileged reports whether any container runs privileged.
//
// Keywords: security, privileged, container, host, admission
//
// Example:
//
//	{{ isPrivileged .debug }}  → true
func IsPrivileged(obj interface{}) bool {
	spec := podSpec(obj)
	for _, c := range securityContainers(spec) {
		if b, _ := nested(c, "securityContext", "privileged").(bool); b {
			return true
		}
	}
	return false
}

// AddedCapabilities returns the Linux capabilities the containers add, sorted,
// without duplicates or the CAP_ prefix.
//
// Keywords: security, capabilities, add, linux, NET_ADMIN, SYS_ADMIN
//
// Example:
//
//	{{ addedCapabilities .debug }}  → [NET_ADMIN SYS_TIME]
func AddedCapabilities(obj interface{}) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, c := range securityContainers(podSpec(obj)) {
		sc, _ := c["securityContext"].(map[string]interface{})
		for _, capName := range capabilityList(sc, "add") {
			if !seen[capName] {
				seen[capName] = true
				out = append(out, capName)
			}
		}
	}
	sort.Strings(out)
	return out
}

// UsesHostNamespaces reports whether the pod shares the node's network, PID
// or IPC namespace (hostNetwork, hostPID, hostIPC).
//
// Keywords: security, host, hostNetwork, hostPID, hostIPC, namespaces
//
// Example:
//
//	{{ usesHostNamespaces .debug }}  → true
func UsesHostNamespaces(obj interface{}) bool {
	spec := podSpec(obj)
	for _, ns := range []string{"hostNetwork", "hostPID", "hostIPC"} {
		if b, _ := spec[ns].(bool); b {
			return true
		}
	}
	return false
}

// HostPathVolumes returns the node paths the pod mounts through hostPath
// volumes.
//
// Keywords: security, hostPath, volumes, node, filesystem
//
// Example:
//
//	{{ hostPathVolumes .debug }}  → [/]
func HostPathVolumes(obj interface{}) []string {
	out := []string{}
	for _, v := range objectList(podSpec(obj)["volumes"]) {
		if p := nestedString(v, "hostPath", "path"); v["hostPath"] != nil {
			out = append(out, p)
		}
	}
	return out
}

// NamespacePodSecurity returns the Pod Security level a namespace sets for a
// mode: "enforce" (the default), "audit" or "warn", from its
// pod-security.kubernetes.io/<mode> label. "" when unset: the cluster's
// default applies, privileged unless the admission configuration says
// otherwise.
//
// Keywords: security, namespace, pod security, enforce, audit, warn, labels
//
// Example:
//
//	{{ namespacePodSecurity .ns }}  → "baseline"
//	{{ namespacePodSecurity .ns "warn" }}  → "restricted"
func NamespacePodSecurity(ns interface{}, mode ...string) string {
	m := "enforce"
	if len(mode) > 0 && mode[0] != "" {
		m = mode[0]
	}
	v, _ := Labels(ns)["pod-security.kubernetes.io/"+m].(string)
	return v
}
