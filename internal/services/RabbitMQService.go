package services

import (
	"fmt"

	"convert_audio/internal/adapters"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQService struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

// NewRabbitMQService conecta ao RabbitMQ e declara as filas necessárias.
func NewRabbitMQService(amqpURL string) (adapters.IRabbitMQAdapter, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar ao RabbitMQ: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("falha ao abrir canal RabbitMQ: %w", err)
	}

	svc := &RabbitMQService{conn: conn, ch: ch}

	queues := []string{
		"queue.text_documents",
		"queue.spreadsheets",
		"queue.audio_conversion",
		"queue.av_ready",
	}
	for _, q := range queues {
		_, err := ch.QueueDeclare(
			q,
			true,  // durable
			false, // autoDelete
			false, // exclusive
			false, // noWait
			nil,   // args
		)
		if err != nil {
			_ = ch.Close()
			_ = conn.Close()
			return nil, fmt.Errorf("falha ao declarar fila %s: %w", q, err)
		}
	}

	return svc, nil
}

func (r *RabbitMQService) PublishToQueue(queueName string, message []byte) error {
	if r.ch == nil {
		return fmt.Errorf("canal RabbitMQ não inicializado")
	}
	return r.ch.Publish(
		"",        // default exchange
		queueName, // routing key = queue
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         message,
			DeliveryMode: amqp.Persistent,
		},
	)
}