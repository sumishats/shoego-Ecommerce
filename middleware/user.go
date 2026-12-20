// package middleware

// import (
// 	"net/http"
// 	"shoego/helper"
// 	"shoego/repository"
// 	"shoego/response"

// 	"github.com/gin-gonic/gin"
// )

// func AuthMiddleware() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		authHeader := c.GetHeader("Authorization")
// 		tokenString := helper.GetTokenFromHeader(authHeader)

// 		// If header token is missing, check cookie
// 		if tokenString == "" {
// 			cookieToken, err := c.Cookie("jwt_token")

// 			if err != nil {
// 				errRes := response.ClientResponse(
// 					http.StatusUnauthorized,
// 					"authorization token missing",
// 					nil,
// 					"token not found in header or cookie",
// 				)

// 				c.JSON(http.StatusUnauthorized, errRes)
// 				c.Abort()
// 				return
// 			}

// 			tokenString = cookieToken
// 		}

// 		// Check whether token is blacklisted
// 		blacklisted, err := repository.IsTokenBlacklist(tokenString)

// 		if err != nil {
// 			errRes := response.ClientResponse(
// 				http.StatusInternalServerError,
// 				"failed to validate token",
// 				nil,
// 				err.Error(),
// 			)

// 			c.JSON(http.StatusInternalServerError, errRes)
// 			c.Abort()
// 			return
// 		}

// 		if blacklisted {
// 			errRes := response.ClientResponse(
// 				http.StatusUnauthorized,
// 				"token is invalid or already logged out",
// 				nil,
// 				"blacklisted token",
// 			)

// 			c.JSON(http.StatusUnauthorized, errRes)
// 			c.Abort()
// 			return
// 		}

// 		userID, userEmail, err := helper.ExtractUserIDFromToken(tokenString)

// 		if err != nil {
// 			errRes := response.ClientResponse(
// 				http.StatusUnauthorized,
// 				"invalid token",
// 				nil,
// 				err.Error(),
// 			)

// 			c.JSON(http.StatusUnauthorized, errRes)
// 			c.Abort()
// 			return
// 		}

// 		c.Set("user_id", userID)
// 		c.Set("user_email", userEmail)
// 		c.Set("auth_token", tokenString)

//			c.Next()
//		}
//	}
package middleware

import (
	"errors"
	"net/http"
	"shoego/helper"
	"shoego/repository"
	"shoego/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")
		tokenString := helper.GetTokenFromHeader(authHeader)

		// If header token is missing, check cookie
		if tokenString == "" {
			cookieToken, err := c.Cookie("jwt_token")

			if err != nil || cookieToken == "" {
				c.AbortWithStatusJSON(
					http.StatusUnauthorized,
					response.ClientResponse(
						http.StatusUnauthorized,
						"authorization token missing",
						nil,
						nil,
					),
				)
				return
			}

			tokenString = cookieToken
		}

		// Validate JWT and extract user details
		userID, userEmail, err :=
			helper.ExtractUserIDFromToken(tokenString)

		if err != nil || userID == 0 {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				response.ClientResponse(
					http.StatusUnauthorized,
					"invalid token",
					nil,
					nil,
				),
			)
			return
		}

		// Check whether token is blacklisted
		blacklisted, err := repository.IsTokenBlacklist(tokenString)

		if err != nil {
			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				response.ClientResponse(
					http.StatusInternalServerError,
					"failed to validate token",
					nil,
					nil,
				),
			)
			return
		}

		if blacklisted {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				response.ClientResponse(
					http.StatusUnauthorized,
					"token is invalid or already logged out",
					nil,
					nil,
				),
			)
			return
		}

		// NEW: Fetch current user from database
		user, err := repository.GetUserByID(userID)

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.AbortWithStatusJSON(
					http.StatusUnauthorized,
					response.ClientResponse(
						http.StatusUnauthorized,
						"user account not found",
						nil,
						nil,
					),
				)
				return
			}

			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				response.ClientResponse(
					http.StatusInternalServerError,
					"failed to verify user account",
					nil,
					nil,
				),
			)
			return
		}

		// NEW: Check whether the user is blocked
		if user.Blocked {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				response.ClientResponse(
					http.StatusForbidden,
					"your account has been blocked",
					nil,
					nil,
				),
			)
			return
		}

		// Set authenticated user details
		c.Set("user_id", userID)
		c.Set("user_email", userEmail)
		c.Set("auth_token", tokenString)

		c.Next()
	}
}
