# tests/checkout_load_test.py
from locust import FastHttpUser, task, between
import random

ALB_HOST = "http://cs6650l2-hw10-alb-293131647.us-west-2.elb.amazonaws.com"

CART_HEADERS = {
    "X-Service-Type": "shopping-cart",
    "Content-Type": "application/json"
}

PRODUCT_IDS = [str(i) for i in range(1, 1001)]


class CheckoutLoadTestUser(FastHttpUser):
    """Simplified checkout flow - always checkout"""
    wait_time = between(0, 0)
    host = ALB_HOST

    def on_start(self):
        """Create initial cart"""
        self.cart_id = None
        self.create_cart()

    def create_cart(self):
        """Create a new shopping cart"""
        with self.client.post(
            "/shopping-carts",
            json={"customer_id": f"customer_{random.randint(1000, 999999)}"},
            headers=CART_HEADERS,
            name="POST /shopping-carts",
            catch_response=True
        ) as response:
            if response.status_code == 201:
                try:
                    data = response.json()
                    self.cart_id = data.get("shopping_cart_id")
                    response.success()
                except:
                    response.failure("No cart ID")
            else:
                response.failure(f"Status {response.status_code}")

    def add_item(self, item_id, qty):
        """Add item to cart"""
        if not self.cart_id:
            return
        
        with self.client.post(
            f"/shopping-carts/{self.cart_id}/addItem",
            json={"item_id": item_id, "qty": qty},
            headers=CART_HEADERS,
            name="POST /shopping-carts/{id}/addItem",
            catch_response=True
        ) as response:
            if response.status_code in [200, 201, 204]:
                response.success()
            else:
                response.failure(f"Status {response.status_code}")

    def checkout(self):
        """Checkout cart"""
        if not self.cart_id:
            return
        
        cc = f"{random.randint(1000,9999)}-{random.randint(1000,9999)}-{random.randint(1000,9999)}-{random.randint(1000,9999)}"
        
        with self.client.post(
            f"/shopping-carts/{self.cart_id}/checkout",
            json={"credit_card_number": cc},
            headers=CART_HEADERS,
            name="POST /shopping-carts/{id}/checkout",
            catch_response=True
        ) as response:
            if response.status_code in [200, 402]:
                response.success()
            else:
                response.failure(f"Status {response.status_code}")

    @task
    def complete_checkout_flow(self):
        """Complete flow: create cart → add items → checkout"""
        # Create cart if needed
        if not self.cart_id:
            self.create_cart()
            if not self.cart_id:
                return
        
        # Add 1-3 items
        num_items = random.randint(1, 3)
        for _ in range(num_items):
            self.add_item(random.choice(PRODUCT_IDS), random.randint(1, 5))
        
        # Always checkout
        self.checkout()
        
        # Create new cart for next iteration
        self.cart_id = None
        self.create_cart()