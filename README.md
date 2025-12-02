# CS6650 Microservice Project (HW10)

This repository contains the Go microservices, Terraform infrastructure, and deployment scripts for a multi-service e-commerce application on AWS, as required by the assignment  .

(Group report)[https://docs.google.com/document/d/1IpHWm1heGCVUxYm8HcTi2e2rAg_-msWEHArSgBmsT7o/edit?usp=sharing]

## Component Overview

### Go Microservices (in src/):

**product-service**: The "Good" Product Service. It serves product data from memory. 

**shopping-cart-service**: Handles all cart logic (create, add item) and the main checkout workflow, which calls other services (CCA and RabbitMQ). 

**cca-service**: A Mock Credit Card Authorizer that randomly approves (90%) or declines (10%) transactions. 

**product-service-bad**: The "Bad" Product Service. This service is specifically designed to fail its health check 50% of the time to demonstrate ALB health management. 

### Terraform Infrastructure (in terraform/):

**modules/alb/**: A reusable module that creates the Application Load Balancer, 3 separate Target Groups (for Product, Cart, CCA), and the path-based routing rules (*product*, *shopping-cart*, etc.).  

**modules/ecs/**: A reusable module for deploying a single microservice to ECS Fargate.  

**main.tf (Root)**: The main Terraform file that provisions all shared resources (like the ECS Cluster) and calls the ecs module 4 times and the ecr module 4 times—once for each service.  

**Default credentials:**
- Username: `admin`
- Password: `admin123` (or set your own with `export TF_VAR_rabbitmq_password='YourPassword'`)

### Deployment & Testing:

**upload.sh**: A shell script to build and push all 4 service images to their respective ECR repositories. **Every one should set their own account number.**

**locustfile.py**: A load testing script for Locust to test the POST /product endpoint. 

```
Project Structure

├── terraform/
│   ├── modules/
│   │   ├── alb/         
│   │   ├── dynamodb/    
│   │   ├── ecr/       
│   │   ├── ecs/          
│   │   ├── logging/     
│   │   └── network/     
│   ├── main.tf         
│   ├── outputs.tf     
│   ├── provider.tf    
│   ├── variables.tf   
│   └── ...             
├── src/
│   ├── product-service/      
│   │   ├── main.go
│   │   ├── go.mod
│   │   └── Dockerfile
│   ├── shopping-cart-service/ 
│   │   ├── main.go
│   │   ├── go.mod
│   │   └── Dockerfile
│   ├── cca-service/           
│   │   ├── main.go
│   │   ├── go.mod
│   │   └── Dockerfile
│   └── product-service-bad/   
│       ├── main.go
│       ├── go.mod
│       └── Dockerfile
├── tests/
│   ├── checkout_load_test.py    # Load test for checkout (200k messages)
│   ├── locustfile.py            # Load test for product service
│   └── test_shopping_cart.sh    # Functional test for shopping cart flow          
├── build-push-all.sh         
├── .gitignore
├── go.work
└── README.md                  
```

## How to Deploy (AWS)

### Prerequisites
- AWS CLI installed and configured
- Terraform installed
- Docker installed (for building images)
- Valid AWS credentials (AWS Academy/Learner Lab)

### Step 1: Configure Terraform

Review `terraform/main.tf` and `terraform/modules/`. Ensure all variables (like `var.aws_region`, IAM roles, etc.) are correct for your environment. Make sure your ECR repository names in `main.tf` are all lowercase to avoid AWS errors.

### Step 2: Set Environment Variables
```bash
cd terraform

# Set RabbitMQ password (optional - default is admin123)
export TF_VAR_rabbitmq_password='YourSecurePassword'

# Set RabbitMQ host placeholder (required for first apply)
export TF_VAR_rabbitmq_host='placeholder'
```

### Step 3: Deploy Infrastructure (First Pass)
```bash
terraform init
terraform plan
terraform apply -auto-approve
```
This creates:
- ECS Cluster
- Application Load Balancer with 3 Target Groups
- 4 ECR repositories
- DynamoDB table
- RabbitMQ service on ECS
- CloudWatch log groups
- All necessary security groups and networking

### Step 4: Get RabbitMQ Private IP

Wait 30 seconds for the RabbitMQ task to fully start, then run:
```bash
aws ecs describe-tasks \
  --cluster cs6650l2-hw10-cluster \
  --tasks $(aws ecs list-tasks --cluster cs6650l2-hw10-cluster --service-name cs6650l2-hw10-rabbitmq --query 'taskArns[0]' --output text) \
  --query 'tasks[0].attachments[0].details[?name==`privateIPv4Address`].value' \
  --output text
```

Copy the IP address (e.g., `172.31.45.123`)

### Step 5: Update with RabbitMQ IP (Second Pass)
```bash
export TF_VAR_rabbitmq_host='172.31.45.123'  # Use the IP from Step 4
terraform apply
```
### Step 6: Verify RabbitMQ Management Console (Optional)

Get the RabbitMQ public IP:
```bash
aws ec2 describe-network-interfaces \
  --network-interface-ids $(aws ecs describe-tasks \
    --cluster cs6650l2-hw10-cluster \
    --tasks $(aws ecs list-tasks --cluster cs6650l2-hw10-cluster --service-name cs6650l2-hw10-rabbitmq --query 'taskArns[0]' --output text) \
    --query 'tasks[0].attachments[0].details[?name==`networkInterfaceId`].value' \
    --output text) \
  --query 'NetworkInterfaces[0].Association.PublicIp' \
  --output text
```

Visit `http://<PUBLIC_IP>:15672` in your browser:
- Username: `admin`
- Password: (whatever you set in Step 2, default is `admin123`)


**Build & Push Images:**

From the project root directory, run the build script:

```
cd src
./update.sh
```

This will build all 4 Go services and push their images to the ECR repos created by Terraform.

**Redeploy Services:**

The ECS services created in Step 2 failed because their ECR repos were empty. Now that the images are pushed, you must force ECS to pull the new images.
