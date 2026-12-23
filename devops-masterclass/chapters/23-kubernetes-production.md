# Chapter 23 - Kubernetes in production: Helm, scaling, ingress/Gateway API, RBAC

## Objectives and prerequisites

Package manifests with Helm, scale safely, route traffic, and apply RBAC. Prerequisite: Chapter 22. Helm is a Kubernetes package manager; a chart is a parameterized package; RBAC is role-based access control; Ingress is an HTTP routing API.

## Problem, analogy, concept, internals

Copying YAML across environments creates drift. Analogy: Helm is a form with validated fields. Helm renders templates into manifests; the API server stores them; controllers reconcile them. RBAC authorizes verbs on resources for subjects.

```mermaid
flowchart LR
  Values --> Helm --> Manifests --> API[API server]
  Ingress --> Service --> Pods
  Role --> Binding --> ServiceAccount
```

Use Helm for reusable app packaging and an ingress controller or Gateway API for edge routing; avoid cluster-admin for applications. Trade-off: reuse and controlled access versus template/debug complexity. Prefer current Gateway API when your platform supports it; check current Kubernetes docs rather than copying retired Ingress-controller assumptions.

## Worked example

```bash
helm lint deploy/chart
helm template notes deploy/chart --set image.tag=dev
helm upgrade --install notes deploy/chart --namespace notes --create-namespace
```

Expected: lint passes, template prints valid YAML, and release becomes deployed when cluster/chart exist. Not run here.

### Task 23.1 (15 minutes): values

Render staging and production with different replica counts and resource requests. Success: rendered manifests differ only in intended values.

<details><summary>Solution</summary>Keep defaults in `values.yaml`, pass environment values files, and inspect `helm diff` or rendered output before upgrade.</details>

### Task 23.2 (15 minutes): RBAC

Give a service account read-only access to Pods in one namespace. Success: no cluster-wide write verbs.

<details><summary>Solution</summary>Create a namespaced Role with `get,list,watch` on pods and a RoleBinding to the service account.</details>

### Task 23.3 (10 minutes): scale

Define HPA inputs. Success: CPU/memory target and min/max replicas are explicit.

<details><summary>Solution</summary>Set resource requests first, then HPA min/max and utilization target; verify metrics are available before trusting scaling.</details>

## Break it and fix it

Render an invalid image value, inspect Helm output, run `kubectl apply --dry-run=server`, and restore valid values.

## Common mistakes, cheat sheet, interview

Do not grant cluster-admin, omit requests, or ship unrendered templates. `helm lint` checks chart; `template` renders; `upgrade --install` converges. RBAC is namespaced unless ClusterRole. HPA needs metrics and resource requests.

## Project

Create a Helm chart for Notes with dev/staging values, probes, HPA, Service, route, and namespaced service account.

Verification: lint passes; rendered YAML is reviewable; RBAC is minimal; rollout and rollback commands are recorded.
