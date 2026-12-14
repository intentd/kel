# Using KEL

## Try it first

[examples/main.go](../examples/main.go) is a complete program: a Deployment mid-rollout with a crash-looping pod, asked about from a template, from Go and through the function registry, then checked as an admission gate would check its spec. From the repository root:

```console
go run ./examples
```

The objects are in [objects.yaml](../examples/objects.yaml) and the templates in [report.tmpl](../examples/report.tmpl) and [gate.tmpl](../examples/gate.tmpl): change any of them and run it again to see what KEL answers. Every function's own example, in its doc comment, runs against [testdata/examples.yaml](../testdata/examples.yaml), which has an object of most kinds KEL reads.

## In a template

`kel.FuncMap()` returns every function as a `template.FuncMap`:

```go
data := map[string]any{
	"deployment": deployment, // *appsv1.Deployment, *unstructured.Unstructured or a map
	"pods":       pods,       // []corev1.Pod, *corev1.PodList, a list of maps, …
}

tmpl := template.Must(template.New("status").Funcs(kel.FuncMap()).Parse(
	`{{ if rolloutComplete .deployment }}rolled out{{ else }}rolling out{{ end }}`,
))
err := tmpl.Execute(os.Stdout, data)
```

Pass objects in whatever shape you have them:

- typed client-go objects: `*corev1.Pod`, `[]corev1.Pod`, `*corev1.PodList`
- unstructured objects: `*unstructured.Unstructured`, `[]unstructured.Unstructured`, `*unstructured.UnstructuredList`
- maps, as a dynamic client returns them or as decoded from JSON or YAML

Every function gives the same answer for each. Functions do no I/O: a function about pods takes the pods as an argument, so you decide what to fetch and pass it in. A function that takes a list wants a list; one object is not a list of one.

## From Go

Every function is also an exported Go function, so the same logic works without templates:

```go
import "github.com/intentd/kel/kube"

pods, err := clientset.CoreV1().Pods(ns).List(ctx, opts)
if !kube.RolloutComplete(deployment) && kube.HasCrashingPod(pods) {
	log.Printf("rollout stuck: %v", kube.PodContainerReasons(pods))
}

// Labels and annotations as the map[string]string Go APIs take:
selector.Matches(labels.Set(kube.Labels(pod).StringMap()))
```

## In CEL

The `cel` module offers KEL's functions to CEL. Add its library to any `cel.Env`, and expressions can ask KEL's questions about the objects they are given:

```bash
go get github.com/intentd/kel/cel
```

```go
import kelcel "github.com/intentd/kel/cel"

env, err := kelcel.Env([]string{"object"}) // KEL's library, object declared
ast, iss := env.Compile(`conditionsState(object) == "failed"`)
```

or add `kelcel.Library()` to an environment you build yourself. Both call styles work: `conditionsState(object)` and `object.conditionsState()`.

The functions are KEL's own, called through their Go signatures, so a template and a CEL expression get the same answer. What CEL gets:

- **Every `kube` and `ecosystem` function, and the cron and semver ones**, except the few that read the clock: a CEL expression must give the same answer every time. `kelcel.Excluded()` lists them with the reason.
- **Not the general helpers** (strings, lists, maps, math, conversions): CEL has its own.
- **KEL's names**, except where CEL reserves the word: `namespace` is `namespaceOf`. `kelcel.Functions()` maps each CEL name to the KEL function it calls.
- **A trailing optional argument** takes none, one, or a list: `containerImage(object)`, `containerImage(object, 1)`, `get(object, ["status", "phase"])`.
- **Costs for CEL's limits**: `kelcel.CostEstimator()` counts one per call, plus one per element of each list the call walks (pods, events, metric series).

`kelcel.Native` turns a result back into plain Go maps and lists.

[cel/example_test.go](../cel/example_test.go) runs the examples' gate in CEL: compile, run, read the result.

## Check an expression before it runs

`kel.Check` reports whether a template can run with KEL's functions: it parses, every function it calls exists, and each call passes as many arguments as the function takes. Parsing alone misses that last one, which otherwise only shows up when the template runs. Pass `FuncMap()` with your own functions added to check templates that use both.

```go
err := kel.Check(`{{ conditionsState .obj "Ready" }}`, nil)
// conditionsState takes 1 argument, got 2
```

`kelcel.Check` is the CEL counterpart: it compiles an expression without running it, so a syntax error, an unknown function or variable, or a call with the wrong number or type of arguments fails there.

```go
err := kelcel.Check(`conditionsState(object, "Ready")`, []string{"object"})
// found no matching overload for 'conditionsState'
```

Back to the [docs](index.md).
