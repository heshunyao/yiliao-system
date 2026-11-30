package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"live-service/internal/model"
	"live-service/internal/service"

	response "yiliao_system/pkg/response"
)

// LiveHandler 直播 HTTP 处理器
type LiveHandler struct {
	liveService service.LiveService
}

// NewLiveHandler 创建直播处理器
func NewLiveHandler(liveService service.LiveService) *LiveHandler {
	return &LiveHandler{liveService: liveService}
}

// CreateRoom 创建直播
func (h *LiveHandler) CreateRoom(c *gin.Context) {
	var req model.CreateLiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	room, err := h.liveService.CreateRoom(&req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, room)
}

// UpdateRoom 更新直播
func (h *LiveHandler) UpdateRoom(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	var req model.UpdateLiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	if err := h.liveService.UpdateRoom(id, &req); err != nil {
		writeServiceError(c, err)
		return
	}

	response.OK(c, nil)
}

// StartRoom 开播
func (h *LiveHandler) StartRoom(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	room, err := h.liveService.StartRoom(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.OK(c, room)
}

// StopRoom 下播
func (h *LiveHandler) StopRoom(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	room, err := h.liveService.StopRoom(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.OK(c, room)
}

// DeleteRoom 删除直播
func (h *LiveHandler) DeleteRoom(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	if err := h.liveService.DeleteRoom(id); err != nil {
		writeServiceError(c, err)
		return
	}

	response.OK(c, nil)
}

// GetRoom 查询直播详情
func (h *LiveHandler) GetRoom(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	room, err := h.liveService.GetRoom(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.OK(c, room)
}

// GetPlayInfo 获取播放信息
func (h *LiveHandler) GetPlayInfo(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	info, err := h.liveService.GetPlayInfo(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.OK(c, info)
}

// ListRooms 分页查询直播列表
func (h *LiveHandler) ListRooms(c *gin.Context) {
	req := model.LiveQueryRequest{Status: -1}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	list, total, err := h.liveService.ListRooms(&req)
	if err != nil {
		response.ServerError(c, "获取直播列表失败")
		return
	}

	page, pageSize := req.Page, req.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	response.Page(c, list, total, page, pageSize)
}

// GetStats 直播统计
func (h *LiveHandler) GetStats(c *gin.Context) {
	stats, err := h.liveService.GetStats()
	if err != nil {
		response.ServerError(c, "获取直播统计失败")
		return
	}
	response.OK(c, stats)
}

// pathID 解析路径参数 :id
func pathID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "直播ID格式无效")
		return 0, false
	}
	return uint(id), true
}

// writeServiceError 将业务错误映射为统一响应
func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrLiveNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, service.ErrLiveAlreadyOnAir),
		errors.Is(err, service.ErrLiveNotOnAir),
		errors.Is(err, service.ErrInvalidScheduled):
		response.BadRequest(c, err.Error())
	default:
		response.ServerError(c, "直播服务处理失败")
	}
}
