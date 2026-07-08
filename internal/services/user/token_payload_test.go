package user

import (
	"testing"

	"github.com/engrsakib/erp-system/internal/models"
)

func TestAuthPayloadFromUserIncludesID(t *testing.T) {
	user := models.User{
		ID:       42,
		Name:     "Alice",
		Mobile:   "8801712345678",
		Photo:    "photo.png",
		UserType: models.UserTypeUser,
	}

	payload := authPayloadFromUser(user)

	if payload["id"] != int64(42) {
		t.Fatalf("expected id=42, got %v", payload["id"])
	}
	if payload["name"] != "Alice" {
		t.Fatalf("expected name Alice, got %v", payload["name"])
	}
	if payload["mobile"] != "8801712345678" {
		t.Fatalf("expected mobile, got %v", payload["mobile"])
	}
	if payload["user_type"] != int8(models.UserTypeUser) {
		t.Fatalf("expected user_type, got %v", payload["user_type"])
	}
	if _, ok := payload["type"]; ok {
		t.Fatalf("auth payload must not include temporary token type claim")
	}
}
