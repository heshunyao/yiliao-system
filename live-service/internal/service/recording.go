package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	// recordRetryInterval 拉流失败后的重试间隔（主播可能还没开始推流）
	recordRetryInterval = 2 * time.Second
	// recordStopTimeout 下播时等待录制进程退出的最长时间
	recordStopTimeout = 5 * time.Second
	// recordMinFileSize 判定录制文件有效的最小字节数
	recordMinFileSize = 4096
	// recordSubDir 录制文件在存储根目录下的子目录
	recordSubDir = "recordings"
)

// recordTask 单场直播的录制任务
type recordTask struct {
	cancel context.CancelFunc
	done   chan struct{}
	path   string
}

// recorderManager 管理直播录制的 ffmpeg 进程，把直播流落盘为 mp4 文件
type recorderManager struct {
	mu         sync.Mutex
	tasks      map[uint]*recordTask
	enabled    bool
	ffmpegPath string
	storageDir string
	publicBase string
}

// newRecorderManager 创建录制管理器
func newRecorderManager(enabled bool, ffmpegPath, storageDir, publicBaseURL string) *recorderManager {
	return &recorderManager{
		tasks:      make(map[uint]*recordTask),
		enabled:    enabled,
		ffmpegPath: ffmpegPath,
		storageDir: storageDir,
		publicBase: strings.TrimRight(publicBaseURL, "/"),
	}
}

// start 启动录制，返回录制文件的本地路径
func (m *recorderManager) start(roomID uint, pullURL string) (string, error) {
	if !m.enabled {
		return "", nil
	}
	if _, err := exec.LookPath(m.ffmpegPath); err != nil {
		return "", fmt.Errorf("未找到 ffmpeg: %w", err)
	}

	m.mu.Lock()
	if task, ok := m.tasks[roomID]; ok {
		m.mu.Unlock()
		return task.path, nil
	}

	dir := filepath.Join(m.storageDir, recordSubDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		m.mu.Unlock()
		return "", fmt.Errorf("创建录制目录失败: %w", err)
	}

	out := filepath.Join(dir, fmt.Sprintf("live_%d_%s.mp4", roomID, time.Now().Format("20060102150405")))
	ctx, cancel := context.WithCancel(context.Background())
	task := &recordTask{cancel: cancel, done: make(chan struct{}), path: out}
	m.tasks[roomID] = task
	m.mu.Unlock()

	go m.run(ctx, roomID, pullURL, out, task)
	return out, nil
}

// run 循环拉流录制，主播未推流时自动重试
func (m *recorderManager) run(ctx context.Context, roomID uint, pullURL, out string, task *recordTask) {
	defer close(task.done)

	args := []string{
		"-hide_banner", "-loglevel", "error", "-nostdin", "-y",
		"-i", pullURL,
		"-c", "copy",
		"-movflags", "+frag_keyframe+empty_moov+default_base_moof",
		"-f", "mp4",
		out,
	}

	for ctx.Err() == nil {
		cmd := exec.CommandContext(ctx, m.ffmpegPath, args...)
		var stderr bytes.Buffer
		cmd.Stdout = io.Discard
		cmd.Stderr = &stderr
		if err := cmd.Start(); err != nil {
			log.Printf("录制启动失败 room=%d: %v", roomID, err)
			if !sleepWithContext(ctx, recordRetryInterval) {
				return
			}
			continue
		}

		err := cmd.Wait()
		if ctx.Err() != nil {
			return
		}
		if msg := lastLine(stderr.String()); msg != "" {
			log.Printf("录制中断 room=%d: %v %s", roomID, err, msg)
		}
		if !sleepWithContext(ctx, recordRetryInterval) {
			return
		}
	}
}

// lastLine 取 stderr 最后一行，便于定位录制失败原因
func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return lines[len(lines)-1]
}

// stop 结束录制，返回录制文件路径及是否为有效文件
func (m *recorderManager) stop(roomID uint) (string, bool) {
	m.mu.Lock()
	task, ok := m.tasks[roomID]
	if ok {
		delete(m.tasks, roomID)
	}
	m.mu.Unlock()

	if !ok {
		return "", false
	}

	task.cancel()
	select {
	case <-task.done:
	case <-time.After(recordStopTimeout):
	}

	info, err := os.Stat(task.path)
	if err != nil || info.Size() < recordMinFileSize {
		return task.path, false
	}
	return task.path, true
}

// publicURL 把本地录制文件路径转换为模拟 OSS 的访问地址
func (m *recorderManager) publicURL(filePath string) string {
	if m.publicBase == "" {
		return ""
	}
	rel, err := filepath.Rel(m.storageDir, filePath)
	if err != nil {
		return ""
	}
	return m.publicBase + "/" + filepath.ToSlash(rel)
}

// sleepWithContext 可被取消的等待，返回 false 表示已取消
func sleepWithContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
