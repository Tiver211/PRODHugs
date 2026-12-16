package models

import "github.com/google/uuid"

// RecapHug is a completed hug from the caller's perspective, in Moscow local time.
type RecapHug struct {
	Day, Time  string
	FriendID   uuid.UUID
	Friend     string
	Sent       bool
	Kind       string
	HasComment bool
}
