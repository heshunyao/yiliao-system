package service

import (
	"doctor-service/internal/model"
)

// DoctorService 医生服务接口
// 定义医生相关的业务逻辑方法
type DoctorService interface {
	// CreateDoctor 创建医生
	// 参数:
	//   req: 创建医生的请求信息
	// 返回:
	//   创建成功的医生响应信息和可能的错误
	CreateDoctor(req *model.CreateDoctorRequest) (*model.DoctorResponse, error)

	// GetDoctorByID 根据ID获取医生信息
	// 参数:
	//   id: 医生ID
	// 返回:
	//   医生响应信息和可能的错误
	GetDoctorByID(id uint) (*model.DoctorResponse, error)

	// ListDoctors 获取医生列表（分页）
	// 参数:
	//   page: 当前页码
	//   pageSize: 每页记录数
	// 返回:
	//   医生列表、总记录数和可能的错误
	ListDoctors(page, pageSize int) ([]*model.DoctorResponse, int64, error)

	// UpdateDoctor 更新医生信息
	// 参数:
	//   id: 医生ID
	//   req: 更新医生的请求信息
	// 返回:
	//   更新操作的错误信息
	UpdateDoctor(id uint, req *model.UpdateDoctorRequest) error

	// DeleteDoctor 删除医生
	// 参数:
	//   id: 医生ID
	// 返回:
	//   删除操作的错误信息
	DeleteDoctor(id uint) error

	// GetDoctorsByDepartment 根据科室获取医生列表
	// 参数:
	//   department: 科室名称
	// 返回:
	//   医生列表和可能的错误
	GetDoctorsByDepartment(department string) ([]*model.DoctorResponse, error)

	// GetDoctorStats 获取医生统计（总数、本月新增）
	// 返回:
	//   医生统计信息和可能的错误
	GetDoctorStats() (*model.DoctorStats, error)
}

// ScheduleService 排班服务接口
// 定义医生排班相关的业务逻辑方法
type ScheduleService interface {
	// CreateSchedule 创建排班
	// 参数:
	//   req: 创建排班的请求信息
	// 返回:
	//   创建成功的排班响应信息和可能的错误
	CreateSchedule(req *model.CreateScheduleRequest) (*model.ScheduleResponse, error)

	// GetScheduleByID 根据ID获取排班信息
	// 参数:
	//   id: 排班ID
	// 返回:
	//   排班响应信息和可能的错误
	GetScheduleByID(id uint) (*model.ScheduleResponse, error)

	// ListSchedules 获取排班列表（分页）
	ListSchedules(page, pageSize int) ([]*model.ScheduleResponse, int64, error)

	// GetSchedulesByDoctorID 根据医生ID获取排班列表
	// 参数:
	//   doctorID: 医生ID
	// 返回:
	//   排班列表和可能的错误
	GetSchedulesByDoctorID(doctorID uint) ([]*model.ScheduleResponse, error)

	// GetSchedulesByDate 根据日期获取排班列表
	// 参数:
	//   date: 日期（格式：2006-01-02）
	// 返回:
	//   排班列表和可能的错误
	GetSchedulesByDate(date string) ([]*model.ScheduleResponse, error)

	// GetSchedulesByDoctorAndDate 根据医生ID和日期获取排班列表
	// 参数:
	//   doctorID: 医生ID
	//   date: 日期（格式：2006-01-02）
	// 返回:
	//   排班列表和可能的错误
	GetSchedulesByDoctorAndDate(doctorID uint, date string) ([]*model.ScheduleResponse, error)

	// UpdateSchedule 更新排班信息
	// 参数:
	//   id: 排班ID
	//   req: 更新排班的请求信息
	// 返回:
	//   更新操作的错误信息
	UpdateSchedule(id uint, req *model.UpdateScheduleRequest) error

	// DeleteSchedule 删除排班
	// 参数:
	//   id: 排班ID
	// 返回:
	//   删除操作的错误信息
	DeleteSchedule(id uint) error
}
