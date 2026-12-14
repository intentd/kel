package kube

import (
	"strings"
	"text/template"
)

// imageFuncs — Image
//
// Domain: image
//
// Take container image references apart (registry, repository, tag, digest)
// and check a workload's images: every container's image, the ones not pinned
// to a tag or digest, the ones outside a registry. The workload functions see
// init containers and native sidecars too; see withoutInitContainers.
func imageFuncs() template.FuncMap {
	return template.FuncMap{
		"imageTag":              ImageTag,
		"imageDigest":           ImageDigest,
		"imageRegistry":         ImageRegistry,
		"imageRepository":       ImageRepository,
		"imagePinned":           ImagePinned,
		"effectivePullPolicy":   EffectivePullPolicy,
		"containerImages":       ContainerImages,
		"unpinnedImages":        UnpinnedImages,
		"imagesOutsideRegistry": ImagesOutsideRegistry,
	}
}

// imageRef is an image reference taken apart.
type imageRef struct {
	registry   string // "docker.io" when the reference names none
	repository string // without registry, tag and digest; "library/" added for Docker Hub's official images
	tag        string
	digest     string
}

// dockerHub is the registry a reference without one is pulled from.
const dockerHub = "docker.io"

// parseImage takes ref apart the way a container runtime reads it. The first
// path component is the registry when it has a dot or a port, or is
// localhost; a colon after the last slash starts the tag; @ starts the digest.
func parseImage(ref string) imageRef {
	var r imageRef
	name := ref
	if i := strings.Index(name, "@"); i >= 0 {
		name, r.digest = name[:i], name[i+1:]
	}
	if i := strings.LastIndex(name, ":"); i > strings.LastIndex(name, "/") {
		name, r.tag = name[:i], name[i+1:]
	}
	first, rest, found := strings.Cut(name, "/")
	if found && (strings.ContainsAny(first, ".:") || first == "localhost") {
		r.registry, r.repository = first, rest
	} else {
		r.registry, r.repository = dockerHub, name
	}
	if r.registry == dockerHub && r.repository != "" && !strings.Contains(r.repository, "/") {
		r.repository = "library/" + r.repository
	}
	return r
}

// ImageTag returns an image reference's tag; "" when it has none. A
// registry's port is not a tag.
//
// Keywords: image, tag, version, reference, container
//
// Example:
//
//	{{ imageTag "registry.local:5000/team/app:1.4" }}  → "1.4"
//	{{ imageTag "registry.local:5000/team/app" }}  → ""
func ImageTag(ref string) string {
	return parseImage(ref).tag
}

// ImageDigest returns an image reference's digest; "" when it has none.
//
// Keywords: image, digest, sha256, pinned, reference
//
// Example:
//
//	{{ imageDigest "nginx@sha256:0f2f4ddb" }}  → "sha256:0f2f4ddb"
func ImageDigest(ref string) string {
	return parseImage(ref).digest
}

// ImageRegistry returns the registry an image is pulled from: "docker.io" when
// the reference names none.
//
// Keywords: image, registry, host, reference, docker
//
// Example:
//
//	{{ imageRegistry "us-docker.pkg.dev/acme/release/api:1.0" }}  → "us-docker.pkg.dev"
//	{{ imageRegistry "nginx:1.25" }}  → "docker.io"
func ImageRegistry(ref string) string {
	if ref == "" {
		return ""
	}
	return parseImage(ref).registry
}

// ImageRepository returns an image's repository: the path without registry,
// tag or digest. Docker Hub's official images get "library/", as the registry
// names them.
//
// Keywords: image, repository, path, name, reference
//
// Example:
//
//	{{ imageRepository "us-docker.pkg.dev/acme/release/api:1.0" }}  → "acme/release/api"
//	{{ imageRepository "nginx:1.25" }}  → "library/nginx"
func ImageRepository(ref string) string {
	return parseImage(ref).repository
}

// ImagePinned reports whether an image reference pins what is pulled: it has
// a digest, or a tag other than latest.
//
// Keywords: image, pinned, tag, digest, latest, immutable
//
// Example:
//
//	{{ imagePinned "nginx:latest" }}  → false
//	{{ imagePinned "nginx@sha256:0f2f4ddb" }}  → true
func ImagePinned(ref string) bool {
	r := parseImage(ref)
	return r.digest != "" || (r.tag != "" && r.tag != "latest")
}

// ContainerImages returns every container's image, init containers and native
// sidecars first, in the order they start.
//
// Keywords: container, images, init, sidecar, workload
//
// Example:
//
//	{{ containerImages .deployment }}  → [nginx:1.25 envoyproxy/envoy:v1.30]
func ContainerImages(obj interface{}) []string {
	out := []string{}
	for _, c := range allContainers(obj) {
		img, _ := c["image"].(string)
		out = append(out, img)
	}
	return out
}

// UnpinnedImages returns the images not pinned to a digest or to a tag other
// than latest (see imagePinned), init containers and native sidecars included.
// Empty when every image is pinned.
//
// Keywords: image, pinned, latest, tag, digest, admission, policy
//
// Example:
//
//	{{ unpinnedImages .api }}  → [myorg/migrate docker.io/library/redis:latest]
func UnpinnedImages(obj interface{}) []string {
	out := []string{}
	for _, img := range ContainerImages(obj) {
		if !ImagePinned(img) {
			out = append(out, img)
		}
	}
	return out
}

// ImagesOutsideRegistry returns the images not under prefix: a registry, or a
// registry and path. The prefix matches whole path components, so
// "registry.io/team" does not admit "registry.io/team2/app". Init containers
// and native sidecars are included. Empty when every image is under prefix.
//
// Keywords: image, registry, allowed, trusted, prefix, admission, policy
//
// Example:
//
//	{{ imagesOutsideRegistry .api "us-docker.pkg.dev/acme/release" }}  → [myorg/migrate fluent/fluent-bit:3.1 docker.io/library/redis:latest]
func ImagesOutsideRegistry(obj interface{}, prefix string) []string {
	p := strings.TrimSuffix(prefix, "/") + "/"
	out := []string{}
	for _, img := range ContainerImages(obj) {
		if !strings.HasPrefix(img, p) {
			out = append(out, img)
		}
	}
	return out
}

// EffectivePullPolicy returns the pull policy a container gets: the one given,
// or the default Kubernetes sets when it is empty, "Always" for an image
// tagged latest or not tagged at all and "IfNotPresent" otherwise. A digest
// counts as a tag.
//
// Keywords: image, pull, policy, imagePullPolicy, Always, IfNotPresent, default
//
// Example:
//
//	{{ effectivePullPolicy "nginx" }}  → "Always"
//	{{ effectivePullPolicy "nginx:1.25" }}  → "IfNotPresent"
//	{{ effectivePullPolicy "nginx:1.25" "Always" }}  → "Always"
func EffectivePullPolicy(image string, policy ...string) string {
	if len(policy) > 0 && policy[0] != "" {
		return policy[0]
	}
	r := parseImage(image)
	if r.digest == "" && (r.tag == "" || r.tag == "latest") {
		return "Always"
	}
	return "IfNotPresent"
}
