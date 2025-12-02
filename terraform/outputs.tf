output "ecs_cluster_name" {
  description = "Name of the ECS cluster"
  value       = "aws_ecs_cluster.main_cluster"
}

output "dns_listener" {
  description = "HTTP listener ARN of the ALB"
  value       = module.alb.listener_http_arn
}