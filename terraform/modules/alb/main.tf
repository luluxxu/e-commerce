resource "aws_lb" "app_alb" {
  name               = "${var.service_name}-alb"
  internal           = false
  load_balancer_type = "application"
  security_groups    = [aws_security_group.alb_sg.id]
  subnets            = var.subnet_ids

  enable_deletion_protection = false
  idle_timeout               = 60
}

resource "aws_security_group" "alb_sg" {
  name   = "${var.service_name}-alb-sg"
  vpc_id = var.vpc_id

  ingress {
    from_port   = 80
    to_port     = 80
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_lb_target_group" "ecs_tg" {
  name     = "${var.service_name}-tg"
  port     = var.container_port
  protocol = "HTTP"
  vpc_id   = var.vpc_id
  target_type = "ip"

  lifecycle {
    create_before_destroy = true
  }

  health_check {
    path                = "/health"
    matcher             = "200"
    interval            = 30
    timeout             = 5
    healthy_threshold   = 2
    unhealthy_threshold = 2
  }
}

# Target group for Product Service
resource "aws_lb_target_group" "product_service_tg" {
  name        = "${var.service_name}-product-service-tg"
  port        = var.container_port
  protocol    = "HTTP"
  vpc_id      = var.vpc_id
  target_type = "ip" 

  health_check {
    path    = "/health" 
    matcher = "200"
  }
}

# Target group for Shopping Cart Service
resource "aws_lb_target_group" "shopping_cart_service_tg" {
  name        = "${var.service_name}-shopping-cart-tg"
  port        = var.container_port
  protocol    = "HTTP"
  vpc_id      = var.vpc_id
  target_type = "ip"

  health_check {
    path    = "/health"
    matcher = "200"
  }
}

# Target group for Credit Card Authorizer Service
resource "aws_lb_target_group" "cca_service_tg" {
  name        = "${var.service_name}-cca-service-tg"
  port        = var.container_port
  protocol    = "HTTP"
  vpc_id      = var.vpc_id
  target_type = "ip"

  health_check {
    path    = "/health"
    matcher = "200"
  }
}

resource "aws_lb_listener" "http" {
  load_balancer_arn = aws_lb.app_alb.arn
  port              = 80
  protocol          = "HTTP"

  default_action {
    type = "fixed-response"
    fixed_response {
      content_type = "text/plain"
      message_body = "404: Not Found (No route matched)"
      status_code  = "404"
    }
  }
}

# Listener rule for Product Service with HTTP Header (higher priority)
resource "aws_lb_listener_rule" "product_rule_with_header" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 10

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.product_service_tg.arn
  }

  condition {
    path_pattern {
      values = ["*product*"]
    }
  }

  # HTTP Header routing condition
  condition {
    http_header {
      http_header_name = "X-Service-Type"
      values           = ["product"]
    }
  }
}

# Fallback rule for Product Service (path-based only, lower priority)
resource "aws_lb_listener_rule" "product_rule_fallback" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 11

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.product_service_tg.arn
  }

  condition {
    path_pattern {
      values = ["*product*"]
    }
  }
}

# Listener rule for Shopping Cart Service with HTTP Header (higher priority)
resource "aws_lb_listener_rule" "cart_rule_with_header" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 20

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.shopping_cart_service_tg.arn
  }

  condition {
    path_pattern {
      values = ["*shopping-cart*"]
    }
  }

  # HTTP Header routing condition
  condition {
    http_header {
      http_header_name = "X-Service-Type"
      values           = ["shopping-carts", "shopping-cart", "cart"]
    }
  }
}

# Fallback rule for Shopping Cart Service (path-based only, lower priority)
resource "aws_lb_listener_rule" "cart_rule_fallback" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 21

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.shopping_cart_service_tg.arn
  }

  condition {
    path_pattern {
      values = ["*shopping-cart*"]
    }
  }
}

# Listener rule for Credit Card Authorizer Service with HTTP Header (higher priority)
resource "aws_lb_listener_rule" "cca_rule_with_header" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 30

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.cca_service_tg.arn
  }

  condition {
    path_pattern {
      values = ["*credit-card-authorizer*"]
    }
  }

  # HTTP Header routing condition
  condition {
    http_header {
      http_header_name = "X-Service-Type"
      values           = ["cca", "credit-card"]
    }
  }
}

# Fallback rule for Credit Card Authorizer Service (path-based only, lower priority)
resource "aws_lb_listener_rule" "cca_rule_fallback" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 31

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.cca_service_tg.arn
  }

  condition {
    path_pattern {
      values = ["*credit-card-authorizer*"]
    }
  }
}