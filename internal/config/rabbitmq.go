package config

import (
	"log"
	"os"
)

type RabbitMQConfig struct {
	URL      string
	Exchange string
}

func LoadRabbitMQ() RabbitMQConfig {
	url := os.Getenv("RABBITMQ_URL")
	exchange := os.Getenv("RABBITMQ_EXCHANGE")

	if url == "" || exchange == "" {
		log.Fatal("rabbitmq config missing")
	}

	return RabbitMQConfig{
		URL:      url,
		Exchange: exchange,
	}
}
