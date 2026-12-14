# The functions

## Packages and domains

The functions live in three packages, grouped by what they read, and the `cel` module offers them to CEL:

| Package | Reads | Domains |
|---|---|---|
| `core` | plain values | strings, math, conditional, types, collections, safe access, data, time, cron, semver, random, net, domain, validation |
| `kube` | Kubernetes objects | kubernetes, fields, replica, pods, warnings, container, workload, image, security, selector, job, service, ingress, gateway, networkpolicy, pdb, rbac, secret, hpa, pvc, node, statefulset, replicaset, quantity, Kubernetes validation |
| `ecosystem` | what tools around Kubernetes produce | Prometheus query results, Git repository URLs, image references |

A few examples:

| Expression | Answers |
|---|---|
| `{{ rolloutComplete .deployment }}` | Has the rollout finished, by the rules `kubectl rollout status` uses for Deployments, StatefulSets and DaemonSets? |
| `{{ conditionsHealthy .obj }}` | Do the object's standard conditions say it's healthy, for any kind that reports them? |
| `{{ conditionsState .obj }}` | Is it healthy, still progressing, or failed (and `conditionsStateMessage` says why)? |
| `{{ expectState (get .obj "status" "applied") true false }}` | The same verdict from one field, for kinds that report a field instead of conditions |
| `{{ conditionReason .obj "Ready" }}` | Why is the Ready condition in its current state? |
| `{{ hasCrashingPod .pods }}` | Is any container failing right now? |
| `{{ podOOMKilledDetected .pods }}` | Is any container failing because it runs out of memory? |
| `{{ unpinnedImages .deployment }}` | Which images aren't pinned to a digest or a tag other than `latest`, init containers included? |
| `{{ imagesOutsideRegistry .deployment "registry.io/team" }}` | Which images come from somewhere else? |
| `{{ containersWithoutRequestAndLimit .deployment }}` | Which containers lack a CPU or memory request or limit? |
| `{{ podSecurityViolations .deployment "restricted" }}` | What keeps it from the restricted Pod Security Standard? |
| `{{ pdbBlocksDrain .pdb }}` | Will this budget block every node drain? |
| `{{ rolloutCausesDowntime .deployment }}` | Can a rollout take every replica down at once? |
| `{{ serviceTargetPort .service .pod }}` | Which container port does the Service reach on this pod? |
| `{{ tolerates .pod .node }}` | Can the pod be scheduled despite the node's taints? |
| `{{ rbacDangerousRules .role }}` | Which rules grant more than they name (escalate, reading Secrets, exec)? |
| `{{ warningReasons .events }}` | Which Warning events were recorded? |
| `{{ timeSince (creationTimestamp .obj) }}` | How many seconds old is the object? |
| `{{ semverConstraint .spec.version "^1.4" }}` | Does the version satisfy the range? |
| `{{ promAboveThreshold .response 1000 }}` | Is the Prometheus query result above 1000? |

## How functions behave

The functions follow the same rules, so you can predict one you haven't used:

- **Missing data gives zero values.** An absent field, an empty list or a nil object returns `""`, `0`, `false` or an empty list, not a panic.
- **Questions return booleans.** `is…`, `has…`, `all…`, `any…` and `…Detected` functions return `bool`.
- **Lists return lists.** `podNames`, `warningReasons`, `ingressRules` and other plural names return `[]string` (or `[]int64` for ports). Use `join` to turn one into text: `{{ join (unpinnedImages .deployment) ", " }}`.
- **A yes/no has a list beside it.** `hasRequestAndLimit` says whether; `containersWithoutRequestAndLimit` says which, so a message can name them.
- **Bad input is an error.** A function that cannot answer, such as `semverMajor` on `"not-a-version"`, returns an error. In a template the error stops execution and is reported, instead of rendering a wrong value.
- **Answers are about now.** Health functions describe the current state, not the object's history, and don't read the clock. The few that do, such as `podRestartedWithin` and `timeSince`, say so.

## Add your own functions

`Register` adds functions beside KEL's and panics if a name is already taken. `Override` replaces one of KEL's on purpose and panics if the name doesn't exist, so a typo can't add a new function by mistake.

```go
funcs := kel.FuncMap() // a copy; changing it does not affect other callers
kel.Register(funcs, template.FuncMap{"teamOwner": teamOwner})
```

## Find a function

Each function's documentation comes from its Go doc comment, and the registry is generated from those comments. `kel.Builtin()` returns it, which is useful for CLI help, editor completion or your own reference pages:

```go
reg := kel.Builtin()
f, ok := reg.Get("rolloutComplete") // domain, description, example, keywords
matches := reg.Search("crash")      // hasCrashingPod, podCrashLoopDetected, …
pods := reg.ByDomain("pods")
```

If you add functions of your own, document them the same way and merge them with `reg.With(...)`. The `gendoc` package reads doc comments in KEL's format from any Go package.

Back to the [docs](index.md).
