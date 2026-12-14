<div align="center">
  <img src="./assets/kel.svg" alt="KEL, the Kubernetes Expression Library" height="64" />

  <p><strong>Kubernetes knowledge, written once.</strong></p>

  <p>
    <a href="https://github.com/intentd/kel/actions/workflows/ci.yml"><img src="https://github.com/intentd/kel/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
    <a href="https://github.com/intentd/kel/tags"><img src="https://img.shields.io/github/v/tag/intentd/kel?label=version" alt="Version" /></a>
    <a href="https://pkg.go.dev/github.com/intentd/kel"><img src="https://pkg.go.dev/badge/github.com/intentd/kel.svg" alt="Go Reference" /></a>
    <img src="https://img.shields.io/badge/Go-1.27+-00ADD8.svg" alt="Go 1.27+" />
    <img src="https://img.shields.io/badge/Kubernetes-1.37-326CE5.svg" alt="Tested on Kubernetes 1.37" />
    <img src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" alt="License" />
  </p>
</div>

Functions that know Kubernetes, for Go templates, CEL and any engine that calls Go functions.

```yaml
{{ if hasCrashingPod .pods }}
crashing: {{ join (podContainerReasons .pods) ", " }}
{{ end }}
```

Every team that runs Kubernetes writes the same checks, and learns the same lessons one incident at a time: a crash-looping container doesn't always say `CrashLoopBackOff`, a Deployment can be `Available` while its rollout is stuck, `maxUnavailable: 25%` of one replica is zero. KEL writes each lesson once, as a function, with a test that keeps it true.

KEL is a library, not a language: templates and CEL already compose functions, and KEL adds the ones that understand Kubernetes objects.

## Install

```bash
go get github.com/intentd/kel
go get github.com/intentd/kel/cel   # for CEL
```

## Use it

```go
// A Go template
tmpl := template.Must(template.New("").Funcs(kel.FuncMap()).Parse(`{{ rolloutComplete .deployment }}`))

// Go
if kube.HasCrashingPod(pods) { … }

// CEL
env, _ := kelcel.Env([]string{"object"})
ast, _ := env.Compile(`podSecurityLevel(object) == "restricted"`)
```

Objects can be typed client-go objects, unstructured objects or maps; every function gives the same answer for each.

## Try it

```console
go run ./examples
```

[examples/](examples/main.go) reports on a Deployment in the middle of a rollout, with a crash-looping pod, from a template and from Go, then checks its spec as an admission gate would ([gate.tmpl](examples/gate.tmpl)). Edit [objects.yaml](examples/objects.yaml) or a template and run it again. The same gate in CEL is [cel/example_test.go](cel/example_test.go).

## Learn more

[The docs](docs/index.md): [what KEL knows](docs/knowledge.md), [using it](docs/usage.md) in templates, Go and CEL, [the functions](docs/functions.md) and [contributing](docs/contributing.md).

## Building

```console
make check      # formatting, vet, tests in both modules, an up-to-date registry
make generate   # the registry, after adding a function
```

KEL is before 1.0: function names and signatures may still change between minor versions, and release notes list every breaking change. It started inside [Inrun](https://github.com/intentd/inrun), which uses it in every **Blueprint** expression, and is now a separate module with no dependency on Inrun.

## License

[Apache 2.0](LICENSE)
