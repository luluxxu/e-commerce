# tests/load/locustfile.py
from locust import FastHttpUser, task, between

PRODUCT_ID = 101

def do_get(client):
    # Add HTTP Header for ALB routing
    headers = {"X-Service-Type": "product"}
    client.get(f"/products/{PRODUCT_ID}", name="/products/{id}", headers=headers)

class ProductFastHttpUser(FastHttpUser):
    """
    Uses geventhttpclient with keep-alive/connection pooling.
    Better raw throughput, fewer features.
    """
    wait_time = between(0.2, 0.5)
    host = "http://cs6650l2-hw10-alb-1137927852.us-west-2.elb.amazonaws.com"

    @task(3)
    def get_product(self):
        do_get(self.client)