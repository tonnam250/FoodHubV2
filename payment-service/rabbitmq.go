package main

import (
	"encoding/json"
	"log"
	"time"

	"payment-service/utils"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type OrderCreatedEvent struct {
	OrderID uuid.UUID `json:"order_id"`
	Amount  int       `json:"amount"`
	UserID  uuid.UUID `json:"user_id"`
}

func initRabbitMQConsumer() {
	cb := utils.NewRabbitMQBreaker()
	var conn *amqp.Connection

	log.Println("Payment Service: Connecting to RabbitMQ...")

	for {
		result, err := cb.Execute(func() (interface{}, error) {
			return amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
		})

		if err != nil {
			log.Printf("RabbitMQ Connection Issue: %v. Retrying in 5s...", err)

			time.Sleep(5 * time.Second)
			continue // วนกลับไปหา Breaker ใหม่ (รอจังหวะมันเปลี่ยนเป็น Half-Open)
		}

		// ถ้าผ่าน err มาได้ แปลว่า Breaker กลับมาเป็น Closed (สำเร็จ!)
		conn = result.(*amqp.Connection)
		log.Println("Successfully connected to RabbitMQ!")
		break
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}

	q, err := ch.QueueDeclare(
		"order_created",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	msg, err := ch.Consume(
		q.Name,
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	log.Println("Order Service: Waiting for menu price updates.")
	for d := range msg {
		var data OrderCreatedEvent // ใช้ Struct ใหม่ที่เราเพิ่งสร้าง

		if err := json.Unmarshal(d.Body, &data); err != nil {
			log.Printf("Error decoding message: %v", err)
			continue
		}

		log.Printf("💳 Payment Service: Processing payment for Order ID: %s, Amount: %d", data.OrderID, data.Amount)

		// 1. จำลองการจ่ายเงิน (Mock)
		paymentStatus := "success"

		// 2. บันทึกลงตาราง Payments ใน DB ของ Payment Service
		paymentRecord := Payment{
			OrderID:       data.OrderID,
			Amount:        data.Amount,
			Status:        paymentStatus,
			TransactionID: "TXN-" + time.Now().Format("20060102150405"),
		}

		if err := db.Create(&paymentRecord).Error; err != nil {
			log.Printf("Failed to save payment: %v", err)
			continue
		}

		// 3. ส่งสถานะกลับไปบอก Order Service (เดี๋ยวเราต้องสร้างฟังก์ชันนี้เพิ่ม)
		publishPaymentStatus(data.OrderID, paymentStatus)
	}
}

func publishPaymentStatus(orderID uuid.UUID, status string) {
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		log.Printf("Failed to connect to RabbitMQ for publishing: %v", err)
		return
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Printf("Failed to open channel for publishing: %v", err)
		return
	}
	defer ch.Close()

	// ประกาศคิวที่ Order Service รอฟังอยู่
	q, _ := ch.QueueDeclare("payment_status", true, false, false, false, nil)

	body, _ := json.Marshal(map[string]interface{}{
		"order_id": orderID,
		"status":   status,
	})

	err = ch.Publish(
		"",     // exchange
		q.Name, // routing key
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		log.Printf("Failed to publish payment status: %v", err)
	} else {
		log.Printf("Published payment status [%s] for Order: %s", status, orderID)
	}
}
