package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"user-service/internal/model"
	"user-service/internal/service"

	response "yiliao_system/pkg/response"
)

// UserHandler 用户 HTTP 处理器
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// Register 用户注册（公开）
func (h *UserHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	user, err := h.userService.Register(&req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, user)
}

// Login 用户登录
func (h *UserHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	resp, err := h.userService.Login(&req, c.ClientIP())
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	response.OK(c, resp)
}

// GetProfile 获取当前登录用户资料
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		response.NotFound(c, "用户不存在")
		return
	}

	response.OK(c, user)
}

// UpdateProfile 修改当前登录用户资料
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	if err := h.userService.UpdateUser(userID, &req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, nil)
}

// ChangePassword 修改当前登录用户密码
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req model.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	if err := h.userService.ChangePassword(userID, &req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, nil)
}

// CreateUser 管理员创建用户
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req model.AdminCreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	user, err := h.userService.CreateUser(&req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, user)
}

// GetUserByID 管理员查询用户详情
func (h *UserHandler) GetUserByID(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	user, err := h.userService.GetUserByID(id)
	if err != nil {
		response.NotFound(c, "用户不存在")
		return
	}

	response.OK(c, user)
}

// AdminUpdateUser 管理员修改用户信息
func (h *UserHandler) AdminUpdateUser(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	var req model.AdminUpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	if err := h.userService.AdminUpdateUser(id, &req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, nil)
}

// UpdateUserStatus 管理员启用/禁用用户
func (h *UserHandler) UpdateUserStatus(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	var req model.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	if err := h.userService.UpdateUserStatus(id, req.Status); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, nil)
}

// ListUsers 管理员分页查询用户列表
func (h *UserHandler) ListUsers(c *gin.Context) {
	page, pageSize := pagination(c)
	keyword := c.Query("keyword")

	role, _ := strconv.Atoi(c.DefaultQuery("role", "0"))
	status := -1
	if v := c.Query("status"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			status = parsed
		}
	}

	users, total, err := h.userService.ListUsers(page, pageSize, keyword, role, status)
	if err != nil {
		response.ServerError(c, "获取用户列表失败")
		return
	}

	response.Page(c, users, total, page, pageSize)
}

// DeleteUser 管理员删除用户
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	if err := h.userService.DeleteUser(id); err != nil {
		response.ServerError(c, "删除用户失败")
		return
	}

	response.OK(c, nil)
}

// currentUserID 从上下文提取当前用户ID（由鉴权中间件写入）
func currentUserID(c *gin.Context) (uint, bool) {
	value, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "未授权，请先登录")
		return 0, false
	}

	userID, ok := value.(uint)
	if !ok || userID == 0 {
		response.Unauthorized(c, "登录状态无效")
		return 0, false
	}

	return userID, true
}

// pathID 解析路径参数 :id
func pathID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID 格式无效")
		return 0, false
	}
	return uint(id), true
}

// pagination 解析分页参数，默认第 1 页、每页 10 条，最多 100 条
func pagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	return page, pageSize
}
