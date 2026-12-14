# Contributing

KEL grows by what people have learned the hard way. If you've debugged a state that a function here reads wrong, or written the same check into a second project, that's a contribution: a fix with a test that shows the case, or a new function.

A good KEL function:

- answers a question that comes up across projects, not one project's own question. Functions about a widely used tool's output, such as a Prometheus query result, belong in `ecosystem`
- takes its input in the shape its source produces: Kubernetes objects as the API returns them, a Prometheus result as the HTTP API returns it
- returns zero values for missing data, and an error only when it cannot answer
- follows the [naming rules](functions.md#how-functions-behave): a question starts with `is`, `has`, `all` or `any` and returns a `bool`; a plural name returns a list
- has a doc comment in the standard shape, with keywords and an example, and tests. A test built from a real object (`kubectl get -o json`) is the best evidence for a subtle case: [testdata/live](../testdata/live) holds snapshots of fourteen states from a real cluster, and how to capture more

Document a new function like this:

```go
// PodCount returns the number of pods.
//
// Keywords: pods, count, total
//
// Example:
//
//	{{ podCount .pods }}  → 3
func PodCount(pods interface{}) int {
```

Every example runs against [testdata/examples.yaml](../testdata/examples.yaml): add the objects a new example reads there.

Then:

```console
make generate   # update the registry, kel_generated.go
make check      # what CI checks: formatting, vet, tests in both modules, an up-to-date registry
```

`make check` fails if the registry is out of date, if a registered function has no documentation, if a signature breaks the naming rules, or if a documented example gives a different answer than the one written after its arrow.

Back to the [docs](index.md).
