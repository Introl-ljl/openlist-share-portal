package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewSessionAuth creates a gin.HandlerFunc middleware that validates the session cookie
// and stores the session in context. The getSession function is injected from the handler.
func NewSessionAuth(getSession func(token string) (interface{}, bool)) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("session")
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "unauthorized",
			})
			return
		}

		session, ok := getSession(token)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "session expired",
			})
			return
		}

		c.Set("session", session)
		c.Next()
	}
}
