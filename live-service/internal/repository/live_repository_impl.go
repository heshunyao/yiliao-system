package repository

import (
	"live-service/internal/model"

	"gorm.io/gorm"
)

type liveRepository struct {
	db *gorm.DB
}

// NewLiveRepository 创建直播数据访问实例
func NewLiveRepository(db *gorm.DB) LiveRepository {
	return &liveRepository{db: db}
}

// Create 创建直播房间
func (r *liveRepository) Create(room *model.LiveRoom) error {
	return r.db.Create(room).Error
}

// FindByID 根据ID查询直播房间
func (r *liveRepository) FindByID(id uint) (*model.LiveRoom, error) {
	var room model.LiveRoom
	if err := r.db.First(&room, id).Error; err != nil {
		return nil, err
	}
	return &room, nil
}

// UpdateFields 更新指定字段
func (r *liveRepository) UpdateFields(id uint, fields map[string]interface{}) error {
	return r.db.Model(&model.LiveRoom{}).Where("id = ?", id).Updates(fields).Error
}

// List 分页查询直播房间，status 为 -1 表示不过滤
func (r *liveRepository) List(status int, keyword string, offset, limit int) ([]*model.LiveRoom, int64, error) {
	query := r.db.Model(&model.LiveRoom{})
	if status >= 0 {
		query = query.Where("status = ?", status)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title LIKE ? OR doctor_name LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rooms []*model.LiveRoom
	if err := query.Order("id DESC").Offset(offset).Limit(limit).Find(&rooms).Error; err != nil {
		return nil, 0, err
	}
	return rooms, total, nil
}

// Delete 软删除直播房间
func (r *liveRepository) Delete(id uint) error {
	return r.db.Delete(&model.LiveRoom{}, id).Error
}

// Count 统计直播总数
func (r *liveRepository) Count() (int64, error) {
	var total int64
	err := r.db.Model(&model.LiveRoom{}).Count(&total).Error
	return total, err
}

// CountByStatus 统计指定状态的直播数量
func (r *liveRepository) CountByStatus(status int) (int64, error) {
	var total int64
	err := r.db.Model(&model.LiveRoom{}).Where("status = ?", status).Count(&total).Error
	return total, err
}
