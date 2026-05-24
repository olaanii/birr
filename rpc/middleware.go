package rpc

import (
	"errors"
	"log"
)

// LoggingMiddleware logs all RPC calls
func LoggingMiddleware(handler RPCHandler) RPCHandler {
	return func(params []interface{}) (interface{}, error) {
		log.Printf("RPC call with params: %v", params)
		result, err := handler(params)
		if err != nil {
			log.Printf("RPC call error: %v", err)
		}
		return result, err
	}
}

// RateLimitMiddleware implements rate limiting
func RateLimitMiddleware(maxCalls int) Middleware {
	// Simplified rate limiting
	// In production, use proper rate limiting with time windows
	callCount := 0
	return func(handler RPCHandler) RPCHandler {
		return func(params []interface{}) (interface{}, error) {
			callCount++
			if callCount > maxCalls {
				return nil, errors.New("rate limit exceeded")
			}
			return handler(params)
		}
	}
}

// AuthMiddleware checks for authentication
func AuthMiddleware(apiKey string) Middleware {
	return func(handler RPCHandler) RPCHandler {
		return func(params []interface{}) (interface{}, error) {
			// Authentication is checked in the HTTP handler
			// This middleware can add additional checks
			return handler(params)
		}
	}
}
