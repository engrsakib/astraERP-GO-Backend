package user

import "github.com/engrsakib/erp-system/internal/models"

func authPayloadFromUser(u models.User) map[string]interface{} {
	return map[string]interface{}{
		"id":        u.ID,
		"name":      u.Name,
		"mobile":    u.Mobile,
		"photo":     u.Photo,
		"user_type": u.UserType,
	}
}
