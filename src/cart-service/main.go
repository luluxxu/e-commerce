package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	dynatypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	amqp "github.com/rabbitmq/amqp091-go"
)

/********* Models *********/
type CartItem struct {
	ItemID string `dynamodbav:"item_id" json:"item_id"`
	Qty    int64  `dynamodbav:"qty"     json:"qty"`
	Price  *int64 `dynamodbav:"price"   json:"price,omitempty"`
}

type Cart struct {
	CartID      string              `dynamodbav:"cart_id"     json:"cart_id"`
	CustomerID  string              `dynamodbav:"customer_id" json:"customer_id"`
	Status      string              `dynamodbav:"status"      json:"status"`
	CreatedAt   int64               `dynamodbav:"created_at"  json:"created_at"`
	UpdatedAt   int64               `dynamodbav:"updated_at"  json:"updated_at"`
	TTLEpoch    *int64              `dynamodbav:"ttl_epoch"   json:"ttl_epoch,omitempty"`
	Items       map[string]CartItem `dynamodbav:"items"       json:"items"`
	TotalAmount *int64              `dynamodbav:"total_amount" json:"total_amount,omitempty"`
	Version     *int64              `dynamodbav:"version"      json:"version,omitempty"`
}

type OrderMessage struct {
	OrderID     string              `json:"order_id"`
	CartID      string              `json:"cart_id"`
	CustomerID  string              `json:"customer_id"`
	CreatedAt   int64               `json:"created_at"`
	TotalAmount *int64              `json:"total_amount,omitempty"`
	Items       map[string]CartItem `json:"items"`
}

/********* Requests *********/
type CreateCartReq struct {
	CustomerID string `json:"customer_id" binding:"required"`
}

type AddItemReq struct {
	ItemID string `json:"item_id" binding:"required"`
	Qty    int64  `json:"qty"     binding:"required"`
}

type CheckoutReq struct {
	CreditCardNumber string `json:"credit_card_number" binding:"required"`
}

/********* App deps *********/
type App struct {
	DB              *dynamodb.Client
	Table           string
	CCA_Service_URL string

	MQConn      *amqp.Connection
	OrdersQueue string
}

/********* Errors *********/
// APIError represents a standardized error response
type APIError struct {
	Error   string  `json:"error"`
	Message string  `json:"message"`
	Details *string `json:"details,omitempty"`
}

/********* Helpers *********/
// mustEnv retrieves an environment variable or exits if missing
func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing env %s", k)
	}
	return v
}

func defaultTTLEpoch(now int64) *int64 {
	hours := int64(24)
	if v := os.Getenv("CART_DEFAULT_TTL_HOURS"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			hours = n
		}
	}
	t := now + hours*3600
	return &t
}

func writeAPIError(c *gin.Context, err error, notFoundAs404 bool) {
	if err == nil {
		return
	}

	var cond *dynatypes.ConditionalCheckFailedException
	if notFoundAs404 && errors.As(err, &cond) {
		respondErr(c, http.StatusNotFound, "NOT_FOUND", "Shopping cart not found")
		return
	}

	respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
}

func respondErr(c *gin.Context, status int, code, msg string, details ...string) {
	var d *string
	if len(details) > 0 && details[0] != "" {
		d = &details[0]
	}
	c.JSON(status, APIError{
		Error:   code,
		Message: msg,
		Details: d,
	})
}

// sendOrderToWarehouse publishes an order message to the RabbitMQ queue.
func (a *App) sendOrderToWarehouse(cart Cart) (string, error) {
	if a.MQConn == nil {
		return "", fmt.Errorf("rabbitmq connection is not initialized")
	}

	orderID := uuid.NewString()

	order := OrderMessage{
		OrderID:     orderID,
		CartID:      cart.CartID,
		CustomerID:  cart.CustomerID,
		CreatedAt:   time.Now().Unix(),
		TotalAmount: cart.TotalAmount,
		Items:       cart.Items,
	}

	body, err := json.Marshal(order)
	if err != nil {
		return "", fmt.Errorf("marshal order: %w", err)
	}

	ch, err := a.MQConn.Channel()
	if err != nil {
		return "", fmt.Errorf("open channel: %w", err)
	}
	defer ch.Close()

	// Optional: declare the queue here for safety (should match warehouse-service)
	_, err = ch.QueueDeclare(
		a.OrdersQueue,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		nil,   // args
	)
	if err != nil {
		return "", fmt.Errorf("queue declare: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = ch.PublishWithContext(ctx,
		"",            // exchange (default)
		a.OrdersQueue, // routing key = queue name
		false,         // mandatory
		false,         // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
	if err != nil {
		return "", fmt.Errorf("publish: %w", err)
	}

	log.Printf("Published order %s for cart %s to queue %s", orderID, cart.CartID, a.OrdersQueue)
	return orderID, nil
}

/********* Handlers *********/

// POST /shopping-carts
func (a *App) createCart(c *gin.Context) {
	var req CreateCartReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "INVALID_INPUT", "The provided input data is invalid", err.Error())
		return
	}

	now := time.Now().Unix()
	cart := Cart{
		CartID:     uuid.NewString(),
		CustomerID: req.CustomerID,
		Status:     "OPEN",
		CreatedAt:  now,
		UpdatedAt:  now,
		TTLEpoch:   defaultTTLEpoch(now),
		Items:      map[string]CartItem{},
		Version:    aws.Int64(1),
	}

	item, err := attributevalue.MarshalMap(cart)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", "marshal: "+err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c, 2*time.Second)
	defer cancel()
	_, err = a.DB.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(a.Table),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(cart_id)"),
	})
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", "unmarshal: "+err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"shopping_cart_id": cart.CartID,
	})
}

// POST /shopping-carts/:id/addItem
func (a *App) addItem(c *gin.Context) {
	id := c.Param("id")

	var req AddItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "INVALID_INPUT", "The provided input data is invalid", err.Error())
		return
	}
	if req.Qty <= 0 || req.Qty > 10000 {
		respondErr(c, http.StatusBadRequest, "INVALID_INPUT", "The provided input data is invalid", "qty must be a positive integer and less than 10000")
		return
	}

	// Read cart for optimistic locking
	ctx, cancel := context.WithTimeout(c, 2*time.Second)
	defer cancel()
	out, err := a.DB.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(a.Table),
		Key:       map[string]dynatypes.AttributeValue{"cart_id": &dynatypes.AttributeValueMemberS{Value: id}},
	})
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", "unmarshal: "+err.Error())
		return
	}
	if out.Item == nil {
		respondErr(c, http.StatusNotFound, "NOT_FOUND", "Shopping cart not found")
		return
	}

	var cart Cart
	if err := attributevalue.UnmarshalMap(out.Item, &cart); err != nil {
		respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", "unmarshal: "+err.Error())
		return
	}

	currentVersion := int64(1)
	if cart.Version != nil {
		currentVersion = *cart.Version
	}

	// Prepare update input with optimistic locking
	now := time.Now().Unix()
	updateInput := dynamodb.UpdateItemInput{
		TableName: aws.String(a.Table),
		Key:       map[string]dynatypes.AttributeValue{"cart_id": &dynatypes.AttributeValueMemberS{Value: id}},
		ExpressionAttributeNames: map[string]string{
			"#v": "version",
			"#k": "items",
			"#i": req.ItemID,
		},
		ExpressionAttributeValues: map[string]dynatypes.AttributeValue{
			":now":            &dynatypes.AttributeValueMemberN{Value: strconv.FormatInt(now, 10)},
			":newVersion":     &dynatypes.AttributeValueMemberN{Value: strconv.FormatInt(currentVersion+1, 10)},
			":currentVersion": &dynatypes.AttributeValueMemberN{Value: strconv.FormatInt(currentVersion, 10)},
		},
		ConditionExpression: aws.String("attribute_exists(cart_id) AND #v = :currentVersion"),
		ReturnValues:        dynatypes.ReturnValueNone,
	}

	// Build update expression based on whether item exists
	if _, ok := cart.Items[req.ItemID]; ok {
		// Item exists: increment quantity
		updateInput.UpdateExpression = aws.String("ADD #k.#i.qty :qty SET updated_at = :now, #v = :newVersion")
		updateInput.ExpressionAttributeValues[":qty"] = &dynatypes.AttributeValueMemberN{Value: strconv.FormatInt(req.Qty, 10)}

	} else {
		// Item doesn't exist: add new entry
		newItem := CartItem{
			ItemID: req.ItemID,
			Qty:    req.Qty,
		}
		newItemAV, err := attributevalue.MarshalMap(newItem)
		if err != nil {
			respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", "marshal new item: "+err.Error())
			return
		}
		updateInput.UpdateExpression = aws.String("SET #k.#i = :newItem, updated_at = :now, #v = :newVersion")
		updateInput.ExpressionAttributeValues[":newItem"] = &dynatypes.AttributeValueMemberM{Value: newItemAV}
	}

	// Execute update with optimistic locking
	ctxUpdate, cancelUpdate := context.WithTimeout(c, 2*time.Second)
	defer cancelUpdate()
	_, err = a.DB.UpdateItem(ctxUpdate, &updateInput)

	if err != nil {
		var cond *dynatypes.ConditionalCheckFailedException
		if errors.As(err, &cond) {
			respondErr(c, http.StatusConflict, "CONFLICT", "Cart has been updated by another request, please retry")
			return
		}
		writeAPIError(c, err, true)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /shopping-carts/:id/checkout
func (a *App) checkoutCart(c *gin.Context) {
	id := c.Param("id")

	var req CheckoutReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "INVALID_INPUT", "The provided input data is invalid", err.Error())
		return
	}

	// Read cart from database
	ctx, cancel := context.WithTimeout(c, 2*time.Second)
	defer cancel()
	out, err := a.DB.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(a.Table),
		Key:       map[string]dynatypes.AttributeValue{"cart_id": &dynatypes.AttributeValueMemberS{Value: id}},
	})

	if err != nil {
		respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", "db get: "+err.Error())
		return
	}
	if out.Item == nil {
		respondErr(c, http.StatusNotFound, "NOT_FOUND", "Shopping cart not found")
		return
	}

	var cart Cart
	if err := attributevalue.UnmarshalMap(out.Item, &cart); err != nil {
		respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", "unmarshal: "+err.Error())
		return
	}

	// Authorize credit card via CCA service
	log.Printf("Calling CCA service at %s", a.CCA_Service_URL)
	jsonData, err := json.Marshal(req)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to marshal CCA request", err.Error())
		return
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	// Create request with HTTP Header for ALB routing
	httpReq, err := http.NewRequest("POST", a.CCA_Service_URL, bytes.NewBuffer(jsonData))
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create CCA request", err.Error())
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Service-Type", "cca") // HTTP Header for ALB routing

	resp, err := client.Do(httpReq)
	if err != nil {
		// Network layer error: CCA service unreachable
		respondErr(c, http.StatusInternalServerError, "CCA_ERROR", "Failed to contact credit card authorizer", err.Error())
		return
	}
	defer resp.Body.Close()

	// Handle application layer errors
	if resp.StatusCode == http.StatusPaymentRequired {
		respondErr(c, http.StatusPaymentRequired, "PAYMENT_DECLINED", "Payment was declined by the card provider")
		return
	}

	if resp.StatusCode != http.StatusOK {
		respondErr(c, http.StatusInternalServerError, "CCA_ERROR",
			fmt.Sprintf("Credit card authorizer returned an error status: %d", resp.StatusCode))
		return
	}

	log.Println("Payment AUTHORIZED by CCA service")

	// Send order to warehouse
	orderID, err := a.sendOrderToWarehouse(cart)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "WAREHOUSE_ERROR", "Failed to send order to warehouse", err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id": orderID,
	})
}

/********* main *********/

func main() {
	table := mustEnv("CARTS_TABLE")
	region := mustEnv("AWS_REGION")
	ccaURL := os.Getenv("CCA_SERVICE_URL")

	host := mustEnv("RABBITMQ_HOST")
	port := mustEnv("RABBITMQ_PORT")
	user := mustEnv("RABBITMQ_USER")
	pass := mustEnv("RABBITMQ_PASS")
	ordersQueue := mustEnv("ORDERS_QUEUE_NAME")
	rabbitURL := fmt.Sprintf("amqp://%s:%s@%s:%s/", user, pass, host, port)
	log.Printf("Connecting to RabbitMQ at %s", rabbitURL)

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		log.Fatalf("load aws cfg: %v", err)
	}

	mqConn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("failed to connect to RabbitMQ: %v", err)
	}
	defer mqConn.Close()

	app := &App{
		DB:              dynamodb.NewFromConfig(cfg),
		Table:           table,
		CCA_Service_URL: ccaURL,
		MQConn:          mqConn,
		OrdersQueue:     ordersQueue,
	}

	r := gin.Default()
	r.Use(gin.Recovery())

	carts := r.Group("/shopping-carts")
	{
		carts.POST("", app.createCart)
		carts.POST("/:id/addItem", app.addItem)
		carts.POST("/:id/checkout", app.checkoutCart)
	}

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	addr := ":8080"
	log.Printf("Shopping Cart Service listening on %s (region=%s, table=%s)", addr, region, table)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
