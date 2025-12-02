variable "service_name" {
  description = "Base name for ALB and TG"
  type        = string
}

variable "container_port" {
  description = "Port the ECS container listens on"
  type        = number
}

variable "subnet_ids" {
  description = "Subnets where ALB will be placed"
  type        = list(string)
}

variable "vpc_id" {
  description = "VPC ID where ECS service and security group are deployed"
  type        = string
}