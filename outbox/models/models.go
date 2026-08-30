package models

import (
	"time"

	"github.com/google/uuid"
)

type (
	Event struct {
		ID        uuid.UUID   `db:"id"`
		Data      []byte      `db:"data"`
		Status    EventStatus `db:"status"`
		CreatedAt time.Time   `db:"created_at"`
		SendAfter time.Time   `db:"send_after"`
	}

	EventStatus string
)

const (
	EventStatusCreated             EventStatus = "CREATED"
	EventStatusFailedDeserializing EventStatus = "FAILED_DESERIALIZING"
	EventStatusSent                EventStatus = "SENT"
)
