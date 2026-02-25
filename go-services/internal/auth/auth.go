package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/smtp"
	"os"
	"sync"
	"time"
)

// PasswordResetCode 密码重置验证码
type PasswordResetCode struct {
	Code      string
	Email     string
	ExpiresAt time.Time
	Used      bool
}

// Player 玩家信息
type Player struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	CreatedAt    time.Time `json:"created_at"`
	LastLogin    time.Time `json:"last_login"`
}

// AuthService 认证服务
type AuthService struct {
	players       map[string]*Player           // player_id -> player
	usernames     map[string]string            // username -> player_id
	emails        map[string]string            // email -> player_id
	resetCodes    map[string]*PasswordResetCode // email -> reset code
	mu            sync.RWMutex

	smtpHost     string
	smtpPort     string
	smtpUser     string
	smtpPassword string
	smtpFrom     string
}

// NewAuthService 创建认证服务
func NewAuthService() *AuthService {
	return &AuthService{
		players:      make(map[string]*Player),
		usernames:    make(map[string]string),
		emails:       make(map[string]string),
		resetCodes:   make(map[string]*PasswordResetCode),
		smtpHost:     os.Getenv("SMTP_HOST"),
		smtpPort:     os.Getenv("SMTP_PORT"),
		smtpUser:     os.Getenv("SMTP_USER"),
		smtpPassword: os.Getenv("SMTP_PASSWORD"),
		smtpFrom:     os.Getenv("SMTP_FROM"),
	}
}

// Register 注册新用户
func (a *AuthService) Register(username, email, password string) (*Player, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// 验证用户名
	if len(username) < 3 || len(username) > 20 {
		return nil, fmt.Errorf("用户名长度必须在3-20个字符之间")
	}

	// 验证邮箱格式
	if !isValidEmail(email) {
		return nil, fmt.Errorf("邮箱格式不正确")
	}

	// 验证密码强度
	if len(password) < 6 {
		return nil, fmt.Errorf("密码长度至少6个字符")
	}

	// 检查用户名是否已存在
	if _, exists := a.usernames[username]; exists {
		return nil, fmt.Errorf("用户名已被使用")
	}

	// 检查邮箱是否已存在
	if _, exists := a.emails[email]; exists {
		return nil, fmt.Errorf("邮箱已被注册")
	}

	// 创建新玩家
	player := &Player{
		ID:           generatePlayerID(),
		Username:     username,
		Email:        email,
		PasswordHash: hashPassword(password),
		CreatedAt:    time.Now(),
		LastLogin:    time.Now(),
	}

	a.players[player.ID] = player
	a.usernames[username] = player.ID
	a.emails[email] = player.ID

	log.Printf("New player registered: %s (%s)", player.Username, player.ID)
	return player, nil
}

// Login 登录
func (a *AuthService) Login(username, password string) (*Player, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// 查找用户
	playerID, exists := a.usernames[username]
	if !exists {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	player := a.players[playerID]

	// 验证密码
	if player.PasswordHash != hashPassword(password) {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	// 更新最后登录时间
	player.LastLogin = time.Now()

	log.Printf("Player logged in: %s (%s)", player.Username, player.ID)
	return player, nil
}

// SendPasswordResetCode 发送密码重置验证码
func (a *AuthService) SendPasswordResetCode(email string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// 检查邮箱是否存在
	if _, exists := a.emails[email]; !exists {
		return fmt.Errorf("该邮箱未注册")
	}

	// 生成6位验证码
	code, err := generateCode(6)
	if err != nil {
		return fmt.Errorf("failed to generate code: %w", err)
	}

	// 保存验证码
	a.resetCodes[email] = &PasswordResetCode{
		Code:      code,
		Email:     email,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		Used:      false,
	}

	// 发送邮件
	if err := a.sendResetEmail(email, code); err != nil {
		log.Printf("Failed to send reset email to %s: %v", email, err)
		// 不返回错误，允许在开发环境中使用
	}

	log.Printf("Password reset code for %s: %s (expires in 10 minutes)", email, code)
	return nil
}

// ResetPassword 重置密码
func (a *AuthService) ResetPassword(email, code, newPassword string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// 检查验证码
	resetCode, exists := a.resetCodes[email]
	if !exists {
		return fmt.Errorf("验证码不存在")
	}

	if resetCode.Used {
		return fmt.Errorf("验证码已使用")
	}

	if time.Now().After(resetCode.ExpiresAt) {
		return fmt.Errorf("验证码已过期")
	}

	if resetCode.Code != code {
		return fmt.Errorf("验证码错误")
	}

	// 验证新密码
	if len(newPassword) < 6 {
		return fmt.Errorf("密码长度至少6个字符")
	}

	// 标记为已使用
	resetCode.Used = true

	// 更新密码
	playerID := a.emails[email]
	player := a.players[playerID]
	player.PasswordHash = hashPassword(newPassword)

	log.Printf("Password reset for %s", email)
	return nil
}

// GetPlayer 获取玩家信息
func (a *AuthService) GetPlayer(playerID string) (*Player, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	player, exists := a.players[playerID]
	if !exists {
		return nil, fmt.Errorf("player not found")
	}

	return player, nil
}

// sendResetEmail 发送密码重置邮件
func (a *AuthService) sendResetEmail(to, code string) error {
	// 如果未配置SMTP，跳过发送
	if a.smtpHost == "" || a.smtpUser == "" {
		log.Printf("SMTP not configured, skipping email send")
		return nil
	}

	subject := "AMstock 密码重置"
	body := fmt.Sprintf(`
您正在重置 AMstock 账户密码。

验证码: %s

此验证码将在10分钟后过期。

如果这不是您的操作，请忽略此邮件。

AMstock Team
`, code)

	message := fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"Content-Type: text/plain; charset=UTF-8\r\n"+
		"\r\n"+
		"%s", a.smtpFrom, to, subject, body)

	auth := smtp.PlainAuth("", a.smtpUser, a.smtpPassword, a.smtpHost)
	addr := fmt.Sprintf("%s:%s", a.smtpHost, a.smtpPort)

	return smtp.SendMail(addr, auth, a.smtpFrom, []string{to}, []byte(message))
}

// SaveToFile 保存玩家数据到文件
func (a *AuthService) SaveToFile(filename string) error {
	a.mu.RLock()
	defer a.mu.RUnlock()

	data := struct {
		Players   map[string]*Player `json:"players"`
		Usernames map[string]string  `json:"usernames"`
		Emails    map[string]string  `json:"emails"`
	}{
		Players:   a.players,
		Usernames: a.usernames,
		Emails:    a.emails,
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// LoadFromFile 从文件加载玩家数据
func (a *AuthService) LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // 文件不存在，跳过
		}
		return err
	}
	defer file.Close()

	var data struct {
		Players   map[string]*Player `json:"players"`
		Usernames map[string]string  `json:"usernames"`
		Emails    map[string]string  `json:"emails"`
	}

	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return err
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	a.players = data.Players
	a.usernames = data.Usernames
	a.emails = data.Emails

	log.Printf("Loaded %d players from %s", len(a.players), filename)
	return nil
}

// Helper functions

func generateCode(length int) (string, error) {
	const digits = "0123456789"
	code := make([]byte, length)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		code[i] = digits[n.Int64()]
	}
	return string(code), nil
}

func generatePlayerID() string {
	return fmt.Sprintf("player_%d", time.Now().UnixNano())
}

func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func isValidEmail(email string) bool {
	// 简单的邮箱验证
	if len(email) < 3 {
		return false
	}
	atIndex := -1
	dotIndex := -1
	for i, c := range email {
		if c == '@' {
			if atIndex != -1 {
				return false // 多个@
			}
			atIndex = i
		}
		if c == '.' && atIndex != -1 {
			dotIndex = i
		}
	}
	return atIndex > 0 && dotIndex > atIndex+1 && dotIndex < len(email)-1
}
