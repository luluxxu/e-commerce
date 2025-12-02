output "rabbitmq_host" {
  value = aws_lb.rabbitmq_nlb.dns_name
}