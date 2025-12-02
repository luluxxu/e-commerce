package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

/********* Models *********/

// Product defines the product structure in API spec
type Product struct {
	ProductID    int32  `json:"product_id" binding:"required,min=1"`
	SKU          string `json:"sku" binding:"required,min=1,max=100"`
	Manufacturer string `json:"manufacturer" binding:"required,min=1,max=200"`
	CategoryID   int32  `json:"category_id" binding:"required,min=1"`
	Weight       int32  `json:"weight" binding:"required,min=0"`
	SomeOtherID  int32  `json:"some_other_id" binding:"required,min=1"`
}

// Store is a thread-safe in-memory data store
type Store struct {
	mu       sync.RWMutex
	products map[int32]Product // Use ProductID as key
}

/********* Errors *********/

// APIError represents a standardized error response
type APIError struct {
	Error   string  `json:"error"`
	Message string  `json:"message"`
	Details *string `json:"details,omitempty"`
}

/********* Helpers *********/

// respondErr sends a standardized JSON error response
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

// NewStore initializes the in-memory store with sample data
func NewStore() *Store {
	s := &Store{products: make(map[int32]Product)}

	s.products[101] = Product{101, "APL-IPH14-128BLK", "Apple Inc.", 1, 172, 10001}
	s.products[202] = Product{202, "SNY-WH1000XM5-BLK", "Sony Corporation", 2, 250, 10002}
	s.products[303] = Product{303, "LGOLED-C3-55IN", "LG Electronics", 3, 14500, 10003}
	s.products[404] = Product{404, "AMZ-KNDLPW-2023", "Amazon Devices", 4, 182, 10004}

	return s
}

/********* Handlers *********/

// GET /products/:productId
// Retrieve a single product.
func (s *Store) getProduct(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", fmt.Sprintf("unexpected error: %v", r))
		}
	}()

	idParam := c.Param("productId")
	id64, err := strconv.ParseInt(idParam, 10, 32)
	if err != nil || id64 < 1 {
		respondErr(c, http.StatusBadRequest, "INVALID_INPUT", "productId must be a positive integer")
		return
	}

	id := int32(id64)

	s.mu.RLock()
	defer s.mu.RUnlock()

	if p, ok := s.products[id]; ok {
		c.JSON(http.StatusOK, p)
		return
	}
	respondErr(c, http.StatusNotFound, "NOT_FOUND", "Product not found")
}

// POST /product
// Create a new product
func (s *Store) createProduct(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			respondErr(c, http.StatusInternalServerError, "INTERNAL_ERROR", fmt.Sprintf("unexpected error: %v", r))
		}
	}()

	var body Product
	if err := c.ShouldBindJSON(&body); err != nil {
		respondErr(c, http.StatusBadRequest, "INVALID_INPUT", "Invalid JSON body or missing required fields", err.Error())
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if product already exists
	if _, ok := s.products[body.ProductID]; ok {
		respondErr(c, http.StatusInternalServerError, "CONFLICT", "Product with this ID already exists")
		return
	}

	// Store new product
	s.products[body.ProductID] = body

	c.JSON(http.StatusCreated, gin.H{
		"product_id": body.ProductID,
	})
}

/********* main *********/

func main() {
	// Initialize in-memory store
	store := NewStore()

	r := gin.Default()
	r.Use(gin.Recovery())

	r.GET("/products/:productId", store.getProduct)
	r.POST("/product", store.createProduct)

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	addr := ":8080"
	log.Printf("Product Service listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
