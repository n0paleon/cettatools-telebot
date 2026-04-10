.PHONY: build clean

# Build the Lambda function
build: clean
	@echo "Building Go Lambda function..."
	mkdir -p build
	GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -ldflags="-s -w" -o bootstrap cmd/lambda/main.go
	zip -r build/lambda.zip bootstrap
	rm bootstrap
	@echo "Build complete. Lambda package created at build/lambda.zip"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf build bootstrap

# Deploy with Terraform (assumes terraform is initialized)
deploy: build
	@echo "Planning Terraform changes..."
	terraform -chdir=terraform plan
	@echo "Applying Terraform changes..."
	terraform -chdir=terraform apply

# Destroy infrastructure
destroy:
	@echo "Destroying infrastructure..."
	terraform -chdir=terraform destroy

# Initialize Terraform
init:
	@echo "Initializing Terraform..."
	terraform -chdir=terraform init

# Plan Terraform changes
plan:
	@echo "Planning Terraform changes..."
	terraform -chdir=terraform plan