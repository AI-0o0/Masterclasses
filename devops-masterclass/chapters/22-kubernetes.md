# Chapter 22 - Kubernetes fundamentals

## Objectives and prerequisites

Run the API on local kind, explain cluster, node, pod, deployment, service, namespace, and declarative reconciliation. Prerequisite: Chapters 12-21. Kubernetes is a container orchestration system; a pod is its smallest deployable unit; a Deployment manages replicated pods; a Service gives stable network access.

## Problem, analogy, concept, internals

One host cannot reliably schedule, restart, and expose many containers. Analogy: Kubernetes is a fleet dispatcher with desired rosters. The API server stores objects; controllers observe desired versus actual state; the scheduler assigns pods to nodes; kubelet runs them.

```mermaid
flowchart LR
  Manifest --> API[API server]
  API --> Controller
  Controller --> Scheduler
  Scheduler --> Node --> Pod
  Service --> Pod
```

Use kind for local learning; use managed EKS for AWS production after cost review. Do not run a Kubernetes cluster for a single tiny process without a reason. Trade-off: self-healing and scheduling versus substantial operational complexity.

## Worked example

```bash
kind create cluster --name notes
kubectl create deployment notes --image=notes-api:dev
kubectl get pods
kubectl port-forward deployment/notes 8000:8000
```

Expected: cluster created, deployment object exists, pod becomes Running, and port-forward connects when image is available. Not run here because kind/kubectl/Docker are unavailable.

### Task 22.1 (15 minutes): object model

Explain why a Service targets Pods rather than a Deployment name. Success: selector is mentioned.

<details><summary>Solution</summary>Service selectors match pod labels; Deployment creates/replaces pods while the Service remains stable.</details>

### Task 22.2 (10 minutes): desired state

Scale deployment to two replicas and predict output. Success: desired and ready counts are distinguished.

<details><summary>Solution</summary>`kubectl scale deployment notes --replicas=2`; `kubectl get deployment,pods` shows desired 2 and ready after scheduling.</details>

### Task 22.3 (15 minutes): health

Add readiness and liveness probes. Success: readiness controls traffic; liveness restarts stuck containers.

<details><summary>Solution</summary>Readiness gates Service endpoints; liveness detects process health and restarts. Probes must not be so strict that startup loops.</details>

## Break it and fix it

Deploy a wrong image tag; inspect `kubectl describe pod` and events; restore a valid tag and watch rollout.

## Common mistakes, cheat sheet, interview

Do not expose every pod, use latest tags, or omit resource/probe policy. `kubectl apply` declares; `get` reads; `describe` diagnoses; `logs` reads container output; `rollout` observes history. Kubernetes reconciles continuously.

## Project

Create a kind cluster, deploy API and PostgreSQL for a disposable lab, add probes, Service, and ConfigMap.

Verification: pods Ready; Service routes; probes behave; `kubectl delete cluster notes` tears down the local cluster.
