package main

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func publishMenuCreated(menuID uint, price int) {

	// เชื่อม RabbitMQ
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		log.Printf("Failed to connect to RabbitMQ: %v", err)
		return
	}
	defer conn.Close()

	// สร้างช่อง channel
	ch, err := conn.Channel()
	if err != nil {
		log.Printf("Failed to open channel: %v", err)
		return
	}
	defer ch.Close()

	// สร้าง Queue ** ต้องชื่อเดียวกับฝั่งรับ **
	q, err := ch.QueueDeclare(
		"menu_price_sync",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Printf("Failed to declare queue: %v", err)
		return
	}

	// 3. เตรียมข้อมูลเป็น JSON String
	body := fmt.Sprintf(`{"menu_id": %d, "price": %d}`, menuID, price)

	// 4. ส่ง Message เข้าไปใน Queue
	err = ch.Publish(
		"",
		q.Name, // routing key (ส่งเข้าคิวที่ชื่อเดียวกับ q.Name)
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(body),
		})

	if err != nil {
		log.Printf("Failed to publish a message: %v", err)
		return
	}

	fmt.Printf(" [x] Sent Menu Data: ID %d, Price %d\n", menuID, price)
}
