package mq_test

import (
	"context"
	"testing"

	"github.com/rabbitmq/amqp091-go"

	"github.com/evstrART/go_kit/mq"
	"github.com/evstrART/go_kit/tests"
)

const (
	healthCheckRegex = "Time to start RabbitMQ"
)

func Test_Connect(t *testing.T) {
	cfg := tests.ContainerConfig{
		Image:          "rabbitmq:3",
		Port:           "5672",
		MinutesTimeOut: 1,
	}

	healthCheck := func(id string) bool {
		return tests.SearchInLogs(t, id, healthCheckRegex)
	}

	mqContainer := tests.StartContainer(t, cfg, healthCheck)
	defer tests.StopContainer(t, mqContainer.ID)

	client := mq.NewClient("amqp://" + mqContainer.Host)

	ctx, cancel := context.WithCancel(context.Background())

	err := client.Connect(ctx)

	if err != nil {
		t.Errorf("error with client connection: %s", err.Error())
	}

	cancel()

	client.Close()
}

func Test_BrokenURL(t *testing.T) {
	client := mq.NewClient("test://test.com")

	err := client.Connect(context.Background())
	if err == nil {
		t.Error("expected error but nothing got")
	}
}

func Test_Consume(t *testing.T) {
	cfg := tests.ContainerConfig{
		Image: "rabbitmq:3",
		Port:  "5672",
	}

	healthCheck := func(id string) bool {
		return tests.SearchInLogs(t, id, healthCheckRegex)
	}

	mqContainer := tests.StartContainer(t, cfg, healthCheck)
	defer tests.StopContainer(t, mqContainer.ID)

	client := mq.NewClient("amqp://" + mqContainer.Host)

	ctx, cancel := context.WithCancel(context.Background())

	err := client.Connect(ctx)

	if err != nil {
		t.Errorf("error with client connection: %s", err.Error())
	}

	_, err = client.Channel.QueueDeclare(
		"testing_queue",
		true,  // durable
		true,  // auto delete
		false, // exclusive
		false, // no wait
		nil,   // args
	)

	if err != nil {
		t.Errorf("error with queue declaring: %s", err.Error())
	}

	msgs, err := client.Channel.Consume(
		"testing_queue",
		"kc_go_kit_testing",
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		t.Errorf("error with consuming: %s", err.Error())
	}

	err = client.Channel.PublishWithContext(ctx,
		"",              // exchange
		"testing_queue", // routing_key
		false,           // mandatory
		false,           // immediate
		amqp091.Publishing{
			ContentType: "text/plain",
			Body:        []byte("test"),
		},
	)

	if err != nil {
		t.Errorf("error with publish test message: %s", err.Error())
	}

	select {
	case <-ctx.Done():
		t.Error("timeout of message receiving")
	case msg, ok := <-msgs:
		if !ok {
			t.Error("message channel was closed")
		}

		if string(msg.Body) != "test" {
			t.Errorf("unexpected message: expected test but got %s", msg.Body)
		}
	}

	cancel()
	client.Close()
}
