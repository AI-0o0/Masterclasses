# Chapter 18 - AWS networking, compute, storage, databases

## Objectives and prerequisites

Design a VPC, subnets, security groups, ECS/Fargate compute, ECR storage, and managed database. Prerequisite: Chapter 17. A VPC is an isolated virtual network; a subnet is an address range; a security group is stateful traffic policy.

## Problem, analogy, concept, internals

Putting every service on a public network increases attack surface. Analogy: a building has public lobby, staff rooms, and locked archive. Route tables forward packets; NAT lets private resources make outbound connections; load balancers accept public traffic and target private services.

```mermaid
flowchart LR
  Internet --> ALB[public load balancer]
  ALB --> Private[private ECS service]
  Private --> RDS[(private database)]
  Private --> NAT[NAT for outbound updates]
```

Use managed services for a beginner production path; avoid public databases and unnecessary NAT gateways in a lab because they cost money. Trade-off: managed reliability versus service cost and provider coupling.

## Worked example

```text
public: ALB TCP 443 from Internet
service: ECS TCP 8000 from ALB security group
database: RDS TCP 5432 from ECS security group
```

Expected security design has source security groups, not broad `0.0.0.0/0` database ingress. Not applied here.

### Task 18.1 (15 minutes): subnet placement

Place ALB, ECS, and database in public/private subnets. Success: database has no public route.

<details><summary>Solution</summary>ALB spans public subnets; ECS and database use private subnets; private outbound may use NAT, which is billable.</details>

### Task 18.2 (10 minutes): storage choice

Choose ECR, EBS, S3, or RDS for image, VM disk, object, and relational data. Success: each has a reason.

<details><summary>Solution</summary>ECR stores images; EBS block storage backs a VM; S3 stores objects; RDS runs relational database service.</details>

### Task 18.3 (15 minutes): cost inventory

List hourly or usage-based resources in this design. Success: public IPv4, load balancer, NAT, database, logs, and data transfer are considered.

<details><summary>Solution</summary>Inspect current regional pricing before apply; never assume the free tier covers all components.</details>

## Break it and fix it

Model a security group that allows database from Internet, identify the risk, remove the rule, and verify API-to-database remains allowed.

## Common mistakes, cheat sheet, interview

VPC isolates; subnet ranges; route table forwards; SG filters; ALB distributes; ECR stores images; RDS manages relational data. Public does not mean “reachable only by hostname”; inspect routes and rules.

## Project

Produce a cheapest-credible AWS diagram and Terraform resource inventory with public/private boundaries and teardown.

Verification: database private; ingress source-specific; every billable resource listed; diagram matches planned resources.
