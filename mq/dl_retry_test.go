package mq_test

import (
	"context"
	"testing"
	"time"

	"github.com/rabbitmq/amqp091-go"

	"github.com/evstrART/go_kit/mq"
	"github.com/evstrART/go_kit/tests"
)

func Test_DeadLetterExchangeDelay(t *testing.T) {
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

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	err := client.Connect(ctx)
	if err != nil {
		t.Errorf("error with client connection: %s", err.Error())
	}

	q, err := client.Channel.DeclareQueueWithDelayDeadLetterRetry(
		time.Second*2,
		"testqueue", // name
		false,       // durable
		false,       // auto delete
		false,       // exclusive
		false,       // no wait
		nil,         // args
	)
	if err != nil {
		t.Errorf("error with queue declaring: %s", err.Error())
	}

	msgs, err := client.Channel.Consume(
		q.Name,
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
		"",     // exchange
		q.Name, // routing_key
		false,  // mandatory
		false,  // immediate
		amqp091.Publishing{
			ContentType: "text/plain",
			Body:        []byte("test"),
		},
	)
	if err != nil {
		t.Errorf("error with publish test message: %s", err.Error())
	}

	// reject msg
	select {
	case <-ctx.Done():
		t.Error("timeout of message receiving")
	case msg, ok := <-msgs:
		if !ok {
			t.Error("message channel was closed")
		}
		err = msg.Nack(false, false)
		if err != nil {
			t.Errorf("error with Nack message: %s", err.Error())
		}
	}

	// retry msg
	select {
	case <-ctx.Done():
		t.Error("timeout of message receiving")
	case msg, ok := <-msgs:
		if !ok {
			t.Error("message channel was closed")
		}
		err = msg.Ack(false)
		if err != nil {
			t.Errorf("error with Ack message: %s", err.Error())
		}
	}
}
