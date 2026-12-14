// Command examples shows KEL on a Deployment in the middle of a rollout:
// from a template, from Go, through the function registry, and as an
// admission gate would check its spec. Run it from the repository root:
//
//	go run ./examples
//
// The objects are in objects.yaml and the templates in report.tmpl and
// gate.tmpl; edit any of them and run it again. The same checks in CEL are in
// cel/example_test.go.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"strings"
	"text/template"

	"gopkg.in/yaml.v3"

	"github.com/intentd/kel"
	"github.com/intentd/kel/kube"
)

//go:embed objects.yaml
var objects []byte

//go:embed report.tmpl
var report string

//go:embed gate.tmpl
var gate string

func main() {
	// In a real program the objects come from a dynamic client or an informer.
	var data map[string]any
	if err := yaml.Unmarshal(objects, &data); err != nil {
		log.Fatal(err)
	}

	// 1. From a template: add KEL's functions with Funcs.
	tmpl := template.Must(template.New("report").Funcs(kel.FuncMap()).Parse(report))
	fmt.Println("From a template:")
	if err := tmpl.Execute(os.Stdout, data); err != nil {
		log.Fatal(err)
	}

	// 2. From Go: the same functions, called directly.
	deployment, pods, events := data["deployment"], data["pods"], data["events"]
	fmt.Println("\nFrom Go:")
	fmt.Printf("%s in %s\n",
		kube.Name(deployment),
		kube.Namespace(deployment),
	)

	fmt.Printf("  rollout:   ")
	if kube.RolloutComplete(deployment) {
		fmt.Println("complete")
	} else {
		fmt.Println("in progress")
	}

	fmt.Printf("  ready:     %d/%d pods\n",
		kube.ReadyPodCount(pods),
		kube.PodCount(pods),
	)

	if kube.HasCrashingPod(pods) {
		fmt.Printf(
			"  crashing:  %s (most restarts: %d)\n",
			strings.Join(kube.PodContainerReasons(pods), ", "),
			kube.PodMaxRestarts(pods),
		)
	}

	if kube.HasWarnings(events) {
		fmt.Printf("  warning:   %s\n",
			kube.FirstWarning(events),
		)
	}

	// 3. Look a function up: every function is documented in the registry.
	f, _ := kel.Builtin().Get("rolloutComplete")
	fmt.Printf("\nAbout rolloutComplete (%s):\n  %s\n", f.Domain, f.Example)

	// 4. Gate it: what an admission check asks of the spec, before it runs.
	fmt.Println("\nAs a gate:")
	gateTmpl := template.Must(template.New("gate").Funcs(kel.FuncMap()).Parse(gate))
	if err := gateTmpl.Execute(os.Stdout, data); err != nil {
		log.Fatal(err)
	}
	violations, err := kube.PodSecurityViolations(deployment, "restricted")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("  not restricted, from Go: %d findings, the first: %s\n", len(violations), violations[0])
}
