package model

import (
	"time"

	"gorm.io/gorm"
)

// 用户角色
const (
	RoleAdmin  = 1 // 管理员
	RoleUser   = 2 // 普通用户
	RoleDoctor = 3 // 医生
)

// RoleName 角色码转换为角色名，供 JWT 与前端展示使用
func RoleName(role int) string {
	switch role {
	case RoleAdmin:
		return "admin"
	case RoleDoctor:
		return "doctor"
	default:
		return "user"
	}
}

// User 用户实体
type User struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Username    string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Password    string         `gorm:"type:varchar(255);not null" json:"-"`
	Email       string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Phone       string         `gorm:"type:varchar(20);uniqueIndex" json:"phone"`
	RealName    string         `gorm:"type:varchar(50)" json:"realName"`
	Avatar      string         `gorm:"type:varchar(255)" json:"avatar"`
	Gender      int            `gorm:"type:tinyint;default:0;comment:0-未知,1-男,2-女" json:"gender"`
	Birthday    *time.Time     `json:"birthday"`
	IDCard      string         `gorm:"type:varchar(18)" json:"idCard"`
	Address     string         `gorm:"type:varchar(255)" json:"address"`
	Status      int            `gorm:"type:tinyint;default:1;comment:0-禁用,1-正常" json:"status"`
	Role        int            `gorm:"type:tinyint;default:2;comment:1-管理员,2-普通用户,3-医生" json:"role"`
	LastLoginAt *time.Time     `json:"lastLoginAt"`
	LastLoginIP string         `gorm:"type:varchar(50)" json:"lastLoginIp"`
}

// RegisterRequest 注册请求（公开注册仅允许创建普通用户）
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone" binding:"required,len=11"`
	RealName string `json:"realName" binding:"required"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UpdateUserRequest 用户自助修改资料请求
type UpdateUserRequest struct {
	RealName string     `json:"realName"`
	Avatar   string     `json:"avatar"`
	Gender   int        `json:"gender"`
	Birthday *time.Time `json:"birthday"`
	IDCard   string     `json:"idCard"`
	Address  string     `json:"address"`
	Phone    string     `json:"phone"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6,max=20"`
}

// AdminCreateUserRequest 管理员创建用户请求，可指定角色
type AdminCreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone" binding:"required,len=11"`
	RealName string `json:"realName" binding:"required"`
	Role     int    `json:"role" binding:"required,oneof=1 2 3"`
}

// AdminUpdateUserRequest 管理员修改用户请求
type AdminUpdateUserRequest struct {
	RealName string `json:"realName"`
	Email    string `json:"email" binding:"omitempty,email"`
	Phone    string `json:"phone"`
	Role     *int   `json:"role" binding:"omitempty,oneof=1 2 3"`
	Status   *int   `json:"status" binding:"omitempty,oneof=0 1"`
}

// UpdateStatusRequest 启用/禁用用户请求
type UpdateStatusRequest struct {
	Status int `json:"status" binding:"required,oneof=0 1"`
}

// UserResponse 用户响应，屏蔽密码等敏感字段
type UserResponse struct {
	ID          uint       `json:"id"`
	Username    string     `json:"username"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone"`
	RealName    string     `json:"realName"`
	Avatar      string     `json:"avatar"`
	Gender      int        `json:"gender"`
	Birthday    *time.Time `json:"birthday"`
	IDCard      string     `json:"idCard"`
	Address     string     `json:"address"`
	Status      int        `json:"status"`
	Role        int        `json:"role"`
	RoleName    string     `json:"roleName"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// ToResponse 用户实体转换为响应对象
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:          u.ID,
		Username:    u.Username,
		Email:       u.Email,
		Phone:       u.Phone,
		RealName:    u.RealName,
		Avatar:      u.Avatar,
		Gender:      u.Gender,
		Birthday:    u.Birthday,
		IDCard:      u.IDCard,
		Address:     u.Address,
		Status:      u.Status,
		Role:        u.Role,
		RoleName:    RoleName(u.Role),
		LastLoginAt: u.LastLoginAt,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token string        `json:"token"`
	User  *UserResponse `json:"user"`
}
