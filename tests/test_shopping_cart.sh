#!/bin/bash

# Shopping Cart Flow Test Script
# Usage: ./test_shopping_cart.sh [ALB_DNS_NAME]

# Set ALB DNS (from parameter or environment variable)
ALB_DNS=${1:-${ALB_DNS:-"cs6650l2-hw10-alb-293131647.us-west-2.elb.amazonaws.com"}}

echo "=========================================="
echo "Testing Shopping Cart Flow"
echo "ALB DNS: $ALB_DNS"
echo "=========================================="
echo ""

# Color output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 1. Create shopping cart
echo -e "${YELLOW}Step 1: Creating Shopping Cart...${NC}"
CART_RESPONSE=$(curl -s -X POST "http://${ALB_DNS}/shopping-carts" \
  -H "Content-Type: application/json" \
  -H "X-Service-Type: shopping-carts" \
  -d '{"customer_id": "customer_12345"}')

echo "Response: $CART_RESPONSE"

# Extract shopping_cart_id
CART_ID=$(echo $CART_RESPONSE | grep -o '"shopping_cart_id":"[^"]*' | cut -d'"' -f4)

if [ -z "$CART_ID" ]; then
  echo -e "${RED}❌ Failed to create cart${NC}"
  exit 1

echo -e "${GREEN}✅ Cart created successfully!${NC}"
echo "Cart ID: $CART_ID"
echo ""

# 2. Add items to cart
echo -e "${YELLOW}Step 2: Adding items to cart...${NC}"

# Add first item
echo "Adding product 101 (quantity: 2)..."
ADD_ITEM_RESPONSE1=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "http://${ALB_DNS}/shopping-carts/${CART_ID}/addItem" \
  -H "Content-Type: application/json" \
  -H "X-Service-Type: shopping-carts" \
  -d '{"item_id": "101", "qty": 2}')

HTTP_CODE1=$(echo "$ADD_ITEM_RESPONSE1" | grep "HTTP_CODE" | cut -d: -f2)
if [ "$HTTP_CODE1" = "204" ]; then
  echo -e "${GREEN}✅ Item 101 added successfully${NC}"
else
  echo -e "${RED}❌ Failed to add item 101 (HTTP $HTTP_CODE1)${NC}"
  echo "Response: $ADD_ITEM_RESPONSE1"
fi

# Add second item
echo "Adding product 202 (quantity: 1)..."
ADD_ITEM_RESPONSE2=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "http://${ALB_DNS}/shopping-carts/${CART_ID}/addItem" \
  -H "Content-Type: application/json" \
  -H "X-Service-Type: shopping-carts" \
  -d '{"item_id": "202", "qty": 1}')

HTTP_CODE2=$(echo "$ADD_ITEM_RESPONSE2" | grep "HTTP_CODE" | cut -d: -f2)
if [ "$HTTP_CODE2" = "204" ]; then
  echo -e "${GREEN}✅ Item 202 added successfully${NC}"
else
  echo -e "${RED}❌ Failed to add item 202 (HTTP $HTTP_CODE2)${NC}"
  echo "Response: $ADD_ITEM_RESPONSE2"
fi

echo ""

# 3. Checkout
echo -e "${YELLOW}Step 3: Checking out cart...${NC}"
CHECKOUT_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "http://${ALB_DNS}/shopping-carts/${CART_ID}/checkout" \
  -H "Content-Type: application/json" \
  -H "X-Service-Type: shopping-carts" \
  -d '{"credit_card_number": "1234-5678-9012-3456"}')

HTTP_CODE=$(echo "$CHECKOUT_RESPONSE" | grep "HTTP_CODE" | cut -d: -f2)
RESPONSE_BODY=$(echo "$CHECKOUT_RESPONSE" | sed '/HTTP_CODE/d')

echo "Response: $RESPONSE_BODY"
echo "HTTP Code: $HTTP_CODE"

if [ "$HTTP_CODE" = "200" ]; then
  ORDER_ID=$(echo $RESPONSE_BODY | grep -o '"order_id":"[^"]*' | cut -d'"' -f4)
  echo -e "${GREEN}✅ Checkout successful!${NC}"
  echo "Order ID: $ORDER_ID"
elif [ "$HTTP_CODE" = "402" ]; then
  echo -e "${YELLOW}⚠️  Payment declined (expected ~10% of the time)${NC}"
else
  echo -e "${RED}❌ Checkout failed (HTTP $HTTP_CODE)${NC}"
fi

echo ""
echo "=========================================="
echo "Test completed!"
echo "=========================================="

