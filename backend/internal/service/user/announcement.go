package user

import (
	"context"

	"go-service-template/internal/models"

	"github.com/google/uuid"
)

func (s *service) GetActiveAnnouncement(ctx context.Context, userID uuid.UUID) (*models.Announcement, error) {
	return s.announcementRepo.GetActiveForUser(ctx, userID)
}

func (s *service) ListAnnouncements(ctx context.Context) ([]models.Announcement, error) {
	return s.announcementRepo.List(ctx)
}

func (s *service) CreateAnnouncement(ctx context.Context, adminID uuid.UUID, message string) (a *models.Announcement, err error) {
	err = s.tx.RunInTx(ctx, func(tx context.Context) error {
		var createErr error
		a, createErr = s.announcementRepo.Create(tx, message, adminID)
		return createErr
	})
	if err == nil && s.onAnnouncementChanged != nil {
		s.onAnnouncementChanged()
	}
	return a, err
}

func (s *service) UpdateAnnouncement(ctx context.Context, id uuid.UUID, message string, active bool) (bool, error) {
	updated, err := s.announcementRepo.Update(ctx, id, message, active)
	if updated && s.onAnnouncementChanged != nil {
		s.onAnnouncementChanged()
	}
	return updated, err
}

func (s *service) DeleteAnnouncement(ctx context.Context, id uuid.UUID) error {
	err := s.announcementRepo.Delete(ctx, id)
	if err == nil && s.onAnnouncementChanged != nil {
		s.onAnnouncementChanged()
	}
	return err
}

func (s *service) DismissAnnouncement(ctx context.Context, userID, announcementID uuid.UUID) error {
	err := s.announcementRepo.Dismiss(ctx, announcementID, userID)
	if err == nil && s.onAnnouncementDismissed != nil {
		s.onAnnouncementDismissed(userID)
	}
	return err
}
