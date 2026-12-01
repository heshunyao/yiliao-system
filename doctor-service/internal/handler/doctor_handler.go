package handler

import (
	"log"
	"net/http"
	"strconv"

	"doctor-service/internal/model"
	"doctor-service/internal/service"

	"github.com/gin-gonic/gin"

	"yiliao_system/pkg/constants"
	response "yiliao_system/pkg/response"
)

type DoctorHandler struct {
	doctorService   service.DoctorService
	scheduleService service.ScheduleService
}

func NewDoctorHandler(doctorService service.DoctorService, scheduleService service.ScheduleService) *DoctorHandler {
	return &DoctorHandler{
		doctorService:   doctorService,
		scheduleService: scheduleService,
	}
}

func (h *DoctorHandler) CreateDoctor(c *gin.Context) {
	var req model.CreateDoctorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("创建医生参数绑定失败: %+v", err)
		response.BadRequest(c, "请求参数无效")
		return
	}

	doctor, err := h.doctorService.CreateDoctor(&req)
	if err != nil {
		log.Printf("创建医生失败: %+v", err)
		response.ServerError(c, "创建医生失败")
		return
	}

	response.Created(c, doctor)
}

func (h *DoctorHandler) GetDoctorByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "医生ID格式无效")
		return
	}

	doctor, err := h.doctorService.GetDoctorByID(uint(id))
	if err != nil {
		log.Printf("获取医生失败: id=%s, err=%+v", idStr, err)
		response.Fail(c, http.StatusNotFound, constants.DoctorNotFound, "医生不存在")
		return
	}

	response.OK(c, doctor)
}

func (h *DoctorHandler) ListDoctors(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	doctors, total, err := h.doctorService.ListDoctors(page, pageSize)
	if err != nil {
		log.Printf("获取医生列表失败: %+v", err)
		response.ServerError(c, "获取医生列表失败")
		return
	}

	response.Page(c, doctors, total, page, pageSize)
}

func (h *DoctorHandler) UpdateDoctor(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "医生ID格式无效")
		return
	}

	var req model.UpdateDoctorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("更新医生参数绑定失败: id=%s, err=%+v", idStr, err)
		response.BadRequest(c, "请求参数无效")
		return
	}

	if err := h.doctorService.UpdateDoctor(uint(id), &req); err != nil {
		log.Printf("更新医生失败: id=%s, err=%+v", idStr, err)
		response.ServerError(c, "更新医生失败")
		return
	}

	response.OK(c, nil)
}

func (h *DoctorHandler) DeleteDoctor(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "医生ID格式无效")
		return
	}

	if err := h.doctorService.DeleteDoctor(uint(id)); err != nil {
		log.Printf("删除医生失败: id=%s, err=%+v", idStr, err)
		response.ServerError(c, "删除医生失败")
		return
	}

	response.OK(c, nil)
}

// GetDoctorStats 获取医生统计
func (h *DoctorHandler) GetDoctorStats(c *gin.Context) {
	stats, err := h.doctorService.GetDoctorStats()
	if err != nil {
		log.Printf("获取医生统计失败: %+v", err)
		response.ServerError(c, "获取医生统计失败")
		return
	}

	response.OK(c, stats)
}

func (h *DoctorHandler) GetDoctorsByDepartment(c *gin.Context) {
	department := c.Query("department")
	if department == "" {
		response.BadRequest(c, "科室参数不能为空")
		return
	}

	doctors, err := h.doctorService.GetDoctorsByDepartment(department)
	if err != nil {
		log.Printf("获取科室医生失败: department=%s, err=%+v", department, err)
		response.ServerError(c, "获取科室医生失败")
		return
	}

	response.OK(c, doctors)
}

func (h *DoctorHandler) CreateSchedule(c *gin.Context) {
	var req model.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("创建排班参数绑定失败: %+v", err)
		response.BadRequest(c, "请求参数无效")
		return
	}

	schedule, err := h.scheduleService.CreateSchedule(&req)
	if err != nil {
		log.Printf("创建排班失败: %+v", err)
		response.ServerError(c, "创建排班失败")
		return
	}

	response.Created(c, schedule)
}

func (h *DoctorHandler) ListSchedules(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	schedules, total, err := h.scheduleService.ListSchedules(page, pageSize)
	if err != nil {
		log.Printf("获取排班列表失败: %+v", err)
		response.ServerError(c, "获取排班列表失败")
		return
	}

	response.Page(c, schedules, total, page, pageSize)
}

func (h *DoctorHandler) GetScheduleByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "排班ID格式无效")
		return
	}

	schedule, err := h.scheduleService.GetScheduleByID(uint(id))
	if err != nil {
		log.Printf("获取排班失败: id=%s, err=%+v", idStr, err)
		response.Fail(c, http.StatusNotFound, constants.ScheduleNotFound, "排班不存在")
		return
	}

	response.OK(c, schedule)
}

func (h *DoctorHandler) GetSchedulesByDoctorID(c *gin.Context) {
	doctorIDStr := c.Query("doctorId")
	doctorID, err := strconv.ParseUint(doctorIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "医生ID格式无效")
		return
	}

	schedules, err := h.scheduleService.GetSchedulesByDoctorID(uint(doctorID))
	if err != nil {
		log.Printf("获取医生排班失败: doctorId=%s, err=%+v", doctorIDStr, err)
		response.ServerError(c, "获取医生排班失败")
		return
	}

	response.OK(c, schedules)
}

func (h *DoctorHandler) GetSchedulesByDate(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		response.BadRequest(c, "日期参数不能为空")
		return
	}

	schedules, err := h.scheduleService.GetSchedulesByDate(date)
	if err != nil {
		log.Printf("获取日期排班失败: date=%s, err=%+v", date, err)
		response.ServerError(c, "获取日期排班失败")
		return
	}

	response.OK(c, schedules)
}

func (h *DoctorHandler) GetSchedulesByDoctorAndDate(c *gin.Context) {
	doctorIDStr := c.Query("doctorId")
	date := c.Query("date")

	doctorID, err := strconv.ParseUint(doctorIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "医生ID格式无效")
		return
	}

	if date == "" {
		response.BadRequest(c, "日期参数不能为空")
		return
	}

	schedules, err := h.scheduleService.GetSchedulesByDoctorAndDate(uint(doctorID), date)
	if err != nil {
		log.Printf("获取医生日期排班失败: doctorId=%s, date=%s, err=%+v", doctorIDStr, date, err)
		response.ServerError(c, "获取医生日期排班失败")
		return
	}

	response.OK(c, schedules)
}

func (h *DoctorHandler) UpdateSchedule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "排班ID格式无效")
		return
	}

	var req model.UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("更新排班参数绑定失败: id=%s, err=%+v", idStr, err)
		response.BadRequest(c, "请求参数无效")
		return
	}

	if err := h.scheduleService.UpdateSchedule(uint(id), &req); err != nil {
		log.Printf("更新排班失败: id=%s, err=%+v", idStr, err)
		response.ServerError(c, "更新排班失败")
		return
	}

	response.OK(c, nil)
}

func (h *DoctorHandler) DeleteSchedule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "排班ID格式无效")
		return
	}

	if err := h.scheduleService.DeleteSchedule(uint(id)); err != nil {
		log.Printf("删除排班失败: id=%s, err=%+v", idStr, err)
		response.ServerError(c, "删除排班失败")
		return
	}

	response.OK(c, nil)
}
