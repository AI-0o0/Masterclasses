output "resource_group_name" {
  value = azurerm_resource_group.lab.name
}

output "container_app_url" {
  value = "https://${azurerm_container_app.notes.ingress[0].fqdn}"
}
