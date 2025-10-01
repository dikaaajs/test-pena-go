package rabbitmq

import (
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQService struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// NewRabbitMQService membuat koneksi dan channel ke RabbitMQ
func NewRabbitMQService(url string) *RabbitMQService {
	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalf("❌ Failed to connect to RabbitMQ: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("❌ Failed to open channel: %v", err)
	}

	return &RabbitMQService{
		conn:    conn,
		channel: ch,
	}
}

// Publish mengirim message ke exchange dengan routing key tertentu
func (r *RabbitMQService) Publish(exchange, routingKey string, message interface{}) {
	// pastikan exchange ada
	err := r.channel.ExchangeDeclare(
		exchange,   // name
		"topic",    // type
		true,       // durable
		false,      // autoDelete
		false,      // internal
		false,      // noWait
		nil,        // args
	)
	if err != nil {
		log.Printf("❌ Failed to declare exchange: %v", err)
		return
	}

	// convert message ke JSON
	body, err := json.Marshal(message)
	if err != nil {
		log.Printf("❌ Failed to marshal message: %v", err)
		return
	}

	// publish message
	err = r.channel.Publish(
		exchange,
		routingKey,
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent, // pesan tahan restart
		},
	)
	if err != nil {
		log.Printf("❌ Failed to publish message: %v", err)
		return
	}

	log.Printf("📤 Published message to exchange '%s' with routing key '%s'", exchange, routingKey)
}

// Close menutup channel dan koneksi
func (r *RabbitMQService) Close() {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}
}
