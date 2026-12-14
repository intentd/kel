package kelcel_test

import (
	"fmt"
	"log"

	kelcel "github.com/intentd/kel/cel"
)

// An admission gate in CEL: the checks examples/gate.tmpl makes in a template,
// on the same Deployment and PodDisruptionBudget.
func Example_gate() {
	deployment := map[string]interface{}{
		"kind":     "Deployment",
		"metadata": map[string]interface{}{"name": "api", "namespace": "shop"},
		"spec": map[string]interface{}{
			"replicas": int64(3),
			"template": map[string]interface{}{"spec": map[string]interface{}{
				"containers": []interface{}{
					map[string]interface{}{
						"name":  "api",
						"image": "registry.example.com/shop/api:2.4.1",
						"resources": map[string]interface{}{
							"requests": map[string]interface{}{"cpu": "250m", "memory": "256Mi"},
							"limits":   map[string]interface{}{"cpu": "500m", "memory": "512Mi"},
						},
					},
					map[string]interface{}{"name": "cache", "image": "redis:latest"},
				},
			}},
		},
	}
	pdb := map[string]interface{}{
		"spec":   map[string]interface{}{"minAvailable": int64(3)},
		"status": map[string]interface{}{"expectedPods": int64(3), "disruptionsAllowed": int64(0)},
	}

	env, err := kelcel.Env([]string{"object", "pdb"})
	if err != nil {
		log.Fatal(err)
	}
	for _, expr := range []string{
		`podSecurityLevel(object)`,
		`unpinnedImages(object)`,
		`hasRequestAndLimit(object)`,
		`object.containersWithoutRequestAndLimit()`,
		`pdbBlocksDrain(pdb)`,
		`containerImages(object).all(i, i.startsWith("registry.example.com/"))`,
	} {
		ast, iss := env.Compile(expr)
		if iss.Err() != nil {
			log.Fatal(iss.Err())
		}
		prg, err := env.Program(ast)
		if err != nil {
			log.Fatal(err)
		}
		out, _, err := prg.Eval(map[string]interface{}{"object": deployment, "pdb": pdb})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s = %v\n", expr, kelcel.Native(out))
	}
	// Output:
	// podSecurityLevel(object) = baseline
	// unpinnedImages(object) = [redis:latest]
	// hasRequestAndLimit(object) = false
	// object.containersWithoutRequestAndLimit() = [cache]
	// pdbBlocksDrain(pdb) = true
	// containerImages(object).all(i, i.startsWith("registry.example.com/")) = false
}
