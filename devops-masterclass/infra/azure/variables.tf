variable "subscription_id" {
  description = "Azure subscription ID selected with az account set."
  type        = string
}

variable "location" {
  description = "Azure region for the student lab."
  type        = string
  default     = "westeurope"
}

variable "resource_group_name" {
  description = "Dedicated resource group for this lab."
  type        = string
  default     = "devops-masterclass-azure"
}

variable "container_image" {
  description = "Public image used for the first connectivity test."
  type        = string
  default     = "mcr.microsoft.com/azuredocs/containerapps-helloworld:latest"
}
