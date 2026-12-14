# What KEL knows

Every team that runs Kubernetes ends up writing the same functions. `hasCrashingPod`. `rolloutComplete`. `allReplicasReady`. `isTerminating`. The names change a little and the logic doesn't. Each copy lives in one controller, and when that project ends the knowledge goes with it.

The shape of the API hardly moves: a Deployment's status looks the same in every cluster. What takes knowing is how to read it. A crash-looping container doesn't always say `CrashLoopBackOff`. A Deployment can report `Available` while its rollout is stuck. A pod that restarted last week still shows the restarts today. Each team learns these one incident at a time, and writes the lesson into its own copy.

KEL collects that knowledge in one place: each lesson written once, as a function, with a test that keeps it true. These are some of the things its functions account for, so their callers don't have to.

## Status

- **Crash loops don't always say so.** Between back-offs a crash-looping container shows `terminated` with reason `Error`; only while it waits does it show `CrashLoopBackOff`. `podCrashLoopDetected` sees both.
- **The reason moves.** Once an OOM-killed container is waiting to restart, its state says `CrashLoopBackOff` and `OOMKilled` is in its last termination. `podOOMKilledDetected` reads both, but only while the container isn't running: a past kill on a container that recovered is history.
- **Restart counts never reset** while the pod lives. `hasCrashingPod` asks whether a container is failing now; `podRestartedWithin .pods "10m"` asks whether one restarted recently.
- **Init containers are reported separately**, in `initContainerStatuses`. A pod stuck in `Init:Error` has nothing wrong in its `containerStatuses`. The pod functions read both, and skip init containers that finished.
- **Status can be about an older spec.** Until `status.observedGeneration` reaches `metadata.generation`, the controller hasn't acted on the latest change. `rolloutComplete` and `conditionsHealthy` treat that as not done.
- **`Available` isn't finished.** A Deployment stays `Available` on its old pods while the new ones fail. `rolloutComplete` follows the rules `kubectl rollout status` uses; `conditionsHealthy` also reads `Progressing`.
- **Most operators agree on conditions.** `Ready`, `Stalled`, `Reconciling` and `Synced` mean the same thing across many projects' resources, so `conditionsHealthy` answers for kinds KEL has never seen.
- **`Ready: False` doesn't always mean failed.** For the RabbitMQ Topology Operator or Flux without `Stalled` it does; for Crossplane while creating (`Synced: True`) or cert-manager while issuing (`Issuing: True`) it means not yet. `conditionsState` tells `healthy`, `progressing`, `failed` and `unknown` apart, and `conditionsStateMessage` says why.
- **A route's conditions are per parent.** A Gateway API route reports `Accepted` and `ResolvedRefs` for each Gateway in `status.parents`, not in `status.conditions`. `routeAccepted` and `routeParentsNotAccepted` read them there.

## Spec

- **Containers live in different places.** A Pod keeps them at `spec`, a Deployment, StatefulSet, DaemonSet or Job at `spec.template.spec`, a CronJob at `spec.jobTemplate.spec.template.spec`. The container functions find the pod spec for each.
- **Init containers are containers too.** They run code in the pod and their requests count for scheduling; native sidecars are init containers with `restartPolicy: Always`. Functions over every container include them; `withoutInitContainers` leaves out the ones that run to completion, `withoutInitAndSidecars` leaves out all of them.
- **Unset isn't empty.** A container with only limits gets requests equal to them; an image tagged `latest` or untagged is pulled `Always`; a Service is `ClusterIP` and its `targetPort` is its `port`; a pod runs as the `default` service account with its token mounted; a NetworkPolicy without `policyTypes` covers Ingress even if it only has egress rules. KEL reads the value Kubernetes will use: `qosClass`, `effectivePullPolicy`, `serviceType`, `serviceTargetPort`, `serviceAccountName`, `automountsToken`, `networkPolicyTypes`.
- **Percentages round both ways.** A rollout's `maxSurge: 25%` rounds up and `maxUnavailable: 25%` rounds down, so one replica surges one and takes none down; both at 0 means 1. A PDB's `minAvailable: 60%` of one pod is one, and blocks every drain. `rolloutMaxUnavailable`, `rolloutCausesDowntime`, `pdbBlocksDrain`.
- **Security is layered.** A container's `securityContext` overrides its pod's, unset `allowPrivilegeEscalation` counts as true, and without `runAsNonRoot` the image's `USER` decides. `podSecurityLevel` checks the Pod Security Standards the way the admission plugin does, init and ephemeral containers included.
- **Selectors aren't maps.** `matchExpressions`, an empty selector that selects everything and a missing one that selects nothing; a toleration with no key that tolerates every taint; node affinity terms that are ORed. `selectorMatches`, `tolerates`, `matchesNode`.
- **An image's last colon isn't always its tag.** In `registry.local:5000/app` it is the registry's port, and `app@sha256:…` is pinned with no tag at all. `imageTag`, `imagePinned` and `unpinnedImages` read references the way a container runtime does.
- **Some permissions grant more than they name.** `list` on Secrets returns every Secret's data; `escalate`, `bind` and `impersonate` lead past the role's own rules; `create` on `pods/exec` is a shell in any pod. `rbacDangerousRules` names them.

## Objects

- **Typed objects arrive without their kind.** Objects from a typed client-go list call have an empty `TypeMeta`. KEL takes the kind from the Go type.

Back to the [docs](index.md).
