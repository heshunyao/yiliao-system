package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"live-service/internal/config"
	"live-service/internal/model"
	"live-service/internal/repository"

	"gorm.io/gorm"
)

const scheduledLayout = "2006-01-02 15:04"

// mediaModeHLSPath 路径式 HLS 输出，播放地址为 {app}/{stream}/index.m3u8
// 适用于 mediamtx、node-media-server 等本地媒体服务器；srs 则为 {app}/{stream}.m3u8
const mediaModeHLSPath = "hls_path"

type liveService struct {
	repo repository.LiveRepository
	cfg  config.Config
	rec  *recorderManager
}

// NewLiveService 创建直播业务实例
func NewLiveService(repo repository.LiveRepository, cfg config.Config) LiveService {
	return &liveService{
		repo: repo,
		cfg:  cfg,
		rec: newRecorderManager(
			cfg.Live.Recording.Enabled,
			cfg.Live.Recording.FFmpegPath,
			cfg.Live.Recording.StorageDir,
			cfg.Live.Recording.PublicBaseURL,
		),
	}
}

// mediaURLs 根据 streamKey 生成推流与播放地址
func (s *liveService) mediaURLs(streamKey string) (pushURL, hlsURL, flvURL string) {
	pushURL = fmt.Sprintf("rtmp://%s:%d/%s/%s", s.cfg.Live.PushHost, s.cfg.Live.RTMPPort, s.cfg.Live.App, streamKey)
	if s.cfg.Live.MediaMode == mediaModeHLSPath {
		hlsURL = fmt.Sprintf("http://%s:%d/%s/%s/index.m3u8", s.cfg.Live.MediaHost, s.cfg.Live.HTTPPort, s.cfg.Live.App, streamKey)
		return
	}
	hlsURL = fmt.Sprintf("http://%s:%d/%s/%s.m3u8", s.cfg.Live.MediaHost, s.cfg.Live.HTTPPort, s.cfg.Live.App, streamKey)
	flvURL = fmt.Sprintf("http://%s:%d/%s/%s.flv", s.cfg.Live.MediaHost, s.cfg.Live.HTTPPort, s.cfg.Live.App, streamKey)
	return
}

// newStreamKey 生成随机推流密钥
func newStreamKey() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// parseScheduledAt 解析计划开播时间
func parseScheduledAt(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	t, err := time.ParseInLocation(scheduledLayout, value, time.Local)
	if err != nil {
		return nil, ErrInvalidScheduled
	}
	return &t, nil
}

// CreateRoom 创建直播房间
func (s *liveService) CreateRoom(req *model.CreateLiveRequest) (*model.LiveRoomResponse, error) {
	scheduledAt, err := parseScheduledAt(req.ScheduledAt)
	if err != nil {
		return nil, err
	}

	room := &model.LiveRoom{
		Title:       req.Title,
		Cover:       req.Cover,
		DoctorID:    req.DoctorID,
		DoctorName:  req.DoctorName,
		Department:  req.Department,
		Intro:       req.Intro,
		ScheduledAt: scheduledAt,
		Status:      model.LiveStatusUpcoming,
	}

	if err := s.repo.Create(room); err != nil {
		return nil, err
	}
	return room.ToResponse(), nil
}

// UpdateRoom 更新直播房间信息
func (s *liveService) UpdateRoom(id uint, req *model.UpdateLiveRequest) error {
	if _, err := s.findRoom(id); err != nil {
		return err
	}

	fields := map[string]interface{}{}
	if req.Title != "" {
		fields["title"] = req.Title
	}
	if req.Cover != "" {
		fields["cover"] = req.Cover
	}
	if req.Intro != "" {
		fields["intro"] = req.Intro
	}
	if req.Department != "" {
		fields["department"] = req.Department
	}
	if req.ScheduledAt != "" {
		scheduledAt, err := parseScheduledAt(req.ScheduledAt)
		if err != nil {
			return err
		}
		fields["scheduled_at"] = scheduledAt
	}

	if len(fields) == 0 {
		return nil
	}
	return s.repo.UpdateFields(id, fields)
}

// StartRoom 开播：生成推流密钥并返回推流与播放地址
func (s *liveService) StartRoom(id uint) (*model.LiveRoomResponse, error) {
	room, err := s.findRoom(id)
	if err != nil {
		return nil, err
	}
	if room.Status == model.LiveStatusLiving {
		return nil, ErrLiveAlreadyOnAir
	}

	streamKey, err := newStreamKey()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	pushURL, _, _ := s.mediaURLs(streamKey)

	fields := map[string]interface{}{
		"status":           model.LiveStatusLiving,
		"stream_key":       streamKey,
		"started_at":       now,
		"ended_at":         nil,
		"recording_url":    "",
		"recording_status": model.RecordingStatusNone,
	}

	// 开播即启动录制，主播推流成功后 ffmpeg 自动拉流落盘
	recordPath, recErr := s.rec.start(id, pushURL)
	switch {
	case recErr != nil:
		fields["recording_status"] = model.RecordingStatusFailed
	case recordPath != "":
		fields["recording_status"] = model.RecordingStatusRecording
	}

	if err := s.repo.UpdateFields(id, fields); err != nil {
		s.rec.stop(id)
		return nil, err
	}

	room.Status = model.LiveStatusLiving
	room.StreamKey = streamKey
	room.StartedAt = &now
	room.EndedAt = nil
	room.RecordingURL = ""
	room.RecordingStatus = fields["recording_status"].(int)

	resp := room.ToResponse()
	resp.PushURL, resp.HLSURL, resp.FLVURL = s.mediaURLs(streamKey)
	return resp, nil
}

// StopRoom 下播
func (s *liveService) StopRoom(id uint) (*model.LiveRoomResponse, error) {
	room, err := s.findRoom(id)
	if err != nil {
		return nil, err
	}
	if room.Status != model.LiveStatusLiving {
		return nil, ErrLiveNotOnAir
	}

	now := time.Now()
	fields := map[string]interface{}{
		"status":   model.LiveStatusEnded,
		"ended_at": now,
	}

	// 结束录制并把录播文件发布到本地模拟 OSS，地址写入数据库
	recordPath, recorded := s.rec.stop(id)
	switch {
	case recorded:
		fields["recording_status"] = model.RecordingStatusReady
		fields["recording_url"] = s.rec.publicURL(recordPath)
	case room.RecordingStatus == model.RecordingStatusRecording:
		fields["recording_status"] = model.RecordingStatusFailed
	}

	if err := s.repo.UpdateFields(id, fields); err != nil {
		return nil, err
	}

	room.Status = model.LiveStatusEnded
	room.EndedAt = &now
	if v, ok := fields["recording_status"]; ok {
		room.RecordingStatus = v.(int)
	}
	if v, ok := fields["recording_url"]; ok {
		room.RecordingURL = v.(string)
	}
	return room.ToResponse(), nil
}

// DeleteRoom 删除直播房间
func (s *liveService) DeleteRoom(id uint) error {
	if _, err := s.findRoom(id); err != nil {
		return err
	}
	s.rec.stop(id)
	return s.repo.Delete(id)
}

// GetRoom 查询直播房间详情
func (s *liveService) GetRoom(id uint) (*model.LiveRoomResponse, error) {
	room, err := s.findRoom(id)
	if err != nil {
		return nil, err
	}
	return room.ToResponse(), nil
}

// GetPlayInfo 获取观看播放地址，仅直播中返回流地址
func (s *liveService) GetPlayInfo(id uint) (*model.LivePlayResponse, error) {
	room, err := s.findRoom(id)
	if err != nil {
		return nil, err
	}

	resp := &model.LivePlayResponse{
		RoomID:              room.ID,
		Title:               room.Title,
		Cover:               room.Cover,
		DoctorName:          room.DoctorName,
		Status:              room.Status,
		StatusName:          model.LiveStatusName(room.Status),
		RecordingURL:        room.RecordingURL,
		RecordingStatus:     room.RecordingStatus,
		RecordingStatusName: model.RecordingStatusName(room.RecordingStatus),
	}
	if room.Status == model.LiveStatusLiving && room.StreamKey != "" {
		_, resp.HLSURL, resp.FLVURL = s.mediaURLs(room.StreamKey)
	}
	return resp, nil
}

// ListRooms 分页查询直播列表
func (s *liveService) ListRooms(req *model.LiveQueryRequest) ([]*model.LiveRoomResponse, int64, error) {
	page, pageSize := req.Page, req.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	rooms, total, err := s.repo.List(req.Status, req.Keyword, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, 0, err
	}

	list := make([]*model.LiveRoomResponse, 0, len(rooms))
	for _, room := range rooms {
		list = append(list, room.ToResponse())
	}
	return list, total, nil
}

// GetStats 直播统计
func (s *liveService) GetStats() (*model.LiveStatsResponse, error) {
	total, err := s.repo.Count()
	if err != nil {
		return nil, err
	}
	living, err := s.repo.CountByStatus(model.LiveStatusLiving)
	if err != nil {
		return nil, err
	}
	upcoming, err := s.repo.CountByStatus(model.LiveStatusUpcoming)
	if err != nil {
		return nil, err
	}
	return &model.LiveStatsResponse{Total: total, Living: living, Upcoming: upcoming}, nil
}

// findRoom 查询房间并将记录不存在转换为业务错误
func (s *liveService) findRoom(id uint) (*model.LiveRoom, error) {
	room, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLiveNotFound
		}
		return nil, err
	}
	return room, nil
}
