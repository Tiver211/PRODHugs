package v2

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-service-template/internal/models"
	"go-service-template/internal/transport/http/authctx"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type recapStub struct {
	hugService
	rows      []models.RecapHug
	err       error
	calledFor uuid.UUID
}

func (s *recapStub) GetYearRecap(_ context.Context, id uuid.UUID) ([]models.RecapHug, error) {
	s.calledFor = id
	return s.rows, s.err
}

func TestYearRecap(t *testing.T) {
	id, friend := uuid.New(), uuid.New()
	row := models.RecapHug{
		Day: "2026-01-01", Time: "00:17", FriendID: friend, Friend: "Нана",
		Sent: true, Kind: "warm", HasComment: true,
	}
	for _, tc := range []struct {
		name   string
		user   uuid.UUID
		rows   []models.RecapHug
		err    error
		status int
		want   string
	}{
		{name: "missing caller", status: http.StatusUnauthorized},
		{name: "empty", user: id, status: http.StatusOK, want: "{\"hugs\":[]}\n"},
		{name: "completed", user: id, rows: []models.RecapHug{row}, status: http.StatusOK, want: `{"hugs":[{"comment":true,"day":"2026-01-01","friend":"Нана","friendId":"` + friend.String() + `","kind":"warm","sent":true,"time":"00:17"}]}` + "\n"},
		{name: "service error", user: id, status: http.StatusInternalServerError, err: errors.New("query failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := echo.New()
			stub := &recapStub{rows: tc.rows, err: tc.err}
			RegisterHandlers(e.Group("/api/v2"), NewStrictHandler(New(stub, nil, nil), []StrictMiddlewareFunc{StrictErrorMiddleware}))
			req := httptest.NewRequest(http.MethodGet, "/api/v2/users/me/recap/2026?user_id="+friend.String(), nil)
			if tc.user != uuid.Nil {
				req = req.WithContext(context.WithValue(req.Context(), authctx.UserIDContextKey, tc.user))
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tc.status || stub.calledFor != tc.user {
				t.Fatalf("status %d, caller %v", rec.Code, stub.calledFor)
			}
			if tc.status == http.StatusOK {
				if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
					t.Errorf("Cache-Control = %q", got)
				}
				if rec.Body.String() != tc.want {
					t.Errorf("got %s, want %s", rec.Body, tc.want)
				}
			}
		})
	}
}
