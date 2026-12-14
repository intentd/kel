package kube

import (
	"testing"

	"github.com/stretchr/testify/assert"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

// podSpecOf builds a pod spec with one init container, one native sidecar and
// one app container.
func podSpecOf() map[string]interface{} {
	return map[string]interface{}{
		"initContainers": []interface{}{
			map[string]interface{}{"name": "migrate", "image": "myorg/migrate:1.0"},
			map[string]interface{}{"name": "proxy", "image": "envoy:v1.30", "restartPolicy": "Always"},
		},
		"containers": []interface{}{
			map[string]interface{}{"name": "app", "image": "registry.io/team/app:2.0"},
		},
	}
}

// TestWorkloadKinds checks every container function finds the pod spec of
// each workload shape: a Pod, a PodTemplate, a CronJob and a Deployment.
func TestWorkloadKinds(t *testing.T) {
	all := []string{"myorg/migrate:1.0", "envoy:v1.30", "registry.io/team/app:2.0"}
	kinds := map[string]map[string]interface{}{
		"Pod":         {"kind": "Pod", "spec": podSpecOf()},
		"PodTemplate": {"kind": "PodTemplate", "template": map[string]interface{}{"spec": podSpecOf()}},
		"CronJob": {"kind": "CronJob", "spec": map[string]interface{}{
			"jobTemplate": map[string]interface{}{"spec": map[string]interface{}{
				"template": map[string]interface{}{"spec": podSpecOf()},
			}},
		}},
		"Deployment": {"kind": "Deployment", "spec": map[string]interface{}{
			"template": map[string]interface{}{"spec": podSpecOf()},
		}},
	}
	for kind, obj := range kinds {
		t.Run(kind, func(t *testing.T) {
			assert.Equal(t, all, ContainerImages(obj))
			assert.Equal(t, 3, ContainerCount(obj))
			assert.Equal(t, "registry.io/team/app:2.0", ContainerImage(obj))
			assert.Equal(t, []string{"envoy:v1.30", "registry.io/team/app:2.0"}, ContainerImages(WithoutInitContainers(obj)))
			assert.Equal(t, []string{"registry.io/team/app:2.0"}, ContainerImages(WithoutInitAndSidecars(obj)))
			assert.Equal(t, []string{"myorg/migrate:1.0", "envoy:v1.30"}, ImagesOutsideRegistry(obj, "registry.io/team"))
		})
	}
}

// TestWorkloadTyped checks typed objects: a Pod and a CronJob.
func TestWorkloadTyped(t *testing.T) {
	spec := corev1.PodSpec{
		InitContainers: []corev1.Container{{Name: "migrate", Image: "myorg/migrate"}},
		Containers: []corev1.Container{{
			Name:  "app",
			Image: "registry.io/team/app:2.0",
			Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("100m"), corev1.ResourceMemory: resource.MustParse("64Mi")},
				Limits:   corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("1"), corev1.ResourceMemory: resource.MustParse("128Mi")},
			},
		}},
	}
	pod := &corev1.Pod{Spec: spec}
	cron := &batchv1.CronJob{Spec: batchv1.CronJobSpec{JobTemplate: batchv1.JobTemplateSpec{
		Spec: batchv1.JobSpec{Template: corev1.PodTemplateSpec{Spec: spec}},
	}}}
	for name, obj := range map[string]interface{}{"Pod": pod, "CronJob": cron} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, []string{"myorg/migrate"}, UnpinnedImages(obj))
			assert.False(t, HasRequestAndLimit(obj))
			assert.Equal(t, []string{"migrate"}, ContainersWithoutRequestAndLimit(obj))
			assert.True(t, HasRequestAndLimit(WithoutInitContainers(obj)))
		})
	}
}

// TestWithoutInitContainersLeavesInput checks the filters copy: the object
// passed in keeps its init containers.
func TestWithoutInitContainersLeavesInput(t *testing.T) {
	obj := map[string]interface{}{"spec": map[string]interface{}{"template": map[string]interface{}{"spec": podSpecOf()}}}
	_ = WithoutInitAndSidecars(obj)
	_ = WithoutInitContainers(obj)
	assert.Equal(t, 3, ContainerCount(obj))
}

// TestWithoutInitContainersNoPodSpec checks objects without a pod spec, and
// values that aren't objects.
func TestWithoutInitContainersNoPodSpec(t *testing.T) {
	cm := map[string]interface{}{"kind": "ConfigMap", "data": map[string]interface{}{"a": "b"}}
	assert.Equal(t, cm, WithoutInitContainers(cm))
	assert.Nil(t, WithoutInitContainers("not an object"))
	assert.Empty(t, ContainerImages(cm))
	assert.False(t, HasResources(cm), "no containers: nothing confirms resources")
	assert.Empty(t, ContainersWithoutResources(cm))
}

// TestParseImage checks image references taken apart.
func TestParseImage(t *testing.T) {
	tests := []struct {
		ref                             string
		registry, repository, tag, dgst string
		pinned                          bool
	}{
		{"nginx", "docker.io", "library/nginx", "", "", false},
		{"nginx:latest", "docker.io", "library/nginx", "latest", "", false},
		{"nginx:1.25", "docker.io", "library/nginx", "1.25", "", true},
		{"myorg/app:v1", "docker.io", "myorg/app", "v1", "", true},
		{"docker.io/library/redis:7", "docker.io", "library/redis", "7", "", true},
		{"registry.local:5000/team/app", "registry.local:5000", "team/app", "", "", false},
		{"registry.local:5000/team/app:1.4", "registry.local:5000", "team/app", "1.4", "", true},
		{"localhost/app:dev", "localhost", "app", "dev", "", true},
		{"us-docker.pkg.dev/acme/release/api@sha256:0f2f", "us-docker.pkg.dev", "acme/release/api", "", "sha256:0f2f", true},
		{"nginx:latest@sha256:0f2f", "docker.io", "library/nginx", "latest", "sha256:0f2f", true},
	}
	for _, tt := range tests {
		t.Run(tt.ref, func(t *testing.T) {
			assert.Equal(t, tt.registry, ImageRegistry(tt.ref))
			assert.Equal(t, tt.repository, ImageRepository(tt.ref))
			assert.Equal(t, tt.tag, ImageTag(tt.ref))
			assert.Equal(t, tt.dgst, ImageDigest(tt.ref))
			assert.Equal(t, tt.pinned, ImagePinned(tt.ref))
		})
	}
	assert.Equal(t, "", ImageRegistry(""))
	assert.False(t, ImagePinned(""))
}

// TestImagesOutsideRegistryWholeComponents checks a prefix matches whole path
// components, with or without a trailing slash.
func TestImagesOutsideRegistryWholeComponents(t *testing.T) {
	obj := map[string]interface{}{"spec": map[string]interface{}{"containers": []interface{}{
		map[string]interface{}{"name": "a", "image": "registry.io/team/app:1"},
		map[string]interface{}{"name": "b", "image": "registry.io/team2/app:1"},
	}}}
	assert.Equal(t, []string{"registry.io/team2/app:1"}, ImagesOutsideRegistry(obj, "registry.io/team"))
	assert.Equal(t, []string{"registry.io/team2/app:1"}, ImagesOutsideRegistry(obj, "registry.io/team/"))
	assert.Empty(t, ImagesOutsideRegistry(obj, "registry.io"))
}

// TestRequestAndLimitResources checks named resources and quantities given
// as numbers.
func TestRequestAndLimitResources(t *testing.T) {
	obj := map[string]interface{}{"spec": map[string]interface{}{"containers": []interface{}{
		map[string]interface{}{"name": "app", "resources": map[string]interface{}{
			"requests": map[string]interface{}{"cpu": 1, "memory": "64Mi"},
			"limits":   map[string]interface{}{"cpu": 2},
		}},
	}}}
	assert.True(t, HasRequestAndLimit(obj, "cpu"))
	assert.False(t, HasRequestAndLimit(obj))
	assert.Equal(t, []string{"app"}, ContainersWithoutRequestAndLimit(obj, "memory"))
	assert.True(t, HasResourceCPULimit(obj))
	assert.False(t, HasResourceMemoryLimit(obj))
}
