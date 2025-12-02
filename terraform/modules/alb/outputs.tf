output "alb_arn" {
  description = "ARN of the Application Load Balancer"
  value       = aws_lb.app_alb.arn
}

output "alb_dns_name" {
  description = "DNS name of the ALB"
  value       = aws_lb.app_alb.dns_name
}

output "alb_sg_id" {
  description = "Security group ID attached to ALB"
  value       = aws_security_group.alb_sg.id
}

output "product_service_tg" {
  description = "Target group ARN to register product_service ECS tasks"
  value       = aws_lb_target_group.product_service_tg.arn
}

output "cart_service_tg" {
  description = "Target group ARN to register shopping_cart_service ECS tasks"
  value       = aws_lb_target_group.shopping_cart_service_tg.arn
}

output "cca_service_tg" {
  description = "Target group ARN to register cca_service ECS tasks"
  value       = aws_lb_target_group.cca_service_tg.arn
}

output "listener_http_arn" {
  description = "ARN of the HTTP listener"
  value       = aws_lb_listener.http.arn
}