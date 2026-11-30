package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"department-service/internal/model"
	"department-service/internal/service"

	response "yiliao_system/pkg/response"
)

// DepartmentHandler 科室 HTTP 处理器
type DepartmentHandler struct {
	departmentService service.DepartmentService
}

// NewDepartmentHandler 创建科室处理器
func NewDepartmentHandler(departmentService service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{departmentService: departmentService}
}

// CreateDepartment 创建科室
func (h *DepartmentHandler) CreateDepartment(c *gin.Context) {
	var req model.CreateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	department, err := h.departmentService.CreateDepartment(&req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, department)
}

// GetDepartmentByID 查询科室详情
func (h *DepartmentHandler) GetDepartmentByID(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	department, err := h.departmentService.GetDepartmentByID(id)
	if err != nil {
		response.NotFound(c, "科室不存在")
		return
	}

	response.OK(c, department)
}

// ListDepartments 分页查询科室列表
func (h *DepartmentHandler) ListDepartments(c *gin.Context) {
	page, pageSize := pagination(c)

	result, err := h.departmentService.ListDepartments(page, pageSize)
	if err != nil {
		response.ServerError(c, "获取科室列表失败")
		return
	}

	response.Page(c, result.Departments, result.Total, page, pageSize)
}

// UpdateDepartment 更新科室
func (h *DepartmentHandler) UpdateDepartment(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	var req model.UpdateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	if err := h.departmentService.UpdateDepartment(id, &req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, nil)
}

// DeleteDepartment 删除科室
func (h *DepartmentHandler) DeleteDepartment(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	if err := h.departmentService.DeleteDepartment(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, nil)
}

// GetDepartmentWithDoctors 查询科室及其医生
func (h *DepartmentHandler) GetDepartmentWithDoctors(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	result, err := h.departmentService.GetDepartmentWithDoctors(id)
	if err != nil {
		response.NotFound(c, "获取科室及医生信息失败")
		return
	}

	response.OK(c, result)
}

// pathID 解析路径参数 :id
func pathID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "科室ID格式无效")
		return 0, false
	}
	return uint(id), true
}

// pagination 解析分页参数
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
