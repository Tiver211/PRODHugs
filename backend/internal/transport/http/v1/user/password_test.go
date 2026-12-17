package user

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"go-service-template/internal/transport/http/middleware"
	v1 "go-service-template/internal/transport/http/v1"
)

func TestPasswordRequiresExactlyOneProof(t *testing.T) {
	ctx := context.WithValue(t.Context(), middleware.UserIDContextKey, uuid.New())
	h := &UserHandler{} // Invalid requests must return before accessing the service.
	for _, body := range []*v1.ChangePasswordJSONRequestBody{
		nil,
		{NewPassword: "Sample-123"},
		{NewPassword: "Sample-123", OldPassword: ptr("Previous-123"), TelegramCode: ptr("012345")},
		{NewPassword: "noDigitsOrSymbols", TelegramCode: ptr("123456")},
	} {
		resp, err := h.ChangePassword(ctx, v1.ChangePasswordRequestObject{Body: body})
		if _, ok := resp.(v1.ChangePassword400JSONResponse); !ok || err != nil {
			t.Fatalf("expected bad request, got %T, %v", resp, err)
		}
	}
}
