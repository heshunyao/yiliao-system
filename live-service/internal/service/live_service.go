package service

import (
	"errors"
	"live-service/internal/model"
)

// 业务错误
var (
	ErrLiveNotFound     = errors.New("直播不存在")
	ErrLiveAlreadyOnAir = errors.New("该直播正在直播中")
	ErrLiveNotOnAir     = errors.New("该直播当前不在直播中")
	ErrInvalidScheduled = errors.New("计划开播时间格式错误，应为 2006-01-02 15:04")
)

// LiveService 直播业务接口
type LiveService interface {
	CreateRoom(req *model.CreateLiveRequest) (*model.LiveRoomResponse, error)
	UpdateRoom(id uint, req *model.UpdateLiveRequest) error
	StartRoom(id uint) (*model.LiveRoomResponse, error)
	StopRoom(id uint) (*model.LiveRoomResponse, error)
	DeleteRoom(id uint) error
	GetRoom(id uint) (*model.LiveRoomResponse, error)
	GetPlayInfo(id uint) (*model.LivePlayResponse, error)
	ListRooms(req *model.LiveQueryRequest) ([]*model.LiveRoomResponse, int64, error)
	GetStats() (*model.LiveStatsResponse, error)
}
