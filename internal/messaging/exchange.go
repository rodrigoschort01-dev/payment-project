package messaging

import (
	amqp091 "github.com/rabbitmq/amqp091-go"
)

func DeclareExchange(ch *amqp091.Channel, name string) error {
	return ch.ExchangeDeclare(
		name,
		"topic",
		true,  // durable
		false, // auto-delete
		false,
		false,
		nil,
	)
}
