variable "aws_region" {
  description = "AWS region to deploy resources"
  type        = string
  default     = "us-east-1"
}

variable "project_name" {
  description = "Name of the project"
  type        = string
  default     = "cettatools-telebot"
}

variable "lambda_timeout" {
  description = "Lambda function timeout in seconds"
  type        = number
  default     = 30
}

variable "lambda_memory_size" {
  description = "Lambda function memory size in MB"
  type        = number
  default     = 512
}

variable "log_retention_days" {
  description = "CloudWatch log retention period in days"
  type        = number
  default     = 30
}

variable "telegram_bot_token" {
  description = "Telegram bot token for the bot API"
  type        = string
  sensitive   = true
}

variable "rapidapi_api_key" {
  description = "RapidAPI API key"
  type        = string
  sensitive   = true
}