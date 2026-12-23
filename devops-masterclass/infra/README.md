# Terraform starter

The Terraform starter creates an immutable ECR repository and a seven-day CloudWatch log group. `task-definition.json` is the reviewed ECS/Fargate task contract consumed by the CD workflow. The network, load balancer, ECS service, and managed database should be provisioned through the same Terraform stack after the learner has reviewed their billable plan; the task definition intentionally contains placeholders rather than credentials.

```sh
terraform -chdir=infra init
terraform -chdir=infra fmt -check
terraform -chdir=infra validate
terraform -chdir=infra plan -out=tfplan
terraform -chdir=infra apply tfplan
terraform -chdir=infra destroy
```

The commands were not run in this environment because Terraform and AWS credentials are unavailable. Inspect the plan before any apply. Never commit `terraform.tfstate`, `.terraform/`, or credentials.

The CD workflow uses GitHub OIDC, a protected `production` environment, and an ECR digest input. Configure `AWS_REGION`, `DEPLOY_ROLE_ARN`, and `ECR_REPOSITORY` as environment variables. Scope the role trust policy to this repository and environment. Do not put an AWS access key in GitHub secrets.
