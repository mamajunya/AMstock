package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/amstock/go-services/internal/auth"
	"github.com/amstock/go-services/internal/gateway"
	"github.com/amstock/go-services/internal/gametime"
	"github.com/amstock/go-services/internal/market"
	"github.com/amstock/go-services/internal/player"
	"github.com/rs/cors"
)

var (
	authService    *auth.AuthService
	playerService  *player.PlayerService
	gameTime       *gametime.GameTime
	gw             *gateway.Gateway
	marketSim      *market.MarketSimulator
)

func main() {
	addr := os.Getenv("GATEWAY_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	// 初始化服务
	log.Println("Initializing services...")
	authService = auth.NewAuthService()
	playerService = player.NewPlayerService("data/players.json")
	
	// 获取游戏时间倍率（1.0 = 真实时间）
	timeScale := 1.0
	if ts := os.Getenv("GAME_TIME_SCALE"); ts != "" {
		if parsed, err := strconv.ParseFloat(ts, 64); err == nil {
			timeScale = parsed
		}
	}
	log.Printf("Game time scale: %.1fx (1.0 = real-time)", timeScale)
	gameTime = gametime.NewGameTime(timeScale)
	
	// 初始化市场模拟器（连接AI服务）
	aiServiceURL := os.Getenv("AI_SERVICE_URL")
	if aiServiceURL == "" {
		aiServiceURL = "http://localhost:8000"
	}
	log.Printf("Connecting to AI service at: %s", aiServiceURL)
	marketSim = market.NewMarketSimulator(aiServiceURL)
	
	gw = gateway.NewGateway()
	gateway.SetPlayerService(playerService)
	gateway.SetMarketSimulator(marketSim)
	gw.SetGameTime(gameTime) // 设置游戏时间
	marketSim.SetGameTime(gameTime) // 设置游戏时间到市场模拟器

	// 加载数据
	log.Println("Loading data...")
	if err := authService.LoadFromFile("data/auth.json"); err != nil {
		log.Printf("Warning: Failed to load auth data: %v", err)
	}
	if err := playerService.LoadFromFile(); err != nil {
		log.Printf("Warning: Failed to load player data: %v", err)
	}

	// 启动游戏时间
	log.Printf("Starting game time with scale %.0fx", timeScale)
	gameTime.Start()

	// 注册游戏时间事件
	registerTimeEvents()

	// 启动市场模拟器
	log.Println("Starting market simulator...")
	marketSim.Start()
	
	// 启动市场数据广播
	gw.StartMarketDataBroadcast()

	// 启动自动保存
	go autoSave()

	// 设置路由
	mux := http.NewServeMux()
	
	// WebSocket
	mux.HandleFunc("/ws", gw.HandleWebSocket)
	
	// 健康检查
	mux.HandleFunc("/health", handleHealth)
	
	// 认证 API
	mux.HandleFunc("/api/auth/register", handleRegister)
	mux.HandleFunc("/api/auth/login", handleLogin)
	mux.HandleFunc("/api/auth/reset-password-request", handleResetPasswordRequest)
	mux.HandleFunc("/api/auth/reset-password", handleResetPassword)
	
	// 玩家 API
	mux.HandleFunc("/api/player/account", handleGetAccount)
	
	// 游戏时间 API
	mux.HandleFunc("/api/time/info", handleGetTimeInfo)
	mux.HandleFunc("/api/time/pause", handlePauseTime)
	mux.HandleFunc("/api/time/resume", handleResumeTime)
	
	// K线历史数据 API
	mux.HandleFunc("/api/klines/history", handleGetKLineHistory)
	
	// 历史消息 API
	mux.HandleFunc("/api/messages/history", handleGetMessageHistory)

	// 启用 CORS
	handler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	}).Handler(mux)

	log.Printf("Starting Gateway server on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal("ListenAndServe:", err)
	}
}

// 注册游戏时间事件
func registerTimeEvents() {
	gameTime.OnMinute(func(t time.Time) {
		log.Printf("Game time: %s", t.Format("2006-01-02 15:04"))
	})

	gameTime.OnHour(func(t time.Time) {
		log.Printf("Hour tick: %s", t.Format("2006-01-02 15:04"))
		// 触发宏观经济更新
		go triggerMacroUpdate()
	})

	gameTime.OnDay(func(t time.Time) {
		log.Printf("Day tick: %s", t.Format("2006-01-02"))
		// 触发日结算和AI经济循环
		go triggerDayCycle()
		
		// 保存数据
		if err := playerService.SaveToFile(); err != nil {
			log.Printf("Failed to save player data: %v", err)
		}
	})
	
	gameTime.OnWeek(func(t time.Time) {
		log.Printf("Week tick: %s", t.Format("2006-01-02"))
		// 触发周循环
		go triggerWeekCycle()
	})
}

// triggerMacroUpdate 触发宏观经济更新
func triggerMacroUpdate() {
	if marketSim == nil || !marketSim.IsAIEnabled() {
		return
	}
	
	// 这里可以调用AI服务的宏观经济更新
	log.Println("Triggering macro economic update...")
}

// triggerDayCycle 触发日循环
func triggerDayCycle() {
	if marketSim == nil || !marketSim.IsAIEnabled() {
		return
	}
	
	log.Println("Triggering AI day cycle...")
	if err := marketSim.RunDayCycle(); err != nil {
		log.Printf("Failed to run day cycle: %v", err)
	}
}

// triggerWeekCycle 触发周循环
func triggerWeekCycle() {
	if marketSim == nil || !marketSim.IsAIEnabled() {
		return
	}
	
	log.Println("Triggering AI week cycle...")
	if err := marketSim.RunWeekCycle(); err != nil {
		log.Printf("Failed to run week cycle: %v", err)
	}
}

// 自动保存
func autoSave() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		log.Println("Auto-saving data...")
		if err := authService.SaveToFile("data/auth.json"); err != nil {
			log.Printf("Failed to save auth data: %v", err)
		}
		if err := playerService.SaveToFile(); err != nil {
			log.Printf("Failed to save player data: %v", err)
		}
	}
}

// HTTP 处理函数

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "healthy",
		"game_time": gameTime.FormatGameTime(),
		"time_scale": gameTime.GetTimeScale(),
	})
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Username        string `json:"username"`
		Email           string `json:"email"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirm_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// 验证密码确认
	if req.Password != req.ConfirmPassword {
		http.Error(w, "两次输入的密码不一致", http.StatusBadRequest)
		return
	}

	// 注册
	player, err := authService.Register(req.Username, req.Email, req.Password)
	if err != nil {
		log.Printf("Registration failed for %s: %v", req.Username, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 创建账户
	initialCash := 100000.0
	if ic := os.Getenv("INITIAL_CASH"); ic != "" {
		if parsed, err := strconv.ParseFloat(ic, 64); err == nil {
			initialCash = parsed
		}
	}

	account, err := playerService.CreateAccount(player.ID, initialCash)
	if err != nil {
		log.Printf("Failed to create account for %s: %v", player.ID, err)
		http.Error(w, "Failed to create account", http.StatusInternalServerError)
		return
	}

	log.Printf("New player registered: %s with $%.2f", player.Username, initialCash)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"player_id": player.ID,
		"username":  player.Username,
		"email":     player.Email,
		"account":   account,
	})
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// 登录
	player, err := authService.Login(req.Username, req.Password)
	if err != nil {
		log.Printf("Login failed for %s: %v", req.Username, err)
		http.Error(w, "用户名或密码错误", http.StatusUnauthorized)
		return
	}

	// 获取账户
	account, err := playerService.GetAccount(player.ID)
	if err != nil {
		log.Printf("Failed to get account for %s: %v", player.ID, err)
		http.Error(w, "Failed to get account", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"player_id": player.ID,
		"username":  player.Username,
		"email":     player.Email,
		"account":   account,
	})
}

func handleResetPasswordRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Email string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := authService.SendPasswordResetCode(req.Email); err != nil {
		log.Printf("Failed to send reset code to %s: %v", req.Email, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "密码重置验证码已发送到您的邮箱",
	})
}

func handleResetPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Email       string `json:"email"`
		Code        string `json:"code"`
		NewPassword string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := authService.ResetPassword(req.Email, req.Code, req.NewPassword); err != nil {
		log.Printf("Password reset failed for %s: %v", req.Email, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "密码重置成功",
	})
}

func handleGetAccount(w http.ResponseWriter, r *http.Request) {
	playerID := r.URL.Query().Get("player_id")
	if playerID == "" {
		http.Error(w, "Missing player_id", http.StatusBadRequest)
		return
	}

	account, err := playerService.GetAccount(playerID)
	if err != nil {
		http.Error(w, "Account not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(account)
}

func handleGetTimeInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(gameTime.GetTimeInfo())
}

func handlePauseTime(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	gameTime.Pause()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Game time paused",
	})
}

func handleResumeTime(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	gameTime.Resume()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Game time resumed",
	})
}

func handleGetKLineHistory(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		http.Error(w, "Missing symbol parameter", http.StatusBadRequest)
		return
	}
	
	// 获取时间范围参数（可选）
	startTimeStr := r.URL.Query().Get("start_time")
	endTimeStr := r.URL.Query().Get("end_time")
	limitStr := r.URL.Query().Get("limit")
	
	// 默认限制1000条
	limit := 1000
	if limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	
	// 如果没有指定时间范围，返回所有历史数据（受limit限制）
	var klines interface{}
	var err error
	
	if startTimeStr != "" && endTimeStr != "" {
		startTime, err1 := strconv.ParseInt(startTimeStr, 10, 64)
		endTime, err2 := strconv.ParseInt(endTimeStr, 10, 64)
		
		if err1 != nil || err2 != nil {
			http.Error(w, "Invalid time parameters", http.StatusBadRequest)
			return
		}
		
		klines, err = marketSim.GetKLinesByTimeRange(symbol, startTime, endTime, limit)
	} else {
		klines, err = marketSim.GetKLineHistory(symbol, limit)
	}
	
	if err != nil {
		log.Printf("Failed to get kline history: %v", err)
		http.Error(w, "Failed to get kline history", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"symbol": symbol,
		"klines": klines,
	})
}

// handleGetMessageHistory 获取历史消息
func handleGetMessageHistory(w http.ResponseWriter, r *http.Request) {
	// 获取limit参数
	limitStr := r.URL.Query().Get("limit")
	limit := 100 // 默认100条
	if limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	
	// 获取language参数
	language := r.URL.Query().Get("language")
	if language == "" {
		language = "zh" // 默认中文
	}
	
	// 从市场模拟器获取历史消息
	messages, err := marketSim.GetHistoryMessages(limit, language)
	if err != nil {
		log.Printf("Failed to get history messages: %v", err)
		http.Error(w, "Failed to get history messages", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"messages": messages,
		"count":    len(messages),
	})
}
