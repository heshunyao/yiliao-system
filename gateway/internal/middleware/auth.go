package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gateway/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// 系统角色常量（与 user-service 的 role 字段一一对应）
const (
	RoleAdmin  = "admin"  // 管理员 role=1
	RoleUser   = "user"   // 普通用户 role=2
	RoleDoctor = "doctor" // 医生 role=3
)

// Claims JWT 载荷
type Claims struct {
	UserID   string   `json:"user_id"`
	Phone    string   `json:"phone"`
	Name     string   `json:"username"`
	Role     string   `json:"role"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

// JWT认证中间件
func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.Unauthorized(c, "Missing authorization header")
			c.Abort()
			return
		}

		// 解析token格式: Bearer <token>
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && strings.ToLower(parts[0]) == "bearer") {
			utils.Unauthorized(c, "Invalid authorization format")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 验证token
		claims, err := ValidateToken(tokenString, secret)
		if err != nil {
			utils.Unauthorized(c, fmt.Sprintf("Invalid token: %v", err))
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("user_id", claims.UserID)
		c.Set("phone", claims.Phone)
		c.Set("user_name", claims.Name)
		c.Set("user_role", claims.Role)
		c.Set("roles", claims.Roles)
		c.Set("token", tokenString)

		c.Next()
	}
}

// ValidateToken 校验并解析 JWT
// 兼容 user_id 为数字或字符串、role 为数字或角色名两种历史格式
func ValidateToken(tokenString string, secret string) (*Claims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 仅允许 HMAC 签名算法，避免 alg 混淆攻击
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	raw, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	userID := claimToString(raw["user_id"])
	if userID == "" {
		return nil, fmt.Errorf("token missing user_id")
	}

	role := normalizeRole(claimToString(raw["role"]))

	return &Claims{
		UserID: userID,
		Phone:  claimToString(raw["phone"]),
		Name:   claimToString(raw["username"]),
		Role:   role,
		Roles:  []string{role},
	}, nil
}

// claimToString 把 JWT 中的任意数值/字符串声明统一转换为字符串
func claimToString(v interface{}) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case float64:
		return strconv.FormatInt(int64(val), 10)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case json.Number:
		return val.String()
	default:
		return fmt.Sprintf("%v", val)
	}
}

// normalizeRole 兼容历史数字角色码，统一转换为角色名
func normalizeRole(role string) string {
	switch role {
	case "1":
		return RoleAdmin
	case "2":
		return RoleUser
	case "3":
		return RoleDoctor
	default:
		return role
	}
}

// 可选认证中间件（有token就用，没有也行）
func OptionalJWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			claims, err := ValidateToken(parts[1], secret)
			if err == nil {
				c.Set("user_id", claims.UserID)
				c.Set("phone", claims.Phone)
				c.Set("user_name", claims.Name)
				c.Set("user_role", claims.Role)
				c.Set("roles", claims.Roles)
			}
		}

		c.Next()
	}
}

// 角色鉴权中间件
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取用户角色
		role, exists := c.Get("user_role")
		if !exists {
			utils.Forbidden(c, "User role not found")
			c.Abort()
			return
		}

		userRole := role.(string)

		// 检查角色是否允许
		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				c.Next()
				return
			}
		}

		utils.Forbidden(c, fmt.Sprintf("Role '%s' not allowed", userRole))
		c.Abort()
	}
}

// 多角色鉴权中间件（支持用户有多个角色）
func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取用户角色列表
		roles, exists := c.Get("roles")
		if !exists {
			utils.Forbidden(c, "User roles not found")
			c.Abort()
			return
		}

		userRoles := roles.([]string)

		// 检查是否有任一允许的角色
		for _, userRole := range userRoles {
			for _, allowedRole := range allowedRoles {
				if userRole == allowedRole {
					c.Next()
					return
				}
			}
		}

		utils.Forbidden(c, "Insufficient permissions")
		c.Abort()
	}
}

// 刷新token中间件（用于在token过期前刷新）
func RefreshToken(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求体获取刷新token
		var req struct {
			RefreshToken string `json:"refresh_token" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			utils.BadRequest(c, "Missing refresh token")
			c.Abort()
			return
		}

		// 验证刷新token
		claims, err := ValidateToken(req.RefreshToken, secret)
		if err != nil {
			utils.Unauthorized(c, "Invalid refresh token")
			c.Abort()
			return
		}

		// 生成新的access token
		newToken, err := GenerateToken(claims.UserID, claims.Phone, claims.Name, claims.Role, claims.Roles, secret)
		if err != nil {
			utils.ServerError(c, "Failed to generate new token")
			c.Abort()
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "success",
			"data": gin.H{
				"accessToken": newToken,
				"tokenType":   "Bearer",
				"expiresIn":   24 * 3600, // 24小时
			},
		})
	}
}

// 生成JWT token
func GenerateToken(userID, phone, name, role string, roles []string, secret string) (string, error) {
	// 如果没有传入roles，使用role创建
	if len(roles) == 0 && role != "" {
		roles = []string{role}
	}

	claims := Claims{
		userID,
		phone,
		name,
		role,
		roles,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "medical-system",
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// 从上下文获取用户ID
func GetUserID(c *gin.Context) string {
	userID, _ := c.Get("user_id")
	if userID == nil {
		return ""
	}
	return userID.(string)
}

// 从上下文获取用户角色
func GetUserRole(c *gin.Context) string {
	role, _ := c.Get("user_role")
	if role == nil {
		return ""
	}
	return role.(string)
}

// 从上下文获取用户名
func GetUserName(c *gin.Context) string {
	name, _ := c.Get("user_name")
	if name == nil {
		return ""
	}
	return name.(string)
}

// 从上下文获取用户所有角色
func GetUserRoles(c *gin.Context) []string {
	roles, _ := c.Get("roles")
	if roles == nil {
		return []string{}
	}
	return roles.([]string)
}

// 检查当前用户是否为指定角色
func IsUserInRole(c *gin.Context, role string) bool {
	userRole := GetUserRole(c)
	return userRole == role
}

// 检查当前用户是否有任一指定角色
func IsUserInAnyRole(c *gin.Context, allowedRoles ...string) bool {
	userRoles := GetUserRoles(c)
	for _, userRole := range userRoles {
		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				return true
			}
		}
	}
	return false
}
