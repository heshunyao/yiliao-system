package repository

import "live-service/internal/model"

// LiveRepository 直播数据访问接口
type LiveRepository interface {
	Create(room *model.LiveRoom) error
	FindByID(id uint) (*model.LiveRoom, error)
	UpdateFields(id uint, fields map[string]interface{}) error
	List(status int, keyword string, offset, limit int) ([]*model.LiveRoom, int64, error)
	Delete(id uint) error
	Count() (int64, error)
	CountByStatus(status int) (int64, error)
}
