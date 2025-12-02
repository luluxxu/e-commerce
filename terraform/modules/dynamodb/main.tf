resource "aws_dynamodb_table" "carts" {
  name         = var.dynamodb_table_name
  billing_mode = "PAY_PER_REQUEST"         
  hash_key     = "cart_id"

  attribute {
    name = "cart_id"
    type = "S"
  }

  point_in_time_recovery { 
    enabled = true 
  } 

  server_side_encryption { 
    enabled = true 
  }

  tags = { 
    Name = var.dynamodb_table_name 
  }
}