# Azure Terraform starter

This starter creates a small Azure Container Apps environment, a seven-day Log Analytics workspace, and a public sample container. It is intended for the first Azure connectivity test. It does not create PostgreSQL, an Azure Container Registry, or production networking.

Run from the repository root after `az login` and `az account set`:

```bash
terraform -chdir=infra/azure init
terraform -chdir=infra/azure fmt -check
terraform -chdir=infra/azure validate
terraform -chdir=infra/azure plan -var="subscription_id=$(az account show --query id --output tsv)" -out=tfplan
terraform -chdir=infra/azure apply tfplan
terraform -chdir=infra/azure output
terraform -chdir=infra/azure destroy
```

Review the plan and the Azure for Students balance before apply. These commands were not run in this workspace because Terraform and Azure CLI are unavailable. Never commit `.terraform/`, `*.tfstate`, `tfplan`, or secret variable files.
