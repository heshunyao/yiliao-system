package client

// DoctorInfo 医生信息
type DoctorInfo struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Title      string `json:"title"`
	Department string `json:"department"`
	Status     int    `json:"status"`
}

// DoctorServiceAPI 定义doctor-service的API接口
type DoctorServiceAPI interface {
	// GetDoctorByID 根据ID获取医生信息
	GetDoctorByID(id uint) (*DoctorInfo, error)
}
