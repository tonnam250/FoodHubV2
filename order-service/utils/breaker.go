package utils

import (
	"time"

	"github.com/sony/gobreaker" // ต้อง go get github.com/sony/gobreaker
)

func NewRabbitMQBreaker() *gobreaker.CircuitBreaker {
	settings := gobreaker.Settings{
		Name:        "RabbitMQ-Breaker",
		MaxRequests: 3,
		Interval:    10 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			// ถ้าพังติดต่อกัน 3 ครั้ง ให้ตัดวงจร (Open)
			return counts.ConsecutiveFailures > 3
		},
	}
	return gobreaker.NewCircuitBreaker(settings)
}
