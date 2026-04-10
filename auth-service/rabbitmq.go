package main

import (
	"encoding/json"
	"os"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

func publishUserCreated(userID uuid.UUID, name, phone, email, username string) error {
	rabbitURL := os.Getenv("RABBITMQ_URL")

	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("user_registered", true, false, false, false, nil)
	if err != nil {
		return err
	}

	payload := map[string]any{
		"user_id":  userID,
		"name":     name,
		"phone":    phone,
		"email":    email,
		"username": username,
	}

	body, _ := json.Marshal(payload)

	return ch.Publish("", q.Name, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}
