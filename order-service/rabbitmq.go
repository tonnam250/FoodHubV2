package main

import (
	"encoding/json"
	"log"
	"time"

	"order-service/utils"

	amqp "github.com/rabbitmq/amqp091-go"
)

type MenuPrice struct {
	MenuID int `gorm:"primaryKey"` // ใช้ ID เดียวกับ Menu Service
	Price  int
}

func initRabbitMQConsumer() {
	cb := utils.NewRabbitMQBreaker()
	var conn *amqp.Connection

	log.Println("Order Service: Connecting to RabbitMQ...")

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
		"menu_price_sync",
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
		var data struct {
			MenuID int `json:"menu_id"`
			Price  int `json:"price"`
		}

		// แปลง JSON จากจดหมายเป็น Struct
		if err := json.Unmarshal(d.Body, &data); err != nil {
			log.Printf("Error decoding message: %v", err)
			continue
		}

		// บันทึกลง Order Service โดยใช้ db.save เพราะว่าถ้ามีอยู่แล้วมันจะทำให้ sync
		db.Save(&MenuPrice{
			MenuID: data.MenuID,
			Price:  data.Price,
		})
	}
}
