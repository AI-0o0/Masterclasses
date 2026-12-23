resource "azurerm_resource_group" "lab" {
  name     = var.resource_group_name
  location = var.location

  tags = {
    course  = "devops-masterclass"
    purpose = "lab"
  }
}

resource "azurerm_log_analytics_workspace" "lab" {
  name                = "devops-masterclass-logs"
  location            = azurerm_resource_group.lab.location
  resource_group_name = azurerm_resource_group.lab.name
  sku                 = "PerGB2018"
  retention_in_days   = 7
}

resource "azurerm_container_app_environment" "lab" {
  name                       = "devops-masterclass-env"
  location                   = azurerm_resource_group.lab.location
  resource_group_name        = azurerm_resource_group.lab.name
  log_analytics_workspace_id = azurerm_log_analytics_workspace.lab.id
}

resource "azurerm_container_app" "notes" {
  name                         = "notes-api"
  container_app_environment_id = azurerm_container_app_environment.lab.id
  resource_group_name          = azurerm_resource_group.lab.name
  revision_mode                = "Single"

  ingress {
    external_enabled = true
    target_port      = 80
    transport        = "auto"

    traffic_weight {
      percentage      = 100
      latest_revision = true
    }
  }

  template {
    min_replicas = 0
    max_replicas = 1

    container {
      name   = "notes-api"
      image  = var.container_image
      cpu    = 0.25
      memory = "0.5Gi"
    }
  }
}
