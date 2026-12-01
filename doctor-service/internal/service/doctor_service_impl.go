package service

import (
	"doctor-service/internal/model"
	"doctor-service/internal/repository"
	"errors"
	"time"
)

type doctorService struct {
	doctorRepo repository.DoctorRepository
}

type scheduleService struct {
	scheduleRepo repository.ScheduleRepository
	doctorRepo   repository.DoctorRepository
}

func NewDoctorService(doctorRepo repository.DoctorRepository) DoctorService {
	return &doctorService{
		doctorRepo: doctorRepo,
	}
}

func NewScheduleService(scheduleRepo repository.ScheduleRepository, doctorRepo repository.DoctorRepository) ScheduleService {
	return &scheduleService{
		scheduleRepo: scheduleRepo,
		doctorRepo:   doctorRepo,
	}
}

func (s *doctorService) CreateDoctor(req *model.CreateDoctorRequest) (*model.DoctorResponse, error) {
	doctor := &model.Doctor{
		Name:       req.Name,
		Department: req.Department,
		Title:      req.Title,
		Phone:      req.Phone,
		Email:      req.Email,
		Avatar:     req.Avatar,
		Status:     1,
	}

	if err := s.doctorRepo.Create(doctor); err != nil {
		return nil, err
	}

	return &model.DoctorResponse{
		ID:         doctor.ID,
		Name:       doctor.Name,
		Department: doctor.Department,
		Title:      doctor.Title,
		Phone:      doctor.Phone,
		Email:      doctor.Email,
		Avatar:     doctor.Avatar,
		Status:     doctor.Status,
		CreatedAt:  doctor.CreatedAt,
		UpdatedAt:  doctor.UpdatedAt,
	}, nil
}

func (s *doctorService) GetDoctorByID(id uint) (*model.DoctorResponse, error) {
	doctor, err := s.doctorRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return &model.DoctorResponse{
		ID:         doctor.ID,
		Name:       doctor.Name,
		Department: doctor.Department,
		Title:      doctor.Title,
		Phone:      doctor.Phone,
		Email:      doctor.Email,
		Avatar:     doctor.Avatar,
		Status:     doctor.Status,
		CreatedAt:  doctor.CreatedAt,
		UpdatedAt:  doctor.UpdatedAt,
	}, nil
}

func (s *doctorService) ListDoctors(page, pageSize int) ([]*model.DoctorResponse, int64, error) {
	doctors, total, err := s.doctorRepo.FindAll(page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]*model.DoctorResponse, len(doctors))
	for i, doctor := range doctors {
		responses[i] = &model.DoctorResponse{
			ID:         doctor.ID,
			Name:       doctor.Name,
			Department: doctor.Department,
			Title:      doctor.Title,
			Phone:      doctor.Phone,
			Email:      doctor.Email,
			Avatar:     doctor.Avatar,
			Status:     doctor.Status,
			CreatedAt:  doctor.CreatedAt,
			UpdatedAt:  doctor.UpdatedAt,
		}
	}

	return responses, total, nil
}

func (s *doctorService) UpdateDoctor(id uint, req *model.UpdateDoctorRequest) error {
	doctor, err := s.doctorRepo.FindByID(id)
	if err != nil {
		return err
	}

	if req.Name != "" {
		doctor.Name = req.Name
	}
	if req.Department != "" {
		doctor.Department = req.Department
	}
	if req.Title != "" {
		doctor.Title = req.Title
	}
	if req.Phone != "" {
		doctor.Phone = req.Phone
	}
	if req.Email != "" {
		doctor.Email = req.Email
	}
	if req.Avatar != "" {
		doctor.Avatar = req.Avatar
	}
	if req.Status != 0 {
		doctor.Status = req.Status
	}

	return s.doctorRepo.Update(doctor)
}

func (s *doctorService) DeleteDoctor(id uint) error {
	return s.doctorRepo.Delete(id)
}

func (s *doctorService) GetDoctorsByDepartment(department string) ([]*model.DoctorResponse, error) {
	doctors, err := s.doctorRepo.FindByDepartment(department)
	if err != nil {
		return nil, err
	}

	responses := make([]*model.DoctorResponse, len(doctors))
	for i, doctor := range doctors {
		responses[i] = &model.DoctorResponse{
			ID:         doctor.ID,
			Name:       doctor.Name,
			Department: doctor.Department,
			Title:      doctor.Title,
			Phone:      doctor.Phone,
			Email:      doctor.Email,
			Avatar:     doctor.Avatar,
			Status:     doctor.Status,
			CreatedAt:  doctor.CreatedAt,
			UpdatedAt:  doctor.UpdatedAt,
		}
	}

	return responses, nil
}

// GetDoctorStats 获取医生统计（总数、本月新增）
func (s *doctorService) GetDoctorStats() (*model.DoctorStats, error) {
	total, err := s.doctorRepo.Count()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	nextMonthStart := monthStart.AddDate(0, 1, 0)
	newThisMonth, err := s.doctorRepo.CountCreatedBetween(monthStart, nextMonthStart)
	if err != nil {
		return nil, err
	}

	return &model.DoctorStats{
		Total:        total,
		NewThisMonth: newThisMonth,
	}, nil
}

func (s *scheduleService) CreateSchedule(req *model.CreateScheduleRequest) (*model.ScheduleResponse, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, errors.New("日期格式无效")
	}

	startTimeStr := req.Date + " " + req.StartTime
	startTime, err := time.ParseInLocation("2006-01-02 15:04", startTimeStr, time.Local)
	if err != nil {
		return nil, errors.New("开始时间格式无效")
	}

	endTimeStr := req.Date + " " + req.EndTime
	endTime, err := time.ParseInLocation("2006-01-02 15:04", endTimeStr, time.Local)
	if err != nil {
		return nil, errors.New("结束时间格式无效")
	}

	if startTime.After(endTime) {
		return nil, errors.New("开始时间不能晚于结束时间")
	}

	schedule := &model.Schedule{
		DoctorID:  req.DoctorID,
		Date:      date,
		StartTime: startTime,
		EndTime:   endTime,
		Status:    req.Status,
		Available: req.Available,
	}

	if schedule.Status == 0 {
		schedule.Status = 1
	}
	if schedule.Available == 0 {
		schedule.Available = 10
	}

	if err := s.scheduleRepo.Create(schedule); err != nil {
		return nil, err
	}

	return s.convertToScheduleResponse(schedule)
}

func (s *scheduleService) GetScheduleByID(id uint) (*model.ScheduleResponse, error) {
	schedule, err := s.scheduleRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return s.convertToScheduleResponse(schedule)
}

func (s *scheduleService) ListSchedules(page, pageSize int) ([]*model.ScheduleResponse, int64, error) {
	schedules, total, err := s.scheduleRepo.FindAll(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	resp, err := s.convertToScheduleResponses(schedules)
	if err != nil {
		return nil, 0, err
	}
	return resp, total, nil
}

func (s *scheduleService) GetSchedulesByDoctorID(doctorID uint) ([]*model.ScheduleResponse, error) {
	schedules, err := s.scheduleRepo.FindByDoctorID(doctorID)
	if err != nil {
		return nil, err
	}

	return s.convertToScheduleResponses(schedules)
}

func (s *scheduleService) GetSchedulesByDate(date string) ([]*model.ScheduleResponse, error) {
	schedules, err := s.scheduleRepo.FindByDate(date)
	if err != nil {
		return nil, err
	}

	return s.convertToScheduleResponses(schedules)
}

func (s *scheduleService) GetSchedulesByDoctorAndDate(doctorID uint, date string) ([]*model.ScheduleResponse, error) {
	schedules, err := s.scheduleRepo.FindByDoctorAndDate(doctorID, date)
	if err != nil {
		return nil, err
	}

	return s.convertToScheduleResponses(schedules)
}

func (s *scheduleService) UpdateSchedule(id uint, req *model.UpdateScheduleRequest) error {
	schedule, err := s.scheduleRepo.FindByID(id)
	if err != nil {
		return err
	}

	if req.Status != 0 {
		schedule.Status = req.Status
	}
	if req.Available != 0 {
		schedule.Available = req.Available
	}

	return s.scheduleRepo.Update(schedule)
}

func (s *scheduleService) DeleteSchedule(id uint) error {
	return s.scheduleRepo.Delete(id)
}

func (s *scheduleService) convertToScheduleResponse(schedule *model.Schedule) (*model.ScheduleResponse, error) {
	response := &model.ScheduleResponse{
		ID:        schedule.ID,
		DoctorID:  schedule.DoctorID,
		Date:      schedule.Date.Format("2006-01-02"),
		StartTime: schedule.StartTime.Local().Format("15:04"),
		EndTime:   schedule.EndTime.Local().Format("15:04"),
		Status:    schedule.Status,
		Available: schedule.Available,
		CreatedAt: schedule.CreatedAt,
		UpdatedAt: schedule.UpdatedAt,
	}

	if schedule.Doctor.ID != 0 {
		response.Doctor = model.DoctorResponse{
			ID:         schedule.Doctor.ID,
			Name:       schedule.Doctor.Name,
			Department: schedule.Doctor.Department,
			Title:      schedule.Doctor.Title,
			Phone:      schedule.Doctor.Phone,
			Email:      schedule.Doctor.Email,
			Avatar:     schedule.Doctor.Avatar,
			Status:     schedule.Doctor.Status,
			CreatedAt:  schedule.Doctor.CreatedAt,
			UpdatedAt:  schedule.Doctor.UpdatedAt,
		}
	}

	return response, nil
}

func (s *scheduleService) convertToScheduleResponses(schedules []*model.Schedule) ([]*model.ScheduleResponse, error) {
	responses := make([]*model.ScheduleResponse, len(schedules))
	for i, schedule := range schedules {
		response, err := s.convertToScheduleResponse(schedule)
		if err != nil {
			return nil, err
		}
		responses[i] = response
	}
	return responses, nil
}
