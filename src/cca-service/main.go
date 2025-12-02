package main

import (
	"log"
	"math/rand"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
)

/********* Models *********/
type AuthRequest struct {
	CreditCardNumber string `json:"credit_card_number" binding:"required"`
}

/********* Errors *********/
type APIError struct {
	Error   string  `json:"error"`
	Message string  `json:"message"`
	Details *string `json:"details,omitempty"`
}

/********* Helpers *********/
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

// ccRegex validates credit card format: 4 groups of 4 digits separated by hyphens
var ccRegex = regexp.MustCompile(`^[0-9]{4}-[0-9]{4}-[0-9]{4}-[0-9]{4}$`)

// POST /credit-card-authorizer/authorize
func authorize(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "INVALID_INPUT", "Invalid JSON body", err.Error())
		return
	}

	// Validate credit card format
	if !ccRegex.MatchString(req.CreditCardNumber) {
		respondErr(c, http.StatusBadRequest, "INVALID_FORMAT", "Credit card number format is invalid", "Must be XXXX-XXXX-XXXX-XXXX")
		return
	}

	// Simulate authorization: 90% success, 10% decline
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	if r.Float64() < 0.1 {
		log.Printf("Declined card ending in %s", req.CreditCardNumber[len(req.CreditCardNumber)-4:])
		respondErr(c, http.StatusPaymentRequired, "PAYMENT_DECLINED", "Payment was declined by card provider")
		return
	}

	log.Printf("Authorized card ending in %s", req.CreditCardNumber[len(req.CreditCardNumber)-4:])
	c.JSON(http.StatusOK, gin.H{
		"status": "Authorized",
	})
}

/********* main *********/

func main() {
	r := gin.Default()
	r.Use(gin.Recovery())

	r.POST("/credit-card-authorizer/authorize", authorize)

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	addr := ":8080"
	log.Printf("Credit Card Authorizer (Mock) listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
