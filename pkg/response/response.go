package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"yiliao_system/pkg/constants"
)

// Body 统一响应结构
// 所有对外接口固定返回 { code, message, data, traceId }，字段统一使用小驼峰命名
type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	TraceID string      `json:"traceId,omitempty"`
}

// PageData 统一分页结构
type PageData struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

// traceID 从网关注入的请求头中获取链路追踪ID
func traceID(c *gin.Context) string {
	return c.GetHeader("X-Trace-ID")
}

// OK 成功响应
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{
		Code:    int(constants.Success),
		Message: constants.Success.Message(),
		Data:    data,
		TraceID: traceID(c),
	})
}

// Created 创建成功响应
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Body{
		Code:    int(constants.Success),
		Message: constants.Success.Message(),
		Data:    data,
		TraceID: traceID(c),
	})
}

// Page 分页响应
func Page(c *gin.Context, list interface{}, total int64, page, pageSize int) {
	OK(c, PageData{List: list, Total: total, Page: page, PageSize: pageSize})
}

// Fail 自定义错误响应，message 为空时使用错误码默认文案
func Fail(c *gin.Context, status int, code constants.ErrorCode, message string) {
	if message == "" {
		message = code.Message()
	}
	c.JSON(status, Body{
		Code:    int(code),
		Message: message,
		TraceID: traceID(c),
	})
}

// BadRequest 参数错误
func BadRequest(c *gin.Context, message string) {
	Fail(c, http.StatusBadRequest, constants.ParamInvalid, message)
}

// Unauthorized 未认证
func Unauthorized(c *gin.Context, message string) {
	Fail(c, http.StatusUnauthorized, constants.Unauthorized, message)
}

// Forbidden 无权限
func Forbidden(c *gin.Context, message string) {
	Fail(c, http.StatusForbidden, constants.Forbidden, message)
}

// NotFound 资源不存在
func NotFound(c *gin.Context, message string) {
	Fail(c, http.StatusNotFound, constants.ResourceNotFound, message)
}

// ServerError 服务端错误
func ServerError(c *gin.Context, message string) {
	Fail(c, http.StatusInternalServerError, constants.SystemError, message)
}
