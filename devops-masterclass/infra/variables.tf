variable "aws_region" {
  description = "AWS region for the lab"
  type        = string
  default     = "us-east-1"
}

variable "repository_name" {
  description = "Immutable ECR repository name"
  type        = string
  default     = "notes-api"
}
