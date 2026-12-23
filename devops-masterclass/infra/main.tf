resource "aws_ecr_repository" "notes" {
  name                 = var.repository_name
  image_tag_mutability = "IMMUTABLE"

  image_scanning_configuration {
    scan_on_push = true
  }

  encryption_configuration {
    encryption_type = "AES256"
  }
}

resource "aws_cloudwatch_log_group" "notes" {
  name              = "/devops-masterclass/notes-api"
  retention_in_days = 7
}
