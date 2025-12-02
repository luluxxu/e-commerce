package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

/********* Models *********/

// CartItem matches what Cart Service sends in the order message.
// We only care about ItemID (product ID) and Qty.
type CartItem struct {
	ItemID string `json:"item_id"`
	Qty    int64  `json:"qty"`
}

type OrderMessage struct {
	OrderID     string              `json:"order_id"`
	CartID      string              `json:"cart_id"`
	CustomerID  string              `json:"customer_id"`
	CreatedAt   int64               `json:"created_at"`
	TotalAmount *int64              `json:"total_amount,omitempty"`
	Items       map[string]CartItem `json:"items"`
}

/********* Helpers *********/

func mustEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("missing required env var: %s", key)
	}
	return val
}

func intEnv(key string, def int) int {
	val := os.Getenv(key)
	if val == "" {
		return def
	}
	n, err := strconv.Atoi(val)
	if err != nil || n <= 0 {
		log.Printf("invalid %s=%q, using default=%d", key, val, def)
		return def
	}
	return n
}

/********* Stats (thread-safe) *********/

var (
	totalOrders uint64

	mu                sync.Mutex
	productQuantities = make(map[string]int64) // productID -> total qty
)

func addOrderStats(order OrderMessage) {
	atomic.AddUint64(&totalOrders, 1)

	mu.Lock()
	defer mu.Unlock()
	for _, item := range order.Items {
		productQuantities[item.ItemID] += item.Qty
	}
}

/********* Consumer Logic *********/

func processDelivery(d amqp.Delivery) {
	var order OrderMessage
	if err := json.Unmarshal(d.Body, &order); err != nil {
		// Malformed message: log and ack so it doesn't poison the queue
		log.Printf("warehouse: failed to decode message: %v", err)
		if err := d.Ack(false); err != nil {
			log.Printf("warehouse: ack error after decode failure: %v", err)
		}
		return
	}

	addOrderStats(order)

	if err := d.Ack(false); err != nil {
		log.Printf("warehouse: failed to ack message: %v", err)
	}
}

/********* main *********/

func main() {
	host := mustEnv("RABBITMQ_HOST")
	port := mustEnv("RABBITMQ_PORT")
	user := mustEnv("RABBITMQ_USER")
	pass := mustEnv("RABBITMQ_PASS")
	queueName := mustEnv("ORDERS_QUEUE_NAME")

	rabbitURL := "amqp://" + user + ":" + pass + "@" + host + ":" + port + "/"

	workerCount := intEnv("WAREHOUSE_WORKERS", 4)
	prefetch := intEnv("WAREHOUSE_PREFETCH", workerCount*4)

	log.Printf("Warehouse starting with workers=%d, prefetch=%d, queue=%s", workerCount, prefetch, queueName)

	// Connect to RabbitMQ
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("warehouse: failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("warehouse: failed to open channel: %v", err)
	}
	defer ch.Close()

	// Declare the queue in case it doesn't exist yet
	_, err = ch.QueueDeclare(
		queueName,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		nil,   // args
	)
	if err != nil {
		log.Fatalf("warehouse: failed to declare queue: %v", err)
	}

	// Set QoS / prefetch
	if err := ch.Qos(prefetch, 0, false); err != nil {
		log.Fatalf("warehouse: failed to set QoS: %v", err)
	}

	msgs, err := ch.Consume(
		queueName,
		"warehouse-consumer", // consumer tag
		false,                // autoAck (false = manual ack)
		false,                // exclusive
		false,                // noLocal
		false,                // noWait
		nil,                  // args
	)
	if err != nil {
		log.Fatalf("warehouse: failed to start consuming: %v", err)
	}

	// Context for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	// Start worker goroutines
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			log.Printf("warehouse worker %d started", id)
			for {
				select {
				case <-ctx.Done():
					log.Printf("warehouse worker %d stopping (context done)", id)
					return
				case d, ok := <-msgs:
					if !ok {
						log.Printf("warehouse worker %d: msgs channel closed", id)
						return
					}
					processDelivery(d)
				}
			}
		}(i + 1)
	}

	log.Println("Warehouse is consuming messages...")
	<-ctx.Done() // wait for signal

	log.Println("Warehouse shutting down, waiting for workers to finish...")
	// Give workers a bit of time to drain messages still in the channel
	// (optional small grace sleep)
	time.Sleep(1 * time.Second)
	wg.Wait()

	// Print final stats
	total := atomic.LoadUint64(&totalOrders)
	log.Printf("Warehouse final stats: total orders processed = %d", total)

	// We intentionally do NOT print per-product counts to avoid huge logs,
	// but you could uncomment this if you want it for debug:
	/*
		mu.Lock()
		for productID, qty := range productQuantities {
			log.Printf("Product %s total qty = %d", productID, qty)
		}
		mu.Unlock()
	*/

	log.Println("Warehouse stopped cleanly")
}
