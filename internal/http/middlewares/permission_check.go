package middlewares

import (
	"net/http"

	"github.com/engrsakib/erp-system/internal/models"
	"github.com/engrsakib/erp-system/internal/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func claimToInt64(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	default:
		return 0, false
	}
}

func claimKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}


func CheckPermission(db *gorm.DB, requiredSlug string) gin.HandlerFunc {
	return func(c *gin.Context) {
		
		
		claims, exists := c.Get("claims")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: No token claims found"})
			c.Abort()
			return
		}

		
		userData, ok := claims.(map[string]interface{})
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid token format"})
			c.Abort()
			return
		}

		idVal, hasID := userData["id"]
		if !hasID {
			// #region agent log
			utils.AgentDebugLog("permission_check.go:missing-id", "claims missing id", "H3", "pre-fix", map[string]interface{}{
				"requiredSlug": requiredSlug,
				"claimKeys":    claimKeys(userData),
			})
			// #endregion
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: user id missing from token"})
			c.Abort()
			return
		}

		userID, ok := claimToInt64(idVal)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: invalid user id in token"})
			c.Abort()
			return
		}
		
		
		var userType int
		if ut, ok := userData["user_type"].(float64); ok {
			userType = int(ut)
		}

		if userType == 0 { 
			c.Next()
			return
		}

		var count int64
		err := db.Model(&models.UserPermission{}).
			Where("user_id = ? AND permission_slug = ?", userID, requiredSlug).
			Count(&count).Error

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error while checking permissions"})
			c.Abort()
			return
		}

		if count == 0 {
			// #region agent log
			utils.AgentDebugLog("permission_check.go:denied", "permission denied", "H2", "pre-fix", map[string]interface{}{
				"userID":       userID,
				"requiredSlug": requiredSlug,
				"count":        count,
			})
			// #endregion
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Permission Denied! You do not have access to: " + requiredSlug,
			})
			c.Abort() 
			return
		}

		c.Next()
	}
}