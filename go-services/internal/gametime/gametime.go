package gametime

import (
	"fmt"
	"sync"
	"time"
)

// GameTime 游戏时间系统
type GameTime struct {
	startTime     time.Time
	currentTime   time.Time
	timeScale     float64 // 时间倍率，例如 360 表示 1秒真实时间 = 6分钟游戏时间
	paused        bool
	lastTick      time.Time
	mu            sync.RWMutex
	
	// 回调函数
	onMinute      []func(time.Time)
	onHour        []func(time.Time)
	onDay         []func(time.Time)
	onWeek        []func(time.Time)
	onMonth       []func(time.Time)
	
	lastMinute    int
	lastHour      int
	lastDay       int
	lastWeek      int
	lastMonth     time.Month
}

// NewGameTime 创建游戏时间系统
// timeScale: 时间倍率（1.0 = 真实时间，360 = 1秒真实时间 = 6分钟游戏时间）
func NewGameTime(timeScale float64) *GameTime {
	now := time.Now()
	return &GameTime{
		startTime:   now,
		currentTime: now,
		timeScale:   timeScale,
		paused:      false,
		lastTick:    now,
		lastMinute:  now.Minute(),
		lastHour:    now.Hour(),
		lastDay:     now.Day(),
		lastWeek:    getWeek(now),
		lastMonth:   now.Month(),
	}
}

// Start 启动时间系统
func (gt *GameTime) Start() {
	go gt.run()
}

// run 运行时间循环
func (gt *GameTime) run() {
	ticker := time.NewTicker(50 * time.Millisecond) // 20 Hz
	defer ticker.Stop()

	for range ticker.C {
		gt.tick()
	}
}

// tick 时间更新
func (gt *GameTime) tick() {
	gt.mu.Lock()
	defer gt.mu.Unlock()

	if gt.paused {
		gt.lastTick = time.Now()
		return
	}

	now := time.Now()
	realElapsed := now.Sub(gt.lastTick)
	gameElapsed := time.Duration(float64(realElapsed) * gt.timeScale)

	gt.currentTime = gt.currentTime.Add(gameElapsed)
	gt.lastTick = now

	// 触发时间事件
	gt.checkTimeEvents()
}

// checkTimeEvents 检查并触发时间事件
func (gt *GameTime) checkTimeEvents() {
	current := gt.currentTime

	// 分钟事件
	if current.Minute() != gt.lastMinute {
		gt.lastMinute = current.Minute()
		for _, fn := range gt.onMinute {
			go fn(current)
		}
	}

	// 小时事件
	if current.Hour() != gt.lastHour {
		gt.lastHour = current.Hour()
		for _, fn := range gt.onHour {
			go fn(current)
		}
	}

	// 日事件
	if current.Day() != gt.lastDay {
		gt.lastDay = current.Day()
		for _, fn := range gt.onDay {
			go fn(current)
		}
	}

	// 周事件
	week := getWeek(current)
	if week != gt.lastWeek {
		gt.lastWeek = week
		for _, fn := range gt.onWeek {
			go fn(current)
		}
	}

	// 月事件
	if current.Month() != gt.lastMonth {
		gt.lastMonth = current.Month()
		for _, fn := range gt.onMonth {
			go fn(current)
		}
	}
}

// GetCurrentTime 获取当前游戏时间
func (gt *GameTime) GetCurrentTime() time.Time {
	gt.mu.RLock()
	defer gt.mu.RUnlock()
	return gt.currentTime
}

// GetTimeScale 获取时间倍率
func (gt *GameTime) GetTimeScale() float64 {
	gt.mu.RLock()
	defer gt.mu.RUnlock()
	return gt.timeScale
}

// SetTimeScale 设置时间倍率
func (gt *GameTime) SetTimeScale(scale float64) {
	gt.mu.Lock()
	defer gt.mu.Unlock()
	gt.timeScale = scale
}

// Pause 暂停游戏时间
func (gt *GameTime) Pause() {
	gt.mu.Lock()
	defer gt.mu.Unlock()
	gt.paused = true
}

// Resume 恢复游戏时间
func (gt *GameTime) Resume() {
	gt.mu.Lock()
	defer gt.mu.Unlock()
	gt.paused = false
	gt.lastTick = time.Now()
}

// IsPaused 是否暂停
func (gt *GameTime) IsPaused() bool {
	gt.mu.RLock()
	defer gt.mu.RUnlock()
	return gt.paused
}

// OnMinute 注册分钟事件回调
func (gt *GameTime) OnMinute(fn func(time.Time)) {
	gt.mu.Lock()
	defer gt.mu.Unlock()
	gt.onMinute = append(gt.onMinute, fn)
}

// OnHour 注册小时事件回调
func (gt *GameTime) OnHour(fn func(time.Time)) {
	gt.mu.Lock()
	defer gt.mu.Unlock()
	gt.onHour = append(gt.onHour, fn)
}

// OnDay 注册日事件回调
func (gt *GameTime) OnDay(fn func(time.Time)) {
	gt.mu.Lock()
	defer gt.mu.Unlock()
	gt.onDay = append(gt.onDay, fn)
}

// OnWeek 注册周事件回调
func (gt *GameTime) OnWeek(fn func(time.Time)) {
	gt.mu.Lock()
	defer gt.mu.Unlock()
	gt.onWeek = append(gt.onWeek, fn)
}

// OnMonth 注册月事件回调
func (gt *GameTime) OnMonth(fn func(time.Time)) {
	gt.mu.Lock()
	defer gt.mu.Unlock()
	gt.onMonth = append(gt.onMonth, fn)
}

// GetElapsedTime 获取已流逝的游戏时间
func (gt *GameTime) GetElapsedTime() time.Duration {
	gt.mu.RLock()
	defer gt.mu.RUnlock()
	return gt.currentTime.Sub(gt.startTime)
}

// FormatGameTime 格式化游戏时间
func (gt *GameTime) FormatGameTime() string {
	gt.mu.RLock()
	defer gt.mu.RUnlock()
	return gt.currentTime.Format("2006-01-02 15:04:05")
}

// getWeek 获取周数
func getWeek(t time.Time) int {
	_, week := t.ISOWeek()
	return week
}

// TimeInfo 时间信息
type TimeInfo struct {
	CurrentTime string  `json:"current_time"`
	TimeScale   float64 `json:"time_scale"`
	Paused      bool    `json:"paused"`
	Elapsed     string  `json:"elapsed"`
}

// GetTimeInfo 获取时间信息
func (gt *GameTime) GetTimeInfo() *TimeInfo {
	gt.mu.RLock()
	defer gt.mu.RUnlock()

	elapsed := gt.currentTime.Sub(gt.startTime)
	days := int(elapsed.Hours() / 24)
	hours := int(elapsed.Hours()) % 24
	minutes := int(elapsed.Minutes()) % 60

	return &TimeInfo{
		CurrentTime: gt.currentTime.Format("2006-01-02 15:04:05"),
		TimeScale:   gt.timeScale,
		Paused:      gt.paused,
		Elapsed:     formatDuration(days, hours, minutes),
	}
}

func formatDuration(days, hours, minutes int) string {
	if days > 0 {
		return fmt.Sprintf("%d天 %d小时 %d分钟", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%d小时 %d分钟", hours, minutes)
	}
	return fmt.Sprintf("%d分钟", minutes)
}
