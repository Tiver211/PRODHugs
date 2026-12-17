package models

import (
	"time"

	"github.com/google/uuid"
)

// Hug status constants
const (
	HugStatusPending   = "pending"
	HugStatusCompleted = "completed"
	HugStatusDeclined  = "declined"
	HugStatusExpired   = "expired"
	HugStatusCancelled = "cancelled"
)

// Hug type constants
const (
	HugTypeStandard  = "standard"
	HugTypeBear      = "bear"
	HugTypeGroup     = "group"
	HugTypeWarm      = "warm"
	HugTypeSoul      = "soul"
	HugTypeAgressive = "agressive"
)

type Hug struct {
	ID         uuid.UUID
	GiverID    uuid.UUID
	ReceiverID uuid.UUID
	Status     string
	HugType    string
	Comment    *string
	StreakTier string
	CreatedAt  time.Time
	AcceptedAt *time.Time
}

type HugFeedItem struct {
	ID                  uuid.UUID
	GiverID             uuid.UUID
	ReceiverID          uuid.UUID
	GiverUsername       string
	ReceiverUsername    string
	GiverGender         *string
	GiverDisplayName    *string
	ReceiverDisplayName *string
	HugType             string
	HasComment          bool
	StreakTier          string
	CreatedAt           time.Time
}

type HugActivityItem struct {
	Timestamp time.Time
	Count     int64
}

type MutualHugStats struct {
	Total    int64
	Given    int64
	Received int64
}

type HugCooldown struct {
	UserAID              uuid.UUID // LEAST of the pair
	UserBID              uuid.UUID // GREATEST of the pair
	LastHugAt            time.Time
	CooldownSeconds      int32
	DeclineCooldownUntil *time.Time
}

// New models for pending hug inbox
type PendingHugInboxItem struct {
	ID               uuid.UUID
	GiverID          uuid.UUID
	ReceiverID       uuid.UUID
	GiverUsername    string
	GiverGender      *string
	GiverDisplayName *string
	HugType          string
	Comment          *string
	CreatedAt        time.Time
}

type OutgoingPendingHug struct {
	ID                  uuid.UUID
	GiverID             uuid.UUID
	ReceiverID          uuid.UUID
	ReceiverUsername    string
	ReceiverGender      *string
	ReceiverDisplayName *string
	HugType             string
	Comment             *string
	CreatedAt           time.Time
}

// HugDetail is the full hug info returned by the detail endpoint.
type HugDetail struct {
	ID                  uuid.UUID
	GiverID             uuid.UUID
	ReceiverID          uuid.UUID
	GiverUsername       string
	ReceiverUsername    string
	GiverGender         *string
	GiverDisplayName    *string
	ReceiverDisplayName *string
	Status              string
	HugType             string
	Comment             *string
	StreakTier          string
	CreatedAt           time.Time
	AcceptedAt          *time.Time
}

type SlotInfo struct {
	TotalSlots   int32
	UsedSlots    int32
	NextSlotCost *int32 // nil if at max (5)
}

// SlotCost returns the cost for the Nth slot (1-indexed). Slot 1 is free.
// Slots 2-5 cost 10, 20, 30, 40 respectively.
func SlotCost(slotNumber int32) int32 {
	if slotNumber <= 1 {
		return 0
	}
	return (slotNumber - 1) * 10
}

const MaxHugSlots = 5

// CooldownInfoResult bundles cooldown data with intimacy reduction info.
type CooldownInfoResult struct {
	Cooldown             *HugCooldown
	RemainingSeconds     int32
	CanHug               bool
	DeclineRemaining     int32
	EffectiveCooldown    int32
	IntimacyReductionPct int
}

func (cooldown *HugCooldown) Availability(now time.Time, reductionPct int) *CooldownInfoResult {
	// Compute effective cooldown with intimacy reduction (no floor — intimacy can push below 5 min)
	effectiveCooldown := cooldown.CooldownSeconds
	reduction := float64(effectiveCooldown) * float64(reductionPct) / 100.0
	effectiveCooldown -= int32(reduction)
	if effectiveCooldown < 0 {
		effectiveCooldown = 0
	}

	elapsed := now.Sub(cooldown.LastHugAt)
	remaining := time.Duration(effectiveCooldown)*time.Second - elapsed
	if remaining < 0 {
		remaining = 0
	}
	canHug := remaining <= 0

	var declineRemaining int32
	if cooldown.DeclineCooldownUntil != nil {
		dr := cooldown.DeclineCooldownUntil.Sub(now)
		if dr > 0 {
			declineRemaining = int32(dr.Seconds())
			canHug = false
		}
	}

	return &CooldownInfoResult{
		Cooldown:             cooldown,
		RemainingSeconds:     int32(remaining.Seconds()),
		CanHug:               canHug,
		DeclineRemaining:     declineRemaining,
		EffectiveCooldown:    effectiveCooldown,
		IntimacyReductionPct: reductionPct,
	}
}
