package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"user-service/internal/model"
	"user-service/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	pkginit "yiliao_system/pkg/init"
	"yiliao_system/pkg/utils"
)

// UserService 用户业务接口
type UserService interface {
	Register(req *model.RegisterRequest) (*model.UserResponse, error)
	CreateUser(req *model.AdminCreateUserRequest) (*model.UserResponse, error)
	Login(req *model.LoginRequest, ip string) (*model.LoginResponse, error)
	GetUserByID(id uint) (*model.UserResponse, error)
	UpdateUser(id uint, req *model.UpdateUserRequest) error
	AdminUpdateUser(id uint, req *model.AdminUpdateUserRequest) error
	UpdateUserStatus(id uint, status int) error
	ChangePassword(id uint, req *model.ChangePasswordRequest) error
	DeleteUser(id uint) error
	ListUsers(page, pageSize int, keyword string, role, status int) ([]*model.UserResponse, int64, error)
	EnsureDefaultAdmin() error
}

type userService struct {
	userRepo      repository.UserRepository
	jwtSecret     string
	jwtExpireHour int
}

// NewUserService 创建用户业务实例
func NewUserService(userRepo repository.UserRepository, jwtSecret string, jwtExpireHour int) UserService {
	return &userService{
		userRepo:      userRepo,
		jwtSecret:     jwtSecret,
		jwtExpireHour: jwtExpireHour,
	}
}

// Register 公开注册，仅允许创建普通用户
func (s *userService) Register(req *model.RegisterRequest) (*model.UserResponse, error) {
	return s.create(req.Username, req.Password, req.Email, req.Phone, req.RealName, model.RoleUser)
}

// CreateUser 管理员创建用户，可指定角色
func (s *userService) CreateUser(req *model.AdminCreateUserRequest) (*model.UserResponse, error) {
	return s.create(req.Username, req.Password, req.Email, req.Phone, req.RealName, req.Role)
}

// create 创建用户公共逻辑
func (s *userService) create(username, password, email, phone, realName string, role int) (*model.UserResponse, error) {
	if _, err := s.userRepo.FindByUsername(username); err == nil {
		return nil, errors.New("用户名已存在")
	}
	if _, err := s.userRepo.FindByEmail(email); err == nil {
		return nil, errors.New("邮箱已被注册")
	}
	if _, err := s.userRepo.FindByPhone(phone); err == nil {
		return nil, errors.New("手机号已被注册")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	user := &model.User{
		Username: username,
		Password: string(hashedPassword),
		Email:    email,
		Phone:    phone,
		RealName: realName,
		Status:   1,
		Role:     role,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user.ToResponse(), nil
}

// Login 用户登录
func (s *userService) Login(req *model.LoginRequest, ip string) (*model.LoginResponse, error) {
	// 检查熔断状态
	circuitOpen, err := CheckCircuitBreaker(req.Username)
	if err != nil {
		fmt.Printf("Circuit breaker check failed: %v\n", err)
	}
	if circuitOpen {
		return nil, errors.New("系统登录用户过多，请稍后再试")
	}

	if err := StartLogin(req.Username); err != nil {
		fmt.Printf("StartLogin failed: %v\n", err)
	}
	defer func() {
		if err := EndLogin(req.Username); err != nil {
			fmt.Printf("EndLogin failed: %v\n", err)
		}
	}()

	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	if user.Status != 1 {
		return nil, errors.New("账号已被禁用")
	}

	if err := s.userRepo.UpdateLastLogin(user.ID, ip); err != nil {
		return nil, fmt.Errorf("更新登录时间失败: %w", err)
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, fmt.Errorf("生成令牌失败: %w", err)
	}

	userResponse := user.ToResponse()
	s.cacheUser(user.ID, userResponse)

	return &model.LoginResponse{
		Token: token,
		User:  userResponse,
	}, nil
}

// generateToken 签发 JWT
// 载荷与网关保持一致：user_id(数字)、username、role(角色名)
func (s *userService) generateToken(user *model.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"role":     model.RoleName(user.Role),
		"iss":      "medical-system",
		"iat":      now.Unix(),
		"exp":      now.Add(time.Duration(s.jwtExpireHour) * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// GetUserByID 查询用户详情，优先读取缓存
func (s *userService) GetUserByID(id uint) (*model.UserResponse, error) {
	redis := pkginit.GetRedis()
	if redis != nil {
		var cached model.UserResponse
		if err := utils.GetAndUnmarshal(redis, utils.GenerateCacheKey("user", id), &cached); err == nil {
			return &cached, nil
		}
	}

	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	resp := user.ToResponse()
	s.cacheUser(id, resp)
	return resp, nil
}

// UpdateUser 用户自助修改资料
func (s *userService) UpdateUser(id uint, req *model.UpdateUserRequest) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}

	if req.RealName != "" {
		user.RealName = req.RealName
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Gender != 0 {
		user.Gender = req.Gender
	}
	if req.Birthday != nil {
		user.Birthday = req.Birthday
	}
	if req.IDCard != "" {
		user.IDCard = req.IDCard
	}
	if req.Address != "" {
		user.Address = req.Address
	}
	if req.Phone != "" {
		existing, err := s.userRepo.FindByPhone(req.Phone)
		if err == nil && existing.ID != id {
			return errors.New("手机号已被其他用户使用")
		}
		user.Phone = req.Phone
	}

	if err := s.userRepo.Update(user); err != nil {
		return err
	}

	s.invalidateCache(id)
	return nil
}

// AdminUpdateUser 管理员修改用户信息（角色、状态等）
func (s *userService) AdminUpdateUser(id uint, req *model.AdminUpdateUserRequest) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}

	if req.Email != "" && req.Email != user.Email {
		existing, err := s.userRepo.FindByEmail(req.Email)
		if err == nil && existing.ID != id {
			return errors.New("邮箱已被其他用户使用")
		}
	}
	if req.Phone != "" && req.Phone != user.Phone {
		existing, err := s.userRepo.FindByPhone(req.Phone)
		if err == nil && existing.ID != id {
			return errors.New("手机号已被其他用户使用")
		}
	}

	fields := make(map[string]interface{})
	if req.RealName != "" {
		fields["real_name"] = req.RealName
	}
	if req.Email != "" {
		fields["email"] = req.Email
	}
	if req.Phone != "" {
		fields["phone"] = req.Phone
	}
	if req.Role != nil {
		fields["role"] = *req.Role
	}
	if req.Status != nil {
		fields["status"] = *req.Status
	}
	if len(fields) == 0 {
		return nil
	}

	if err := s.userRepo.UpdateFields(id, fields); err != nil {
		return err
	}

	s.invalidateCache(id)
	return nil
}

// UpdateUserStatus 启用/禁用用户
func (s *userService) UpdateUserStatus(id uint, status int) error {
	if _, err := s.userRepo.FindByID(id); err != nil {
		return err
	}
	if err := s.userRepo.UpdateFields(id, map[string]interface{}{"status": status}); err != nil {
		return err
	}
	s.invalidateCache(id)
	return nil
}

// ChangePassword 修改密码
func (s *userService) ChangePassword(id uint, req *model.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return errors.New("原密码错误")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	if err := s.userRepo.ChangePassword(id, string(hashedPassword)); err != nil {
		return err
	}

	s.invalidateCache(id)
	return nil
}

// DeleteUser 删除用户
func (s *userService) DeleteUser(id uint) error {
	if err := s.userRepo.Delete(id); err != nil {
		return err
	}
	s.invalidateCache(id)
	return nil
}

// ListUsers 分页查询用户列表
func (s *userService) ListUsers(page, pageSize int, keyword string, role, status int) ([]*model.UserResponse, int64, error) {
	offset := (page - 1) * pageSize
	users, total, err := s.userRepo.Search(keyword, role, status, offset, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]*model.UserResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, user.ToResponse())
	}

	return responses, total, nil
}

// EnsureDefaultAdmin 开发环境下初始化默认管理员账号（admin / admin123）
// 已存在管理员时不做任何处理，生产环境不会调用
func (s *userService) EnsureDefaultAdmin() error {
	if _, err := s.userRepo.FindByUsername("admin"); err == nil {
		return nil
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	admin := &model.User{
		Username: "admin",
		Password: string(hashedPassword),
		Email:    "admin@yiliao.local",
		Phone:    "13800000000",
		RealName: "系统管理员",
		Status:   1,
		Role:     model.RoleAdmin,
	}

	return s.userRepo.Create(admin)
}

// cacheUser 写入用户缓存，缓存失败不影响主流程
func (s *userService) cacheUser(id uint, resp *model.UserResponse) {
	redis := pkginit.GetRedis()
	if redis == nil {
		return
	}
	if err := utils.SetWithExpiration(redis, utils.GenerateCacheKey("user", id), resp, 3*time.Minute); err != nil {
		fmt.Printf("Failed to cache user info: %v\n", err)
	}
}

// invalidateCache 删除用户缓存
func (s *userService) invalidateCache(id uint) {
	redis := pkginit.GetRedis()
	if redis == nil {
		return
	}
	redis.Del(context.Background(), utils.GenerateCacheKey("user", id))
}
