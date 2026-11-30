package middleware

import (
	"strconv"
	"strings"

	response "yiliao_system/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("your-jwt-secret-key-change-in-production-please")

func SetJWTSecret(secret string) {
	jwtSecret = []byte(secret)
}

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "缺少认证令牌")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && strings.EqualFold(parts[0], "Bearer")) {
			response.Unauthorized(c, "认证格式无效，请使用 Bearer 格式")
			c.Abort()
			return
		}

		tokenString := parts[1]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			response.Unauthorized(c, "令牌无效或已过期")
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if userID, ok := parseUserID(claims["user_id"]); ok {
				c.Set("user_id", userID)
			}
			if username, ok := claims["username"].(string); ok {
				c.Set("username", username)
			}

			roleName := parseRoleName(claims["role"])
			c.Set("role_name", roleName)
			c.Set("role", roleCode(roleName))
		}

		c.Next()
	}
}

// parseUserID 兼容 user_id 为数字或字符串两种格式
func parseUserID(value interface{}) (uint, bool) {
	switch v := value.(type) {
	case float64:
		return uint(v), true
	case string:
		id, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return 0, false
		}
		return uint(id), true
	default:
		return 0, false
	}
}

// parseRoleName 兼容 role 为角色名或数字角色码
func parseRoleName(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return roleNameByCode(int(v))
	default:
		return ""
	}
}

// roleNameByCode 角色码转角色名
func roleNameByCode(code int) string {
	switch code {
	case 1:
		return "admin"
	case 3:
		return "doctor"
	default:
		return "user"
	}
}

// roleCode 角色名转角色码
func roleCode(name string) int {
	switch name {
	case "admin":
		return 1
	case "doctor":
		return 3
	default:
		return 2
	}
}

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				response.ServerError(c, "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
