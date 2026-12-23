# DevOps Masterclass

A zero-to-job-ready DevOps course built around one Notes API and PostgreSQL database. It starts with the terminal and ends with a monitored Kubernetes deployment on AWS managed through Terraform and GitOps.

## Start here

1. Read [PROGRESS.md](PROGRESS.md) to see verified and unverified work.
2. Choose [browser Linux or installation](INSTALL.md). Windows learners should use WSL2; Codespaces is the no-install option.
3. Read chapters in order. Run every command and record its output.
4. Complete the chapter project before continuing. Use [assignments and questions](solutions/assignments.md) as a review pack.
5. Never apply AWS infrastructure until you have read the cost warning, reviewed the plan, configured a budget alert, and know the teardown command.
6. For the parallel Azure lab, start with [Azure setup from zero](AZURE.md). Use Azure for Students credits only after checking the current balance, expiry, eligible services, and budget alerts.

## Curriculum

### Part 1 - Foundations

| # | Chapter | Milestone |
|---|---|---|
| 0 | [Setup, costs, course workflow](chapters/00-setup.md) | Working learning environment |
| 1 | [Computers, operating systems, and the web](chapters/01-computers-web.md) | Explain a browser request |
| 2 | [Linux basics](chapters/02-linux-basics.md) | Navigate and secure files |
| 3 | [Linux administration](chapters/03-linux-admin.md) | Operate a service over SSH |
| 4 | [Bash scripting](chapters/04-bash.md) | Automate a health check |
| 5 | [Python automation](chapters/05-python.md) | Build a deployment helper |
| 6 | [Networking](chapters/06-networking.md) | Diagnose a request path |
| 7 | [Git basics](chapters/07-git-basics.md) | Version the API |
| 8 | [Advanced Git and collaboration](chapters/08-git-collaboration.md) | Trunk-based workflow |

### Part 2 - Build and ship

| 9 | [DevOps lifecycle and metrics](chapters/09-devops-lifecycle.md) | Delivery workflow |  
|---|---|---|
| 10 | [Web apps and databases](chapters/10-web-apps-databases.md) | API, migration, backup |  
| 11 | [Nginx reverse proxy](chapters/11-nginx.md) | Local proxy |  
| 12 | [Docker fundamentals](chapters/12-docker.md) | First image |  
| 13 | [Production images and Compose](chapters/13-production-compose.md) | Secure stack |  
| 14 | [Testing and code quality](chapters/14-testing-quality.md) | Quality gate |  
| 15 | [GitHub Actions CI](chapters/15-github-actions.md) | Pull request pipeline |  
| 16 | [Continuous delivery](chapters/16-continuous-delivery.md) | Promotion and rollback |  

### Part 3 - Infrastructure

| 17 | [AWS fundamentals and IAM](chapters/17-aws-fundamentals.md) | Safe account |  
|---|---|---|
| 18 | [AWS networking and services](chapters/18-aws-networking.md) | Cloud architecture |  
| 19 | [Terraform basics](chapters/19-terraform-basics.md) | First plan |  
| 20 | [Advanced Terraform](chapters/20-terraform-advanced.md) | Modules and state |  
| 21 | [Ansible and immutable infrastructure](chapters/21-ansible-immutable.md) | Repeatable host |  
| 22 | [Kubernetes fundamentals](chapters/22-kubernetes.md) | kind cluster |  
| 23 | [Kubernetes in production](chapters/23-kubernetes-production.md) | Helm and RBAC |  
| 24 | [GitOps with Argo CD](chapters/24-gitops-argo.md) | Reconciled deployment |  
| 25 | [Deployment patterns](chapters/25-deployment-patterns.md) | Controlled rollout |  

### Part 4 - Operate and master

| 26 | [Prometheus and Grafana](chapters/26-prometheus-grafana.md) | Dashboard |
|---|---|---|
| 27 | [Logs, traces, and alerting](chapters/27-logs-traces-alerting.md) | Correlated signal |
| 28 | [DevSecOps](chapters/28-devsecops.md) | Supply-chain gate |
| 29 | [SRE and incidents](chapters/29-sre-incidents.md) | Postmortem |
| 30 | [Performance, DR, and cost](chapters/30-performance-dr-cost.md) | Recovery plan |
| 31 | [Platform engineering and career](chapters/31-platform-career.md) | Platform proposal |
| 32 | [Capstone](chapters/32-capstone.md) | Production portfolio |

## Existing project files

- [API source](app/main.py), [requirements](app/requirements.txt), [Compose](app/compose.yaml), [Dockerfile](app/Dockerfile)
- [CI](.github/workflows/ci.yml), [CD](.github/workflows/cd.yml)
- [Terraform starter](infra/README.md), [observability starter](observability/README.md)
- [capstone runbook](capstone/README.md), [assignments](solutions/assignments.md)
- [Part milestone projects](capstone/milestones.md)

## Part 5 - Azure implementation track

AWS remains the default cloud track. These chapters provide a parallel Azure implementation so the Notes API can be tested with an Azure for Students subscription.
| 33 | [Azure foundations and student subscription](chapters/33-azure-foundations.md) | Safe subscription boundary |
|---|---|---|
| 34 | [Azure identity and networking](chapters/34-azure-identity-networking.md) | Keyless access design |
| 35 | [Azure compute, containers, and data](chapters/35-azure-compute-data.md) | Container Apps path |
| 36 | [Azure with Terraform](chapters/36-azure-terraform.md) | Reviewed Azure plan |
| 37 | [Azure delivery with GitHub OIDC](chapters/37-azure-cicd.md) | Federated deployment |
| 38 | [Azure operations and capstone](chapters/38-azure-operations-capstone.md) | Tested cloud evidence |

Azure implementation files: [setup guide](AZURE.md), [Terraform starter](infra/azure/README.md), and [OIDC deployment workflow](.github/workflows/azure-cd.yml).

## Verification status

Python compilation, JSON parsing, relative Markdown links, and chapter structure checks have passed in this workspace. Docker, Terraform, AWS, Azure, Kubernetes, Helm, Argo CD, and pytest execution have not been run because those tools are unavailable here. The course never claims those steps work until the learner runs them and records output.
