# Reference existing IAM role for ECS tasks
data "aws_iam_role" "lab_role" {
  name = "LabRole"
}

resource "aws_ecs_cluster" "main_cluster" {
  name = "${var.service_name}-cluster"
}

# Wire together infrastructure modules
module "network" {
  source         = "./modules/network"
}

module "ecr_product" {
  source            = "./modules/ecr"
  repository_name   = "${var.service_name}-product-service-ecr"
}

module "ecr_product_bad" {
  source            = "./modules/ecr"
  repository_name   = "${var.service_name}-product-service-bad-ecr"
}

module "ecr_cart" {
  source            = "./modules/ecr"
  repository_name   = "${var.service_name}-shopping-cart-service-ecr"
}

module "ecr_cca" {
  source            = "./modules/ecr"
  repository_name   = "${var.service_name}-cca-service-ecr"
}

module "ecr_warehouse" {
  source            = "./modules/ecr"
  repository_name   = "${var.service_name}-warehouse-service-ecr"
}

module "logging" {
  source            = "./modules/logging"
  service_name      = var.service_name
  retention_in_days = var.log_retention_days
}

module "dynamodb" {
  source     = "./modules/dynamodb"
  dynamodb_table_name = var.dynamodb_table_name
}

module "alb" {
  source            = "./modules/alb"
  vpc_id            = module.network.vpc_id
  subnet_ids        = module.network.subnet_ids
  service_name      = var.service_name
  container_port    = var.container_port
}

module "ecs_product" {
  source               = "./modules/ecs"
  service_name         = "${var.service_name}-product-service"
  image                = "${module.ecr_product.repository_url}:latest"
  container_port       = var.container_port
  
  cluster_arn          = aws_ecs_cluster.main_cluster.arn
  vpc_id               = module.network.vpc_id
  subnet_ids    = module.network.subnet_ids 
  execution_role_arn   = data.aws_iam_role.lab_role.arn
  task_role_arn        = data.aws_iam_role.lab_role.arn
  log_group_name       = module.logging.log_group_name
  aws_region           = var.aws_region
  
  alb_sg_id            = module.alb.alb_sg_id
  target_group_arn     = module.alb.product_service_tg 
  
  desired_count        = 2
  environment_variables = [
    { name = "AWS_REGION", value = var.aws_region }
  ]
}

module "ecs_product_bad" {
  source               = "./modules/ecs"
  service_name         = "${var.service_name}-product-service-bad"
  image                = "${module.ecr_product_bad.repository_url}:latest"
  container_port       = var.container_port
  
  cluster_arn          = aws_ecs_cluster.main_cluster.arn
  vpc_id               = module.network.vpc_id
  subnet_ids    = module.network.subnet_ids 
  execution_role_arn   = data.aws_iam_role.lab_role.arn
  task_role_arn        = data.aws_iam_role.lab_role.arn
  log_group_name       = module.logging.log_group_name
  aws_region           = var.aws_region
  
  alb_sg_id            = module.alb.alb_sg_id
  target_group_arn     = module.alb.product_service_tg 
  
  desired_count        = 1
  environment_variables = [
    { name = "AWS_REGION", value = var.aws_region }
  ]
}

module "ecs_cart" {
  source               = "./modules/ecs"
  service_name         = "${var.service_name}-shopping-cart-service"
  image                = "${module.ecr_cart.repository_url}:latest"
  container_port       = var.container_port

  cluster_arn          = aws_ecs_cluster.main_cluster.arn
  vpc_id               = module.network.vpc_id
  subnet_ids    = module.network.subnet_ids 
  execution_role_arn   = data.aws_iam_role.lab_role.arn
  task_role_arn        = data.aws_iam_role.lab_role.arn
  log_group_name       = module.logging.log_group_name
  aws_region           = var.aws_region

  alb_sg_id            = module.alb.alb_sg_id
  target_group_arn     = module.alb.cart_service_tg 
  
  desired_count        = 1
  environment_variables = [
  { name = "AWS_REGION",      value = var.aws_region },
  { name = "CARTS_TABLE",     value = var.dynamodb_table_name }, 
  { name = "CCA_SERVICE_URL", value = "http://${module.alb.alb_dns_name}/credit-card-authorizer/authorize" },
  { name = "RABBITMQ_HOST",   value = module.rabbitmq.rabbitmq_host },
  { name = "RABBITMQ_PORT",   value = "5672" },  
  { name = "RABBITMQ_USER",   value = var.rabbitmq_username },
  { name = "RABBITMQ_PASS",   value = var.rabbitmq_password },
  { name = "ORDERS_QUEUE_NAME", value = var.rabbitmq_queue_name }
  ]
}

module "ecs_warehouse" {
  source         = "./modules/ecs"
  service_name   = "${var.service_name}-warehouse-service"
  image          = "${module.ecr_warehouse.repository_url}:latest"
  container_port = var.container_port

  cluster_arn        = aws_ecs_cluster.main_cluster.arn
  vpc_id             = module.network.vpc_id
  subnet_ids         = module.network.subnet_ids
  execution_role_arn = data.aws_iam_role.lab_role.arn
  task_role_arn      = data.aws_iam_role.lab_role.arn
  log_group_name     = module.logging.log_group_name
  aws_region         = var.aws_region

  desired_count = 1

  environment_variables = [
    { name = "AWS_REGION",          value = var.aws_region },
    { name = "RABBITMQ_HOST",       value = module.rabbitmq.rabbitmq_host },
    { name = "RABBITMQ_PORT",       value = "5672" },
    { name = "RABBITMQ_USER",       value = var.rabbitmq_username },
    { name = "RABBITMQ_PASS",       value = var.rabbitmq_password },
    { name = "ORDERS_QUEUE_NAME",   value = var.rabbitmq_queue_name },
    { name = "WAREHOUSE_WORKERS",   value = "4" },
    { name = "WAREHOUSE_PREFETCH",  value = "16" }
  ]
}


module "ecs_cca" {
  source               = "./modules/ecs"
  service_name         = "${var.service_name}-cca-service"
  image                = "${module.ecr_cca.repository_url}:latest"
  container_port       = var.container_port

  cluster_arn          = aws_ecs_cluster.main_cluster.arn
  vpc_id               = module.network.vpc_id
  subnet_ids    = module.network.subnet_ids
  execution_role_arn   = data.aws_iam_role.lab_role.arn
  task_role_arn        = data.aws_iam_role.lab_role.arn
  log_group_name       = module.logging.log_group_name
  aws_region           = var.aws_region

  alb_sg_id             = module.alb.alb_sg_id
  target_group_arn      = module.alb.cca_service_tg
  
  desired_count        = 1
  environment_variables = [
    { name = "AWS_REGION", value = var.aws_region }
  ]
}
module "rabbitmq" {
  source = "./modules/rabbitmq"
  
  service_name       = var.service_name
  cluster_arn        = aws_ecs_cluster.main_cluster.arn
  vpc_id             = module.network.vpc_id
  vpc_cidr           = module.network.vpc_cidr
  subnet_ids         = module.network.subnet_ids
  execution_role_arn = data.aws_iam_role.lab_role.arn
  task_role_arn      = data.aws_iam_role.lab_role.arn
  log_group_name     = module.logging.log_group_name
  aws_region         = var.aws_region
  
  rabbitmq_username  = var.rabbitmq_username
  rabbitmq_password  = var.rabbitmq_password
}