package outbox

import (
	"bytes"
	"encoding/gob"

	amqp "github.com/rabbitmq/amqp091-go"
)

type EventData struct {
	Exchange, Key        string
	Mandatory, Immediate bool
	Msg                  amqp.Publishing
}

type EventDataSerializer struct{}

func NewEventDataSerializer() EventDataSerializer {
	gob.Register(map[string]any{})
	gob.Register([]any{})
	gob.Register([]byte{})

	return EventDataSerializer{}
}

func (e EventDataSerializer) SerializeEventData(data EventData) ([]byte, error) {
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(data)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func (e EventDataSerializer) DeserializeEventData(data []byte) (EventData, error) {
	var result EventData
	buf := bytes.NewBuffer(data)
	err := gob.NewDecoder(buf).Decode(&result)
	if err != nil {
		return EventData{}, err
	}

	return result, nil
}
