# AWS deployment region
variable "aws_region" {
  type    = string
  default = "us-west-2"
}

# ECR repository name
variable "ecr_repository_name" {
  type    = string
  default = "ecr_service"
}

variable "service_name" {
  type    = string
  default = "cs6650l2-hw10"
}

variable "container_port" {
  type    = number
  default = 8080
}

variable "ecs_count" {
  type    = number
  default = 1
}

# CloudWatch log retention period in days
variable "log_retention_days" {
  type    = number
  default = 7
}

variable "dynamodb_table_name" {
  type        = string
  default     = "carts"
  description = "DynamoDB table name for shopping carts"
}

variable "rabbitmq_username" {
  type      = string
  default   = "admin"
  sensitive = true
}

variable "rabbitmq_password" {
  type      = string
  default   = "admin123"
  sensitive = true
  description = "RabbitMQ password - set via TF_VAR_rabbitmq_password environment variable"
}

variable "rabbitmq_queue_name" {
  type        = string
  default     = "orders"
  description = "Queue for RabbitMQ"
}