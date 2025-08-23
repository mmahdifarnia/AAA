package services

import (
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/rabbitmq"
)

type EmailService struct {
	amqpChannel *amqp.Channel
	queue       *amqp.Queue
}

func NewEmailService() (*EmailService, error) {
	channel, err := rabbitmq.ConnectChannel(config.APP_CONFIG.RABBITMQ_URL)

	if err != nil {
		return nil, fmt.Errorf("Failed to connect to RabbitMQ: %s", err)
	}

	queue, err := rabbitmq.NewQueueIfNotExists(channel, rabbitmq.QueueConfig{
		Name:       "forget_password",
		Durable:    true,
		AutoDelete: false,
		Exclusive:  false,
		NoWait:     false,
		Args:       nil,
	})

	if err != nil {
		return nil, fmt.Errorf("Failed to create queue: %s", err)
	}

	return &EmailService{
		amqpChannel: channel,
		queue:       queue,
	}, nil
}

func (s *EmailService) SendForgetPasswordToRabbitMQ(ctx context.Context, email string, resetToken string) error {
	messageBody := fmt.Sprintf(`{"email":"%s","reset_token":"%s"}`, email, resetToken)

	message := amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		Body:         []byte(messageBody),
	}
	err := s.amqpChannel.PublishWithContext(ctx, "", s.queue.Name, false, false, message)
	if err != nil {
		return fmt.Errorf("Failed to publish message to RabbitMQ: %s", err)
	}
	return nil
}
