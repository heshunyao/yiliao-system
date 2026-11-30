package model

import (
	"time"

	"gorm.io/gorm"
)

// 直播状态
const (
	LiveStatusUpcoming = 0 // 预告（未开播）
	LiveStatusLiving   = 1 // 直播中
	LiveStatusEnded    = 2 // 已结束
)

// LiveStatusName 返回直播状态名称
func LiveStatusName(status int) string {
	switch status {
	case LiveStatusLiving:
		return "直播中"
	case LiveStatusEnded:
		return "已结束"
	default:
		return "未开播"
	}
}

// 录播状态
const (
	RecordingStatusNone      = 0 // 未录制
	RecordingStatusRecording = 1 // 录制中
	RecordingStatusReady     = 2 // 可回放
	RecordingStatusFailed    = 3 // 录制失败
)

// RecordingStatusName 返回录播状态名称
func RecordingStatusName(status int) string {
	switch status {
	case RecordingStatusRecording:
		return "录制中"
	case RecordingStatusReady:
		return "可回放"
	case RecordingStatusFailed:
		return "录制失败"
	default:
		return "未录制"
	}
}

// LiveRoom 直播房间
type LiveRoom struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
	Title       string         `gorm:"type:varchar(200);not null" json:"title"`
	Cover       string         `gorm:"type:varchar(500)" json:"cover"`
	DoctorID    uint           `gorm:"index" json:"doctorId"`
	DoctorName  string         `gorm:"type:varchar(50)" json:"doctorName"`
	Department  string         `gorm:"type:varchar(100)" json:"department"`
	Intro       string         `gorm:"type:text" json:"intro"`
	ScheduledAt *time.Time     `json:"scheduledAt"`
	StartedAt   *time.Time     `json:"startedAt"`
	EndedAt     *time.Time     `json:"endedAt"`
	StreamKey   string         `gorm:"type:varchar(64);index" json:"-"`
	Status      int            `gorm:"type:tinyint;default:0;index;comment:0-未开播,1-直播中,2-已结束" json:"status"`
	// 录播文件地址（本地模拟 OSS 存储的访问地址）
	RecordingURL    string `gorm:"type:varchar(500);comment:录播地址" json:"recordingUrl"`
	RecordingStatus int    `gorm:"type:tinyint;default:0;comment:0-未录制,1-录制中,2-可回放,3-录制失败" json:"recordingStatus"`
}

// CreateLiveRequest 创建直播请求
type CreateLiveRequest struct {
	Title       string `json:"title" binding:"required,max=200"`
	Cover       string `json:"cover"`
	DoctorID    uint   `json:"doctorId" binding:"required"`
	DoctorName  string `json:"doctorName" binding:"required,max=50"`
	Department  string `json:"department"`
	Intro       string `json:"intro"`
	ScheduledAt string `json:"scheduledAt"` // 格式 2006-01-02 15:04
}

// UpdateLiveRequest 更新直播请求
type UpdateLiveRequest struct {
	Title       string `json:"title" binding:"omitempty,max=200"`
	Cover       string `json:"cover"`
	Intro       string `json:"intro"`
	Department  string `json:"department"`
	ScheduledAt string `json:"scheduledAt"`
}

// LiveQueryRequest 直播列表查询条件
type LiveQueryRequest struct {
	Status   int    `form:"status" binding:"omitempty,oneof=-1 0 1 2"`
	Keyword  string `form:"keyword"`
	Page     int    `form:"page" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize" binding:"omitempty,min=1,max=100"`
}

// LiveRoomResponse 直播房间响应
type LiveRoomResponse struct {
	ID                  uint       `json:"id"`
	Title               string     `json:"title"`
	Cover               string     `json:"cover"`
	DoctorID            uint       `json:"doctorId"`
	DoctorName          string     `json:"doctorName"`
	Department          string     `json:"department"`
	Intro               string     `json:"intro"`
	Status              int        `json:"status"`
	StatusName          string     `json:"statusName"`
	ScheduledAt         *time.Time `json:"scheduledAt"`
	StartedAt           *time.Time `json:"startedAt"`
	EndedAt             *time.Time `json:"endedAt"`
	CreatedAt           time.Time  `json:"createdAt"`
	RecordingURL        string     `json:"recordingUrl"`
	RecordingStatus     int        `json:"recordingStatus"`
	RecordingStatusName string     `json:"recordingStatusName"`
	PushURL             string     `json:"pushUrl,omitempty"` // 仅开播管理接口返回
	HLSURL              string     `json:"hlsUrl,omitempty"`
	FLVURL              string     `json:"flvUrl,omitempty"`
}

// LivePlayResponse 播放信息
type LivePlayResponse struct {
	RoomID              uint   `json:"roomId"`
	Title               string `json:"title"`
	Cover               string `json:"cover"`
	DoctorName          string `json:"doctorName"`
	Status              int    `json:"status"`
	StatusName          string `json:"statusName"`
	HLSURL              string `json:"hlsUrl"`
	FLVURL              string `json:"flvUrl"`
	RecordingURL        string `json:"recordingUrl"`
	RecordingStatus     int    `json:"recordingStatus"`
	RecordingStatusName string `json:"recordingStatusName"`
}

// LiveStatsResponse 直播统计
type LiveStatsResponse struct {
	Total    int64 `json:"total"`
	Living   int64 `json:"living"`
	Upcoming int64 `json:"upcoming"`
}

// ToResponse 转换为响应结构
func (r *LiveRoom) ToResponse() *LiveRoomResponse {
	return &LiveRoomResponse{
		ID:                  r.ID,
		Title:               r.Title,
		Cover:               r.Cover,
		DoctorID:            r.DoctorID,
		DoctorName:          r.DoctorName,
		Department:          r.Department,
		Intro:               r.Intro,
		Status:              r.Status,
		StatusName:          LiveStatusName(r.Status),
		ScheduledAt:         r.ScheduledAt,
		StartedAt:           r.StartedAt,
		EndedAt:             r.EndedAt,
		CreatedAt:           r.CreatedAt,
		RecordingURL:        r.RecordingURL,
		RecordingStatus:     r.RecordingStatus,
		RecordingStatusName: RecordingStatusName(r.RecordingStatus),
	}
}
