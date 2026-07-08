package user

import (
	"os"
	"testing"

	"github.com/engrsakib/erp-system/internal/models"
	"github.com/engrsakib/erp-system/internal/utils"
)

func TestRegistrationTokenRoundTripIncludesUserID(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-key-with-enough-length")
	t.Setenv("ACCESS_TOKEN_EXP", "60")

	user := models.User{
		ID:       99,
		Name:     "Bob",
		Mobile:   "8801711111111",
		Photo:    "",
		UserType: models.UserTypeUser,
	}

	token, err := utils.GenerateToken(authPayloadFromUser(user), "ACCESS_TOKEN_EXP")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := utils.ExtractTokenPayload("Bearer " + token)
	if err != nil {
		t.Fatalf("ExtractTokenPayload failed: %v", err)
	}

	id, ok := claims["id"].(float64)
	if !ok || int64(id) != user.ID {
		t.Fatalf("expected claim id=%d, got %v (ok=%v)", user.ID, claims["id"], ok)
	}
	if _, hasType := claims["type"]; hasType {
		t.Fatalf("access token should not carry temporary type claim")
	}

	// Ensure env restored for other tests
	os.Unsetenv("JWT_SECRET")
	os.Unsetenv("ACCESS_TOKEN_EXP")
}
