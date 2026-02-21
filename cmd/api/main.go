package main

import (
	"log"
	"time"

	"payment-project/internal/config"
	"payment-project/internal/messaging"
	"payment-project/internal/payments"

	"github.com/google/uuid"
	"github.com/rabbitmq/amqp091-go"
)

func main() {
	rabbitCfg := config.LoadRabbitMQ()

	conn, err := amqp091.Dial(rabbitCfg.URL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	if err := messaging.DeclareExchange(ch, rabbitCfg.Exchange); err != nil {
		log.Fatal(err)
	}

	publisher := messaging.NewPublisher(ch, rabbitCfg.Exchange)

	event := payments.PaymentEvent{
		ID:        uuid.NewString(),
		Amount:    1000,
		Status:    "CREATED",
		CreatedAt: time.Now(),
	}

	if err := publisher.Publish("payment.created", event); err != nil {
		log.Fatal(err)
	}

	log.Println("payment event published")
	select {}
}
