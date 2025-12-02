variable "service_name" {
  type        = string
  description = "Base name for ECS resources"
}

variable "vpc_id" {
  description = "VPC ID where ECS service and security group are deployed"
  type        = string
}

variable "image" {
  type        = string
  description = "ECR image URI (with tag)"
}

variable "container_port" {
  type        = number
  description = "Port your app listens on"
}

variable "execution_role_arn" {
  type        = string
  description = "ECS Task Execution Role ARN"
}

variable "task_role_arn" {
  type        = string
  description = "IAM Role ARN for app permissions"
}

variable "log_group_name" {
  type        = string
  description = "CloudWatch log group name"
}

variable "aws_region" {
  type        = string
  description = "AWS region (for awslogs driver)"
}

variable "cpu" {
  type        = string
  default     = "256"
  description = "vCPU units"
}

variable "memory" {
  type        = string
  default     = "512"
  description = "Memory (MiB)"
}

variable "subnet_ids" {
  description = "Subnets where ECS will be placed"
  type        = list(string)
}

variable "target_group_arn" {
  description = "ALB Target Group ARN "
  type        = string
  default     = ""
}

variable "alb_sg_id" {
  type        = string
  default     = ""
  description = "Security group ID of the ALB that is allowed to reach ECS tasks"
}

variable "cluster_arn" {
  type        = string
  description = "Cluster name"
}

variable "environment_variables" {
  description = "A list of environment variables to pass to the container"
  type        = list(object({
    name  = string
    value = string
  }))
  default     = []
}

variable "desired_count" {
  type        = number
  description = "number of service desired"
}