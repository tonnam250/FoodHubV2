package main

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"user-service/utils"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

func initRabbitMQConsumer() {
	cb := utils.NewCircuitBreaker()
	var conn *amqp.Connection

	log.Println("User Service: Connecting to RabbitMQ...")

	for {
		result, err := cb.Execute(func() (any, error) {
			return amqp.Dial(os.Getenv("RABBITMQ_URL"))
		})

		if err != nil {
			log.Printf("RabbitMQ Connection Issue: %v. Retrying in 5s...", err)
			time.Sleep(5 * time.Second)
			continue
		}

		conn = result.(*amqp.Connection)
		log.Println("User Service: Successfully connected to RabbitMQ!")
		break
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}

	// แก้ชื่อ Queue ให้ตรงกับที่ Auth Service ส่งมา
	q, err := ch.QueueDeclare(
		"user_registered", // ชื่อคิวที่สื่อความหมาย
		true, false, false, false, nil,
	)

	msg, err := ch.Consume(q.Name, "", true, false, false, false, nil)

	log.Println("User Service: Waiting for new user registrations...")

	for d := range msg {
		// ใช้ Struct มารองรับข้อมูล JSON ที่ส่งมา
		var data struct {
			ID       uuid.UUID `json:"user_id"`
			Name     string    `json:"name"`
			Username string    `json:"username"`
			Email    string    `json:"email"`
			Phone    string    `json:"phone"`
		}

		if err := json.Unmarshal(d.Body, &data); err != nil {
			log.Printf("Error decoding message: %v", err)
			continue
		}

		log.Printf("User Service: Creating profile for ID: %s", data.ID)

		// บันทึกลงตาราง Profile (ของ User Service)
		// สมมติว่าใน User Service คุณมี Model ชื่อ UserProfile
		newProfile := User{
			ID:       data.ID,
			Name:     data.Name,
			Username: data.Username,
			Email:    data.Email,
			Phone:    data.Phone,
		}

		if err := db.Create(&newProfile).Error; err != nil {
			log.Printf("Failed to save user profile: %v", err)
			continue
		}

		log.Printf("Profile for %s created successfully!", data.Name)
	}
}
