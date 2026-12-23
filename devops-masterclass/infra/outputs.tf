output "repository_url" {
  value = aws_ecr_repository.notes.repository_url
}

output "log_group_name" {
  value = aws_cloudwatch_log_group.notes.name
}
