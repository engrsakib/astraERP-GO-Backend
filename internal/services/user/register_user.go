package user

import (
	"errors"
	"os"
	"strconv"

	"github.com/engrsakib/erp-system/internal/models"
	"github.com/engrsakib/erp-system/internal/utils"
	userRepo "github.com/engrsakib/erp-system/internal/repository/user"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	DB   *gorm.DB
	Repo *userRepo.UserRepository
}

func NewUserService(db *gorm.DB, repo *userRepo.UserRepository) *UserService {
	return &UserService{DB: db, Repo: repo}
}


func (service *UserService) RegisterUser(authHeader, name, email, password, confirm string) (string, string, error) {

	payload, err := utils.ExtractTokenPayload(authHeader)
	if err != nil {
		return "", "", err
	}

	mobile, ok := payload["mobile"].(string)
	if !ok || mobile == "" {
		return "", "", errors.New("mobile not found in token")
	}

	if tokenType, _ := payload["type"].(string); tokenType != "temporary" {
		return "", "", errors.New("registration requires a temporary OTP token")
	}

	if err := utils.ValidatePassword(password); err != nil {
		return "", "", err
	}

	if password != confirm {
		return "", "", errors.New("passwords do not match")
	}

	
	costStr := os.Getenv("BCRYPT_COST")
	cost, _ := strconv.Atoi(costStr)
	
	if cost < 10 {
		cost = bcrypt.DefaultCost
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", "", errors.New("failed to hash password")
	}

	hashed := string(hashedBytes)

	// ৪. ইউজার অবজেক্ট তৈরি
	user := models.User{
		Name:     name,
		Email:    email,
		Mobile:   mobile,
		Password: hashed,
	}

	if err := service.DB.Create(&user).Error; err != nil {
		return "", "", err
	}

	authPayload := authPayloadFromUser(user)
	// #region agent log
	utils.AgentDebugLog("register_user.go:post-create", "auth payload after registration", "H1", "pre-fix", map[string]interface{}{
		"hasID":      authPayload["id"] != nil,
		"userID":     user.ID,
		"claimKeys":  []string{"id", "name", "mobile", "photo", "user_type"},
	})
	// #endregion

	accessToken, err := utils.GenerateToken(authPayload, "ACCESS_TOKEN_EXP")
	if err != nil {
		return "", "", errors.New("failed to generate access token")
	}

	refreshToken, err := utils.GenerateToken(authPayload, "REFRESH_TOKEN_EXP")
	if err != nil {
		return "", "", errors.New("failed to generate refresh token")
	}

	// ৭. টোকেন রিটার্ন করা
	return accessToken, refreshToken, nil
}