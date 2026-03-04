package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yehezkiel1086/go-jwt-auth/internal/adapter/config"
	"github.com/yehezkiel1086/go-jwt-auth/internal/core/domain"
	"github.com/yehezkiel1086/go-jwt-auth/internal/core/util"
)

func AuthMiddleware(conf *config.JWT) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie("access_token")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized: no token provided"})
			c.Abort()
			return
		}

		claims, err := util.ParseToken(tokenString, conf.AccessTokenSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized: " + err.Error()})
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("userEmail", claims.Email)
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

func RoleMiddleware(role domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("userRole")
		if !exists || userRole != role {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden: insufficient privileges"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// only allows users to access their own resource unless they are admin
func SelfOrAdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		paramID, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			c.Abort()
			return
		}

		userRole, _ := c.Get("userRole")
		if userRole == domain.AdminRole {
			c.Next()
			return
		}

		userID, exists := c.Get("userID")
		if !exists || userID.(uint) != uint(paramID) {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden: access denied"})
			c.Abort()
			return
		}

		c.Next()
	}
}