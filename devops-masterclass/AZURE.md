# Azure setup from zero

This guide prepares the Notes API for testing on an Azure for Students subscription. It assumes the student offer has already been activated with its current credit balance. Azure prices, eligible services, quotas, and offer expiry can change, so verify those details in the Azure portal before creating resources.

## 1. Activate and inspect the student subscription

1. Open the [Azure for Students offer](https://azure.microsoft.com/free/students/) and complete the eligibility flow with your academic account.
2. Open the [Azure portal](https://portal.azure.com/), search **Subscriptions**, and record the subscription name and subscription ID. The ID is not a secret.
3. Open **Cost Management + Billing** and confirm the student credit balance, expiry date, spending scope, and supported services.
4. Create a budget for the subscription or resource group with an email alert below the full credit balance. A budget alert does not stop resources automatically.

Do not create a VM, AKS cluster, NAT gateway, managed database, or public load balancer until you have read the cost estimate and written the teardown command. Container Apps can still create billable log, network, and compute usage.

## 2. Install the tools

Choose one terminal. On Windows, Azure CLI can run in PowerShell; WSL2 or Codespaces is preferred for the Linux course commands. Follow Microsoft's current [Azure CLI installation guide](https://learn.microsoft.com/cli/azure/install-azure-cli).

Verify:

```powershell
az version
az account show --output table
```

Install Terraform using the official [Terraform installation guide](https://developer.hashicorp.com/terraform/install). Then verify:

```powershell
terraform version
```

The versions in this repository are pinned in `infra/azure/versions.tf`. The commands in this guide have not been executed in the current workspace because Azure CLI, Terraform, Docker, and cloud credentials are unavailable here.

## 3. Sign in without sharing credentials

Use interactive device/browser authentication. It stores a local Azure CLI token and does not require an SSH key:

```bash
az login
az account list --output table
az account set --subscription "<YOUR_SUBSCRIPTION_ID>"
az account show --query '{name:name,id:id,tenantId:tenantId,user:user.name}' --output json
```

Never paste the access token, refresh token, client secret, password, or `~/.azure` directory into chat or Git. The subscription ID and resource names are safe to share.

For a shared agent-assisted terminal, run `az login` yourself in the same workspace, then ask the agent to run read-only checks or commands you have reviewed. The agent does not need your SSH private key. The CLI uses its local login context; it is not necessary to export a client secret.

## 4. Create a small, named lab boundary

Choose a region available to the student subscription. `westeurope` is an example, not a requirement.

```bash
az group create \
  --name devops-masterclass-azure \
  --location westeurope \
  --tags course=devops-masterclass owner=student purpose=lab

az provider register --namespace Microsoft.App
az provider register --namespace Microsoft.OperationalInsights
az group show --name devops-masterclass-azure --output table
```

Wait for providers to register before Terraform. Check with:

```bash
az provider show --namespace Microsoft.App --query registrationState --output tsv
az provider show --namespace Microsoft.OperationalInsights --query registrationState --output tsv
```

## 5. Plan the Terraform starter

The starter in `infra/azure/` creates a resource group, Log Analytics workspace, Container Apps environment, and a small Container App using a public sample image. It contains no credentials and does not create a database. Review the plan first:

```bash
terraform -chdir=infra/azure init
terraform -chdir=infra/azure fmt -check
terraform -chdir=infra/azure validate
terraform -chdir=infra/azure plan \
  -var="subscription_id=$(az account show --query id --output tsv)" \
  -var="location=westeurope" \
  -out=tfplan
```

Inspect resource names, region, SKU, ingress, and estimated cost. Apply only after the plan and budget are acceptable:

```bash
terraform -chdir=infra/azure apply tfplan
terraform -chdir=infra/azure output
```

The sample app URL is an initial connectivity test. The Azure chapters show how to build and publish the Notes API image and configure a database path.

## 6. Verify and tear down

```bash
az containerapp list --resource-group devops-masterclass-azure --output table
curl --fail "$(terraform -chdir=infra/azure output -raw container_app_url)/"
terraform -chdir=infra/azure destroy
az group delete --name devops-masterclass-azure --yes --no-wait
```

Use one teardown owner. Terraform destroy and resource-group deletion should not be run concurrently. After deletion, check the portal for remaining Container Apps environments, Log Analytics workspaces, registries, public IPs, disks, and storage. A deleted resource group does not remove unrelated resources created outside it.

## 7. Authentication options for CI

For GitHub Actions, use OpenID Connect (OIDC) and a Microsoft Entra application/service principal with a federated identity credential. Follow Microsoft's [GitHub Actions OIDC guide](https://learn.microsoft.com/azure/developer/github/connect-from-azure-openid-connect). The workflow in `.github/workflows/azure-cd.yml` expects `AZURE_CLIENT_ID`, `AZURE_TENANT_ID`, and `AZURE_SUBSCRIPTION_ID` as GitHub variables, with `id-token: write` permission.

The federated credential must restrict the repository, branch or environment, and tenant. Give the identity only the resource-group permissions needed by the workflow. Do not create an Azure client secret for this course. Protect the GitHub environment with reviewers before production deployment.

## Access boundary

- No SSH private keys are needed for Container Apps.
- For an Azure VM lab, use [Run Command](https://learn.microsoft.com/azure/virtual-machines/windows/run-command) or Azure Bastion. Do not send a private key to the agent.
- Interactive `az login` is for your local lab session.
- GitHub OIDC is for CI/CD and uses short-lived tokens.
- Never commit `.tfstate`, `.tfvars` containing secrets, `.env`, Azure CLI token files, or service-principal secrets.
