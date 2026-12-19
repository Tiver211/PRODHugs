package models

import (
	"github.com/google/uuid"
	"time"
)

type AccountSession struct {
	ID                                uuid.UUID
	StartedAt, RefreshedAt, ExpiresAt time.Time
	Device, LoginMethod               string
}
