# Terraform Configuration for CettaTools Telebot

This directory contains the Terraform configuration to deploy the Go Lambda function to AWS.

## Prerequisites

- Terraform >= 1.0
- AWS CLI configured with appropriate credentials
- Go 1.19+ installed

## Deployment Steps

1. **Build the Lambda package:**
   ```bash
   make build
   ```

2. **Initialize Terraform:**
   ```bash
   make init
   ```

3. **Review the plan:**
   ```bash
   make plan
   ```

4. **Deploy the infrastructure:**
   ```bash
   make deploy
   ```

   (This will show the plan and prompt for confirmation before applying)

   Or manually:
   ```bash
   terraform -chdir=terraform init
   terraform -chdir=terraform plan
   terraform -chdir=terraform apply
   ```

5. **Get the Function URL:**
   After deployment, Terraform will output the Lambda Function URL which you can use to access your function.

## Configuration

You can customize the deployment by editing `terraform.tfvars`:

- `aws_region`: AWS region for deployment (default: us-east-1)
- `project_name`: Name for the Lambda function and related resources
- `lambda_timeout`: Lambda function timeout in seconds (default: 30)
- `lambda_memory_size`: Lambda function memory size in MB (default: 512)
- `log_retention_days`: CloudWatch log retention period in days (default: 30)
- `telegram_bot_token`: Telegram bot token from @BotFather (required, sensitive)

The `terraform.tfvars` file contains default values that Terraform will automatically load. Edit this file to customize your deployment without modifying the Terraform code. **Important**: Replace `YOUR_TELEGRAM_BOT_TOKEN_HERE` with your actual bot token from Telegram's @BotFather.

For reference, `terraform.tfvars.example` contains the same structure with explanatory comments.

## Resources Created

- Lambda Function (Go runtime) using existing IAM role `AWSLambdaBasicExecutionRole`
- CloudWatch Log Group for Lambda function logs
- Lambda Function URL for HTTP access with public permissions
- Lambda permissions allowing public invocation of both the function and function URL

## Makefile Targets

The project includes a Makefile with the following targets:

- `make build` - Build the Lambda package
- `make clean` - Clean build artifacts
- `make init` - Initialize Terraform
- `make plan` - Show Terraform plan
- `make deploy` - Build, plan, and deploy (combines build + terraform plan + terraform apply)
- `make destroy` - Destroy infrastructure

## Cleanup

To destroy the deployed resources:
```bash
make destroy
```

Or manually:
```bash
terraform -chdir=terraform destroy
```