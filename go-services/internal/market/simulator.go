package market

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/amstock/go-services/internal/ai"
	"github.com/amstock/go-services/internal/database"
)

// EventModifier 事件修正器（临时影响）
type EventModifier struct {
	SentimentDelta  float64
	VolatilityDelta float64
	ExpireTime      time.Time
}

// AIFund AI基金实例
type AIFund struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	StrategyType  string             `json:"strategy_type"`  // "aggressive", "conservative", "balanced"
	RiskTolerance float64            `json:"risk_tolerance"` // [0, 1]
	Capital       float64            `json:"capital"`
	Cash          float64            `json:"cash"`
	Positions     map[string]int     `json:"positions"` // symbol -> quantity
	NetValue      float64            `json:"net_value"`
	Returns       float64            `json:"returns"`       // 累计收益率
	TradeCount    int                `json:"trade_count"`
	LastUpdate    time.Time          `json:"last_update"`
}

// KLineData K线数据
type KLineData struct {
	Time   int64   `json:"time"`   // Unix timestamp
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
}

// Stock 股票数据
type Stock struct {
	Symbol        string  `json:"symbol"`
	Name          string  `json:"name"`
	Sector        string  `json:"sector"`
	Description   string  `json:"-"` // 公司设定集（防止AI幻觉）
	Price         float64 `json:"price"`
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"changePercent"`
	Volume        int64   `json:"volume"`
	MarketCap     float64 `json:"marketCap"`
	OpenPrice     float64 `json:"-"` // 开盘价（用于日内涨跌幅）
	BasePrice     float64 `json:"-"` // 基准价格（用于显示涨跌幅，每小时更新）
	
	// AI驱动的数据
	IntrinsicValue float64 `json:"intrinsicValue"`
	FairPrice      float64 `json:"fairPrice"`
	
	// 市场属性
	BaseSentiment     float64          `json:"-"` // 基础情绪 [-30, 30]
	BaseVolatility    float64          `json:"-"` // 基础波动率
	ActiveModifiers   []EventModifier  `json:"-"` // 活跃的事件修正器
	
	// 订单簿模拟数据
	BidVolume int64 `json:"-"` // 买单总量
	AskVolume int64 `json:"-"` // 卖单总量
	
	// 财务数据
	Revenue       float64 `json:"-"`
	Profit        float64 `json:"-"`
	GrowthRate    float64 `json:"-"`
	DebtRatio     float64 `json:"-"`
	ExpectedEPS   float64 `json:"-"`
	
	// CEO决策相关
	SharesOutstanding int64     `json:"-"` // 流通股数量
	DividendYield     float64   `json:"-"` // 股息率
	LastDividend      float64   `json:"-"` // 上次股息
	LastCEOTime       time.Time `json:"-"` // 上次CEO决策时间
	LastCEOPrice      float64   `json:"-"` // 上次CEO决策时的价格
	
	// 趋势系统
	Trend          float64 `json:"-"` // 当前趋势方向和强度 [-1, 1]，正=牛市，负=熊市
	TrendDuration  int     `json:"-"` // 当前趋势已持续的tick数
	TrendTarget    int     `json:"-"` // 当前趋势目标持续tick数
	DriftRate      float64 `json:"-"` // 漂移率（长期方向性，基于基本面）
	
	// 公司关系
	ParentCompany  string  `json:"parentCompany,omitempty"` // 母公司symbol（如果是子公司）
	IsBankrupt     bool    `json:"isBankrupt,omitempty"`    // 是否已破产
	IPOTime        int64   `json:"ipoTime,omitempty"`       // IPO时间戳
	
	// K线数据缓冲
	currentKLine      *KLineData   `json:"-"` // 当前正在构建的K线
	kLineStartTime    int64        `json:"-"` // 当前K线开始时间
	kLinePriceBuffer  []float64    `json:"-"` // 价格缓冲区
	kLineHistory      []*KLineData `json:"-"` // 历史K线数据（保留最近200根）
}

// GetEffectiveSentiment 获取有效情绪（基础 + 事件修正）
func (s *Stock) GetEffectiveSentiment() float64 {
	total := s.BaseSentiment
	now := time.Now()
	
	for _, mod := range s.ActiveModifiers {
		if mod.ExpireTime.After(now) {
			total += mod.SentimentDelta
		}
	}
	
	// 限制在 [-30, 30] 范围内
	if total > 30 {
		return 30
	}
	if total < -30 {
		return -30
	}
	return total
}

// GetEffectiveVolatility 获取有效波动率（基础 + 事件修正）
func (s *Stock) GetEffectiveVolatility() float64 {
	total := s.BaseVolatility
	now := time.Now()
	
	for _, mod := range s.ActiveModifiers {
		if mod.ExpireTime.After(now) {
			total += mod.VolatilityDelta
		}
	}
	
	// 确保最小波动率
	if total < 0.001 {
		return 0.001
	}
	return total
}

// CleanupExpiredModifiers 清理过期的修正器
func (s *Stock) CleanupExpiredModifiers() {
	now := time.Now()
	active := make([]EventModifier, 0)
	
	for _, mod := range s.ActiveModifiers {
		if mod.ExpireTime.After(now) {
			active = append(active, mod)
		}
	}
	
	s.ActiveModifiers = active
}

// GameTimeProvider 游戏时间提供者接口
type GameTimeProvider interface {
	GetCurrentTime() time.Time
}

// MarketSimulator 市场模拟器
type MarketSimulator struct {
	stocks    map[string]*Stock
	aiFunds   []*AIFund
	mu        sync.RWMutex
	broadcast chan []byte
	running   bool
	aiClient  *ai.AIClient
	aiEnabled bool
	db        *database.ClickHouseDB // 数据库连接
	gameTime  GameTimeProvider       // 游戏时间提供者
	
	// 宏观经济状态
	interestRate   float64
	inflationRate  float64
	gdpGrowth      float64
	
	// 时间刻度计数器
	microTickCount int
	tradeTickCount int
	macroTickCount int
	dayTickCount   int
	
	// 可配置的时间刻度（毫秒）
	microTickInterval time.Duration
	tradeTickInterval time.Duration
	macroTickInterval time.Duration
	dayTickInterval   time.Duration
	
	// 可配置的市场参数
	baseVolatility    float64 // 基础波动率
	priceChangeLimit  float64 // 单次价格变动限制
	sentimentStrength float64 // 情绪影响强度
	
	// IPO和公司行为
	lastIPOTime       time.Time // 上次IPO时间
	lastCorpActionTime time.Time // 上次公司行为检查时间
	maxCompanies      int       // 最大公司数量
	bankruptCompanies map[string]bool // 已破产公司
	subsidiaries      map[string]string // 子公司 -> 母公司 映射
}

// SetGameTime 设置游戏时间提供者
func (ms *MarketSimulator) SetGameTime(gt GameTimeProvider) {
	ms.gameTime = gt
}

// getGameTimeUnix 获取当前游戏时间的Unix时间戳
func (ms *MarketSimulator) getGameTimeUnix() int64 {
	if ms.gameTime != nil {
		return ms.gameTime.GetCurrentTime().Unix()
	}
	return time.Now().Unix()
}

// getGameTime 获取当前游戏时间
func (ms *MarketSimulator) getGameTimeValue() time.Time {
	if ms.gameTime != nil {
		return ms.gameTime.GetCurrentTime()
	}
	return time.Now()
}

// NewMarketSimulator 创建市场模拟器
func NewMarketSimulator(aiBaseURL string) *MarketSimulator {
	ms := &MarketSimulator{
		stocks:            make(map[string]*Stock),
		broadcast:         make(chan []byte, 256),
		interestRate:      0.05,  // 初始利率 5%
		inflationRate:     0.02,  // 初始通胀 2%
		gdpGrowth:         0.03,  // 初始GDP增长 3%
		maxCompanies:      15,    // 最多15个公司
		bankruptCompanies: make(map[string]bool),
		subsidiaries:      make(map[string]string),
	}
	
	// 初始化数据库连接
	clickhouseURL := os.Getenv("CLICKHOUSE_URL")
	if clickhouseURL == "" {
		clickhouseURL = "http://clickhouse:8123"
	}
	
	db, err := database.NewClickHouseDB(clickhouseURL)
	if err != nil {
		log.Printf("⚠️ Failed to connect to ClickHouse: %v (continuing without persistence)", err)
	} else {
		ms.db = db
		log.Println("✅ Database persistence enabled")
		// 注意：历史K线数据将在初始化股票之后加载
	}
	
	// 从环境变量读取配置，如果没有则使用默认值
	ms.microTickInterval = getEnvDuration("MARKET_MICRO_TICK_MS", 500)
	ms.tradeTickInterval = getEnvDuration("MARKET_TRADE_TICK_MS", 2000)
	ms.macroTickInterval = getEnvDuration("MARKET_MACRO_TICK_MS", 10000)
	ms.dayTickInterval = getEnvDuration("MARKET_DAY_TICK_MS", 240000)
	
	ms.baseVolatility = getEnvFloat("MARKET_BASE_VOLATILITY", 0.02)
	ms.priceChangeLimit = getEnvFloat("MARKET_PRICE_CHANGE_LIMIT", 0.03)
	ms.sentimentStrength = getEnvFloat("MARKET_SENTIMENT_STRENGTH", 0.001)
	
	log.Printf("=== Market Configuration ===")
	log.Printf("MicroTick: %v | TradeTick: %v | MacroTick: %v | DayTick: %v", 
		ms.microTickInterval, ms.tradeTickInterval, ms.macroTickInterval, ms.dayTickInterval)
	log.Printf("BaseVolatility: %.4f | PriceChangeLimit: %.4f | SentimentStrength: %.4f",
		ms.baseVolatility, ms.priceChangeLimit, ms.sentimentStrength)

	// 尝试连接AI服务（带重试）
	if aiBaseURL != "" {
		ms.aiClient = ai.NewAIClient(aiBaseURL)
		
		// 重试连接AI服务（最多5次，每次等待2秒）
		maxRetries := 5
		retryDelay := 2 * time.Second
		
		for i := 0; i < maxRetries; i++ {
			if healthy, err := ms.aiClient.HealthCheck(); err == nil && healthy {
				log.Println("AI service connected successfully")
				ms.aiEnabled = true
				
				// 从AI服务加载公司数据
				if err := ms.loadFromAI(); err != nil {
					log.Printf("Warning: Failed to load from AI: %v", err)
					ms.initializeDefaultStocks()
				} else if len(ms.stocks) == 0 {
					// AI服务中没有公司，初始化默认股票
					log.Println("No companies loaded from AI, initializing defaults")
					ms.initializeDefaultStocks()
				}
				break
			} else {
				if i < maxRetries-1 {
					log.Printf("AI service not ready (attempt %d/%d): %v, retrying in %v...", i+1, maxRetries, err, retryDelay)
					time.Sleep(retryDelay)
				} else {
					log.Printf("AI service not available after %d attempts: %v", maxRetries, err)
					ms.initializeDefaultStocks()
				}
			}
		}
	} else {
		log.Println("AI service disabled (no URL provided)")
		ms.initializeDefaultStocks()
	}

	// 初始化AI基金
	ms.initializeAIFunds()

	// 从数据库加载历史K线数据（在初始化股票之后）
	if ms.db != nil {
		if err := ms.loadHistoricalKLines(); err != nil {
			log.Printf("⚠️ Failed to load historical K-lines: %v", err)
		}
	}

	return ms
}

// initializeDefaultStocks 初始化默认股票
func (ms *MarketSimulator) initializeDefaultStocks() {
	log.Println("Initializing default stocks...")
	
	defaultStocks := []Stock{
		{
			Symbol:         "RHODES",
			Name:           "罗德岛 RHODES ISLAND",
			Sector:         "Healthcare",
			Description:    "A pharmaceutical and medical technology company specializing in infectious disease treatment and prevention. Core business includes vaccine development, medical equipment manufacturing, and healthcare services. NOT involved in entertainment, media, or cultural industries.",
			Price:          150.25,
			OpenPrice:      150.25,
			BasePrice:      150.25,
			Volume:         1000000,
			MarketCap:      2500000000000.0,
			IntrinsicValue: 150.25,
			FairPrice:      150.25,
			BaseSentiment:  0,
			BaseVolatility: 0.02,
			BidVolume:      500000,
			AskVolume:      500000,
			Revenue:        250000000000.0,
			Profit:         50000000000.0,
			GrowthRate:     0.15,
			DebtRatio:      0.3,
			ExpectedEPS:    3.0,
			SharesOutstanding: 16000000000,
			DividendYield:     0.005,
			LastDividend:      0.75,
			LastCEOPrice:      150.25,
		},
		{
			Symbol:         "ENDFIELD",
			Name:           "终末地 ENDFIELD",
			Sector:         "Industrial",
			Description:    "A heavy industry and manufacturing conglomerate focused on construction equipment, mining machinery, and industrial automation. Core business includes excavators, bulldozers, mining equipment, and industrial robots. NOT involved in healthcare, pharmaceuticals, or entertainment.",
			Price:          2800.50,
			OpenPrice:      2800.50,
			BasePrice:      2800.50,
			Volume:         500000,
			MarketCap:      1800000000000.0,
			IntrinsicValue: 2800.50,
			FairPrice:      2800.50,
			BaseSentiment:  0,
			BaseVolatility: 0.025,
			BidVolume:      250000,
			AskVolume:      250000,
			Revenue:        180000000000.0,
			Profit:         36000000000.0,
			GrowthRate:     0.12,
			DebtRatio:      0.2,
			ExpectedEPS:    140.0,
			SharesOutstanding: 6000000000,
			DividendYield:     0.0,
			LastDividend:      0.0,
			LastCEOPrice:      2800.50,
		},
		{
			Symbol:         "SISUITAI",
			Name:           "司岁台",
			Sector:         "Media",
			Description:    "A media and entertainment company specializing in content production, streaming services, and cultural events. Core business includes film/TV production, music publishing, live entertainment, and digital media platforms. NOT involved in pharmaceuticals, healthcare, or heavy industry.",
			Price:          380.75,
			OpenPrice:      380.75,
			BasePrice:      380.75,
			Volume:         800000,
			MarketCap:      2800000000000.0,
			IntrinsicValue: 380.75,
			FairPrice:      380.75,
			BaseSentiment:  0,
			BaseVolatility: 0.02,
			BidVolume:      400000,
			AskVolume:      400000,
			Revenue:        280000000000.0,
			Profit:         56000000000.0,
			GrowthRate:     0.14,
			DebtRatio:      0.25,
			ExpectedEPS:    10.5,
			SharesOutstanding: 7400000000,
			DividendYield:     0.008,
			LastDividend:      3.04,
			LastCEOPrice:      380.75,
		},
	}

	for _, stock := range defaultStocks {
		stockCopy := stock
		ms.stocks[stock.Symbol] = &stockCopy
	}
	
	// 如果AI服务可用，初始化这些公司到AI
	if ms.aiEnabled {
		companies := make([]ai.CompanyData, 0, len(defaultStocks))
		for _, stock := range defaultStocks {
			companies = append(companies, ai.CompanyData{
				Symbol:         stock.Symbol,
				Name:           stock.Name,
				Sector:         stock.Sector,
				IntrinsicValue: stock.IntrinsicValue,
				Revenue:        stock.Revenue,
				Profit:         stock.Profit,
				Debt:           stock.MarketCap * stock.DebtRatio,
				Cash:           stock.MarketCap * 0.1,
				Assets:         stock.MarketCap * 0.5,
			})
		}
		
		if err := ms.aiClient.InitializeCompanies(companies); err != nil {
			log.Printf("Warning: Failed to initialize companies in AI: %v", err)
		}
	}
}

// loadFromAI 从AI服务加载公司数据
func (ms *MarketSimulator) loadFromAI() error {
	companies, err := ms.aiClient.GetCompanies()
	if err != nil {
		return err
	}

	if len(companies) == 0 {
		log.Println("No companies in AI service, will initialize defaults")
		return nil
	}

	log.Printf("Loaded %d companies from AI service", len(companies))
	
	for _, company := range companies {
		// 确保价格有效
		price := company.DisplayPrice
		if price <= 0 {
			price = company.IntrinsicValue
		}
		if price <= 0 {
			price = 100.0 // 默认价格
		}
		
		stock := &Stock{
			Symbol:         company.Symbol,
			Name:           company.Name,
			Sector:         company.Sector,
			Price:          price,
			OpenPrice:      price,
			BasePrice:      price,
			Volume:         1000000,
			MarketCap:      company.Assets * 2, // 简化计算
			IntrinsicValue: company.IntrinsicValue,
			FairPrice:      company.FairPrice,
			BaseSentiment:  0,
			BaseVolatility: 0.02,
			BidVolume:      500000,
			AskVolume:      500000,
			Revenue:        company.Revenue,
			Profit:         company.Profit,
			GrowthRate:     0.10,
			DebtRatio:      company.Debt / (company.Assets + 1), // 避免除零
			ExpectedEPS:    company.Profit / (company.Assets * 0.01 + 1), // 简化EPS计算
		}
		
		// 确保FairPrice有效
		if stock.FairPrice <= 0 {
			stock.FairPrice = price
		}
		
		ms.stocks[company.Symbol] = stock
	}

	return nil
}

// Start 启动市场模拟
func (ms *MarketSimulator) Start() {
	ms.running = true
	log.Println("=== MARKET SIMULATOR STARTING ===")
	go ms.simulate()
	log.Println("=== MARKET SIMULATOR GOROUTINE LAUNCHED ===")
}

// Stop 停止市场模拟
func (ms *MarketSimulator) Stop() {
	ms.running = false
}

// GetBroadcastChannel 获取广播频道
func (ms *MarketSimulator) GetBroadcastChannel() <-chan []byte {
	return ms.broadcast
}

// GetStocks 获取所有股票
func (ms *MarketSimulator) GetStocks() []Stock {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	stocks := make([]Stock, 0, len(ms.stocks))
	for _, stock := range ms.stocks {
		stocks = append(stocks, *stock)
	}
	return stocks
}

// GetStocksInterface 获取所有股票（接口版本）
func (ms *MarketSimulator) GetStocksInterface() interface{} {
	return ms.GetStocks()
}

// GetStock 获取单个股票信息（返回 interface{} 避免循环依赖）
func (ms *MarketSimulator) GetStock(symbol string) interface{} {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	
	for _, stock := range ms.stocks {
		if stock.Symbol == symbol {
			return map[string]interface{}{
				"symbol": stock.Symbol,
				"price":  stock.Price,
			}
		}
	}
	return nil
}

// GetKLineHistory 获取K线历史（从数据库）
func (ms *MarketSimulator) GetKLineHistory(symbol string, limit int) (interface{}, error) {
	if ms.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	
	klines, err := ms.db.GetKLineHistory(symbol, limit)
	if err != nil {
		return nil, err
	}
	
	return klines, nil
}

// GetKLinesByTimeRange 按时间范围获取K线（从数据库）
func (ms *MarketSimulator) GetKLinesByTimeRange(symbol string, startTime, endTime int64, limit int) (interface{}, error) {
	if ms.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	
	klines, err := ms.db.GetKLinesByTimeRange(symbol, startTime, endTime, limit)
	if err != nil {
		return nil, err
	}
	
	return klines, nil
}

// simulate 模拟市场数据 - 多层时间刻度
func (ms *MarketSimulator) simulate() {
	// 使用可配置的时间刻度
	microTicker := time.NewTicker(ms.microTickInterval)
	tradeTicker := time.NewTicker(ms.tradeTickInterval)
	macroTicker := time.NewTicker(ms.macroTickInterval)
	dayTicker := time.NewTicker(ms.dayTickInterval)
	
	defer microTicker.Stop()
	defer tradeTicker.Stop()
	defer macroTicker.Stop()
	defer dayTicker.Stop()

	log.Println("=== Market simulator started with multi-layer time scales ===")
	log.Printf("MicroTick: %v | TradeCycle: %v | MacroCycle: %v | DayCycle: %v",
		ms.microTickInterval, ms.tradeTickInterval, ms.macroTickInterval, ms.dayTickInterval)

	for ms.running {
		select {
		case <-microTicker.C:
			ms.onMicroTick()
			
		case <-tradeTicker.C:
			ms.onTradeCycle()
			
		case <-macroTicker.C:
			ms.onMacroCycle()
			
		case <-dayTicker.C:
			ms.onDayCycle()
		}
	}
}

// onMicroTick MicroTick处理 (0.5秒) - 价格更新、订单撮合、K线更新
func (ms *MarketSimulator) onMicroTick() {
	ms.microTickCount++
	ms.updatePricesMicroTick()
	ms.updateKLines() // 更新K线数据
	ms.broadcastUpdate()
	
	// 每20次MicroTick打印一次（10秒）
	if ms.microTickCount%20 == 0 {
		ms.mu.RLock()
		log.Printf("=== MicroTick #%d (10s) ===", ms.microTickCount)
		for _, stock := range ms.stocks {
			log.Printf("%s: $%.2f (%.2f%%), Vol: %d, Sentiment: %.1f", 
				stock.Symbol, stock.Price, stock.ChangePercent, stock.Volume, stock.GetEffectiveSentiment())
		}
		ms.mu.RUnlock()
	}
}

// onTradeCycle TradeCycle处理 (2秒) - AI基金交易（降低频率）
func (ms *MarketSimulator) onTradeCycle() {
	ms.tradeTickCount++
	
	// 模拟订单簿变化（买卖压力）
	ms.simulateOrderBookActivity()
	
	// 调用AI基金进行交易
	// 每15次TradeCycle（45秒）调用一次
	if ms.aiEnabled && ms.tradeTickCount%15 == 0 {
		ms.callAIFunds()
	}
	
	// 每5次TradeCycle广播基金排行榜（10秒）
	if ms.tradeTickCount%5 == 0 {
		ms.broadcastFundRanking()
	}
	
	// 每5次TradeCycle打印一次（10秒）
	if ms.tradeTickCount%5 == 0 {
		log.Printf("TradeCycle #%d: Order book activity simulated", ms.tradeTickCount)
	}
}

// onMacroCycle MacroCycle处理 (10秒) - AI驱动的事件生成（降低频率）
func (ms *MarketSimulator) onMacroCycle() {
	ms.macroTickCount++
	
	log.Printf("=== MacroCycle #%d ===", ms.macroTickCount)
	
	// 每60个cycle（600秒=10分钟）更新一次基准价格
	// 这样涨跌幅会基于最近10分钟的价格变化
	if ms.macroTickCount%60 == 0 {
		ms.mu.Lock()
		for _, stock := range ms.stocks {
			stock.BasePrice = stock.Price
			log.Printf("Updated BasePrice for %s: $%.2f", stock.Symbol, stock.BasePrice)
		}
		ms.mu.Unlock()
	}
	
	// 1. 模拟宏观经济变化（确定性）
	ms.updateMacroEconomics()
	
	// 2. 让AI观察市场并决定是否生成事件
	if ms.aiEnabled {
		// 每30个cycle（300秒=5分钟）调用一次NewsGPT
		if ms.macroTickCount%30 == 0 {
			go ms.callNewsAI()
		}
		
		// 每10个cycle（100秒）调用一次央行
		if ms.macroTickCount%10 == 0 {
			go ms.callCentralBankAI()
		}
		
		// 每10个cycle（100秒）调用一次政府
		if ms.macroTickCount%10 == 1 {
			go ms.callGovernmentAI()
		}
		
		// 每8个cycle（80秒）调用一次社交AI
		if ms.macroTickCount%8 == 0 {
			go ms.callSocialAI()
		}
		
		// CEO决策：条件触发（基于公司状态 + 随机概率）
		ms.checkCEOTriggers()
	}
	
	// 3. 模拟社交情绪自然变化（小幅度）
	ms.updateSocialSentiment()
	
	// 4. 清理过期的事件修正器
	ms.cleanupExpiredModifiers()
}

// onDayCycle DayCycle处理 (240秒 = 4分钟) - 财报、内在价值更新、IPO、公司行为
func (ms *MarketSimulator) onDayCycle() {
	ms.dayTickCount++
	
	log.Printf("=== DayCycle #%d (Game Day) ===", ms.dayTickCount)
	
	ms.mu.Lock()
	
	for _, stock := range ms.stocks {
		if stock.IsBankrupt {
			continue
		}
		// 1. 更新内在价值（确定性公式）
		ms.updateIntrinsicValue(stock)
		
		// 2. 发布财报
		ms.publishEarnings(stock)
		
		// 3. 清理过期修正器
		stock.CleanupExpiredModifiers()
	}
	
	ms.mu.Unlock()
	
	// 4. 检查是否应该IPO新公司（异步）
	if ms.aiEnabled {
		go ms.checkIPO()
	}
	
	// 5. 检查公司行为（收购/破产等）（异步，每3个DayCycle检查一次）
	if ms.aiEnabled && ms.dayTickCount%3 == 0 {
		go ms.checkCorporateActions()
	}
	
	log.Printf("DayCycle complete: Updated intrinsic values and published earnings")
}

// updatePricesMicroTick MicroTick价格更新 (0.5秒) - 趋势驱动 + 安全限制
func (ms *MarketSimulator) updatePricesMicroTick() {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	for _, stock := range ms.stocks {
		// 跳过破产公司
		if stock.IsBankrupt {
			continue
		}
		
		// 获取当前公允价格
		currentFairPrice := stock.FairPrice
		if currentFairPrice == 0 {
			currentFairPrice = stock.Price
			stock.FairPrice = currentFairPrice
		}
		
		// === 趋势系统：创造持续性的涨跌而非来回震荡 ===
		stock.TrendDuration++
		
		// 初始化或趋势到期时，生成新趋势
		if stock.TrendTarget == 0 || stock.TrendDuration >= stock.TrendTarget {
			// 新趋势方向：受基本面、情绪、随机性影响
			sentiment := stock.GetEffectiveSentiment()
			
			// 基本面偏向：更对称，不再单方面看多
			fundamentalBias := 0.0
			if stock.GrowthRate > 0.15 {
				fundamentalBias = 0.08
			} else if stock.GrowthRate > 0.05 {
				fundamentalBias = 0.03
			} else if stock.GrowthRate < -0.05 {
				fundamentalBias = -0.08
			} else if stock.GrowthRate < 0 {
				fundamentalBias = -0.03
			}
			
			// 价格偏离内在价值时，趋势偏向回归（加强回归力度）
			reversionBias := 0.0
			if stock.IntrinsicValue > 0 {
				divergence := (currentFairPrice - stock.IntrinsicValue) / stock.IntrinsicValue
				// 任何偏离都产生回归力，偏离越大越强
				reversionBias = -divergence * 1.0
			}
			
			// 情绪偏向：大幅削弱，防止情绪主导趋势
			sentimentBias := sentiment / 200.0 // 从 /80 改为 /200，削弱60%
			
			// 新趋势 = 基本面偏向 + 回归偏向 + 情绪偏向 + 随机（随机占主导）
			stock.Trend = fundamentalBias + reversionBias + sentimentBias + (rand.Float64()-0.5)*0.8
			if stock.Trend > 1.0 { stock.Trend = 1.0 }
			if stock.Trend < -1.0 { stock.Trend = -1.0 }
			
			// 趋势持续时间：60-600个tick（30秒到5分钟）
			stock.TrendTarget = 60 + rand.Intn(540)
			stock.TrendDuration = 0
			
			log.Printf("📈 %s 新趋势: %.2f, 持续 %d ticks", stock.Symbol, stock.Trend, stock.TrendTarget)
		}
		
		// 趋势衰减：越接近到期越弱
		trendProgress := float64(stock.TrendDuration) / float64(stock.TrendTarget)
		trendStrength := stock.Trend * (1.0 - trendProgress*0.5) // 后半段趋势减弱
		
		// === 漂移率：基于公司基本面的长期方向（大幅削弱） ===
		stock.DriftRate = stock.GrowthRate * 0.000005 // 从0.00003降低6倍
		if stock.Profit < 0 {
			stock.DriftRate -= 0.000005 // 亏损时向下漂移
		}
		
		// 1. 订单不平衡因子
		orderImbalance := ms.calculateOrderImbalance(stock)
		
		// 2. 流动性因子
		liquidity := float64(stock.Volume)
		liquidityFactor := ms.calculateLiquidityFactor(liquidity)
		
		// 3. 情绪因子 - 大幅削弱直接影响
		sentiment := stock.GetEffectiveSentiment()
		sentimentFactor := sentiment * ms.sentimentStrength * 0.1 // 从0.3降到0.1
		
		// 4. 均值回归 - 加强版：始终存在，偏离越大越强
		intrinsicValue := stock.IntrinsicValue
		if intrinsicValue == 0 {
			intrinsicValue = stock.OpenPrice
		}
		valueDivergence := 0.0
		if intrinsicValue > 0 {
			divergenceRatio := (currentFairPrice - intrinsicValue) / intrinsicValue
			absDivergence := math.Abs(divergenceRatio)
			
			// 始终存在回归力，不再有5%的死区
			strength := 0.0
			if absDivergence > 0.30 {
				strength = 0.008 // 强力回归（从0.003提升）
			} else if absDivergence > 0.15 {
				strength = 0.004 // 中等回归（从0.001提升）
			} else if absDivergence > 0.05 {
				strength = 0.0015 // 轻微回归（从0.0003提升）
			} else {
				strength = 0.0005 // 微弱回归（新增，消除死区）
			}
			valueDivergence = -divergenceRatio * strength
		}
		
		// 5. AI影响因子 - 更新内在价值但减弱直接拉力
		aiFactor := 0.0
		if ms.aiEnabled {
			company, err := ms.aiClient.GetCompany(stock.Symbol)
			if err == nil {
				stock.IntrinsicValue = company.IntrinsicValue
				intrinsicValue = company.IntrinsicValue
				
				if intrinsicValue > 0 {
					aiDivergence := (intrinsicValue - currentFairPrice) / currentFairPrice
					aiFactor = aiDivergence * 0.03
				}
			}
		}
		
		// 6. 宏观因子
		macroFactor := ms.getMacroFactor()
		
		// 7. 动量因子 - 大幅削弱，防止正反馈
		momentum := stock.ChangePercent / 100.0 * 0.05 // 从0.15降到0.05
		// 动量衰减：涨跌幅越大，动量贡献越小（防止失控）
		if math.Abs(stock.ChangePercent) > 10 {
			momentum *= 0.1 // 大幅涨跌时几乎无动量
		} else if math.Abs(stock.ChangePercent) > 5 {
			momentum *= 0.3
		}
		
		// 8. 随机噪声 - 用正态分布更真实
		noise := rand.NormFloat64() * 0.0008
		
		// 9. 动态波动率
		baseVolatility := stock.GetEffectiveVolatility()
		
		recentChange := math.Abs(stock.ChangePercent)
		volatilityMultiplier := 1.0
		if recentChange > 5.0 {
			// 大幅波动时降低波动率（市场自我修正）
			volatilityMultiplier = 0.6 + rand.Float64()*0.3
		} else if recentChange > 3.0 {
			volatilityMultiplier = 0.8 + rand.Float64()*0.4
		} else if recentChange < 0.5 {
			volatilityMultiplier = 0.8 + rand.Float64()*0.4
		} else {
			volatilityMultiplier = 1.0 + rand.Float64()*0.3
		}
		
		dynamicVolatility := baseVolatility * volatilityMultiplier
		
		// === 综合价格变动公式 ===
		priceChange := (
			trendStrength*0.002 +                  // 趋势是主要驱动力（降低系数）
			stock.DriftRate +                      // 基本面漂移
			orderImbalance*liquidityFactor*0.8 +   // 订单不平衡
			sentimentFactor +                      // 情绪（弱化）
			valueDivergence +                      // 均值回归（渐进式）
			aiFactor +                             // AI影响（弱化）
			momentum +                             // 动量（有衰减）
			macroFactor +                          // 宏观
			noise) * dynamicVolatility             // 波动率缩放
		
		// 限制单次变动幅度
		maxChange := ms.priceChangeLimit
		if math.Abs(priceChange) > maxChange {
			if priceChange > 0 {
				priceChange = maxChange
			} else {
				priceChange = -maxChange
			}
		}
		
		// 更新公允价格
		newFairPrice := currentFairPrice * (1 + priceChange)
		stock.FairPrice = newFairPrice
		
		// 显示价格向公允价格靠拢
		priceGap := newFairPrice - stock.Price
		convergenceSpeed := 0.5 + rand.Float64()*0.3
		stock.Price += priceGap * convergenceSpeed
		
		// 成交价噪声
		stock.Price += stock.Price * rand.NormFloat64() * 0.0005
		
		// === 硬性安全限制：价格不能偏离内在价值太远 ===
		if intrinsicValue > 0 {
			maxPrice := intrinsicValue * 2.0  // 最高2倍内在价值（从3倍收紧）
			minPrice := intrinsicValue * 0.3  // 最低0.3倍内在价值（从0.2提高）
			if stock.Price > maxPrice {
				stock.Price = maxPrice
				stock.FairPrice = maxPrice
				log.Printf("⚠️ %s 价格触及上限 (2x内在价值 $%.2f)，强制回调", stock.Symbol, intrinsicValue)
			}
			if stock.Price < minPrice {
				stock.Price = minPrice
				stock.FairPrice = minPrice
				log.Printf("⚠️ %s 价格触及下限 (0.3x内在价值 $%.2f)，强制回升", stock.Symbol, intrinsicValue)
			}
		}
		
		// 确保价格不会变成负数、无穷大或NaN
		if stock.Price < 0.01 || math.IsNaN(stock.Price) || math.IsInf(stock.Price, 0) {
			log.Printf("⚠️ Invalid price detected for %s: %.2f, resetting to OpenPrice: %.2f", stock.Symbol, stock.Price, stock.OpenPrice)
			stock.Price = stock.OpenPrice
			stock.FairPrice = stock.OpenPrice
		}
		
		// 确保FairPrice也有效
		if math.IsNaN(stock.FairPrice) || math.IsInf(stock.FairPrice, 0) || stock.FairPrice <= 0 {
			stock.FairPrice = stock.Price
		}
		
		// 计算相对基准价格的变化（用于显示涨跌幅）
		if stock.BasePrice > 0 {
			stock.Change = stock.Price - stock.BasePrice
			stock.ChangePercent = (stock.Change / stock.BasePrice) * 100.0
		} else {
			stock.Change = 0
			stock.ChangePercent = 0
		}
		
		// 更新成交量
		volumeBase := 3000 + rand.Intn(10000)
		volumeFromVolatility := int64(math.Abs(priceChange) * 300000)
		volumeFromImbalance := int64(math.Abs(orderImbalance) * 100000)
		stock.Volume += int64(volumeBase) + volumeFromVolatility + volumeFromImbalance
	}
}

// calculateOrderImbalance 计算订单不平衡
func (ms *MarketSimulator) calculateOrderImbalance(stock *Stock) float64 {
	totalVolume := stock.BidVolume + stock.AskVolume
	if totalVolume == 0 {
		return 0
	}
	
	// 订单不平衡 = (买单量 - 卖单量) / 总量
	// 范围: [-1, 1]
	return float64(stock.BidVolume-stock.AskVolume) / float64(totalVolume)
}

// calculateLiquidityFactor 计算流动性因子
func (ms *MarketSimulator) calculateLiquidityFactor(liquidity float64) float64 {
	// 流动性越低，订单不平衡的影响越大
	if liquidity < 100000 {
		return 0.02 // 低流动性，高影响
	} else if liquidity < 1000000 {
		return 0.005 // 中等流动性
	} else {
		return 0.001 // 高流动性，低影响
	}
}

// getMacroFactor 获取宏观因子
func (ms *MarketSimulator) getMacroFactor() float64 {
	// 利率影响：利率上升，股价下跌
	interestRateEffect := -ms.interestRate * 0.0002
	
	// GDP增长影响：增长加速，股价上涨
	gdpEffect := ms.gdpGrowth * 0.0001
	
	// 通胀影响：通胀上升，股价波动
	inflationEffect := (rand.Float64() - 0.5) * ms.inflationRate * 0.0001
	
	return interestRateEffect + gdpEffect + inflationEffect
}

// simulateOrderBookActivity 模拟订单簿活动（逆向压力，防止单边行情）
func (ms *MarketSimulator) simulateOrderBookActivity() {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	for _, stock := range ms.stocks {
		// 逆向调整：涨多了卖压增加，跌多了买压增加（均值回归）
		if stock.ChangePercent > 2 {
			// 涨幅大时，获利盘卖出增加
			stock.AskVolume = int64(float64(stock.AskVolume) * (1.0 + rand.Float64()*0.15))
			stock.BidVolume = int64(float64(stock.BidVolume) * (1.0 - rand.Float64()*0.05))
		} else if stock.ChangePercent < -2 {
			// 跌幅大时，抄底盘买入增加
			stock.BidVolume = int64(float64(stock.BidVolume) * (1.0 + rand.Float64()*0.15))
			stock.AskVolume = int64(float64(stock.AskVolume) * (1.0 - rand.Float64()*0.05))
		} else {
			// 平衡时，随机波动
			stock.BidVolume = int64(float64(stock.BidVolume) * (1.0 + (rand.Float64()-0.5)*0.1))
			stock.AskVolume = int64(float64(stock.AskVolume) * (1.0 + (rand.Float64()-0.5)*0.1))
		}
		
		// 确保最小流动性
		if stock.BidVolume < 10000 {
			stock.BidVolume = 10000
		}
		if stock.AskVolume < 10000 {
			stock.AskVolume = 10000
		}
	}
}

// updateMacroEconomics 更新宏观经济状态
func (ms *MarketSimulator) updateMacroEconomics() {
	// 利率随机游走
	ms.interestRate += (rand.Float64() - 0.5) * 0.001
	if ms.interestRate < 0 {
		ms.interestRate = 0
	}
	if ms.interestRate > 0.15 {
		ms.interestRate = 0.15
	}
	
	// GDP增长随机波动
	ms.gdpGrowth += (rand.Float64() - 0.5) * 0.005
	if ms.gdpGrowth < -0.05 {
		ms.gdpGrowth = -0.05
	}
	if ms.gdpGrowth > 0.10 {
		ms.gdpGrowth = 0.10
	}
	
	// 通胀随机波动
	ms.inflationRate += (rand.Float64() - 0.5) * 0.002
	if ms.inflationRate < 0 {
		ms.inflationRate = 0
	}
	if ms.inflationRate > 0.10 {
		ms.inflationRate = 0.10
	}
	
	log.Printf("Macro: Interest=%.2f%%, GDP=%.2f%%, Inflation=%.2f%%", 
		ms.interestRate*100, ms.gdpGrowth*100, ms.inflationRate*100)
}

// generateNewsContent 生成新闻内容
func (ms *MarketSimulator) generateNewsContent(sector string, sentimentDelta float64) (string, string) {
	// 如果AI可用，尝试使用AI生成
	if ms.aiEnabled {
		context := map[string]interface{}{
			"sector":         sector,
			"sentiment_hint": sentimentDelta,
			"market_state": map[string]interface{}{
				"avg_price_change": ms.calculateAvgPriceChange(),
				"volatility":       ms.baseVolatility,
				"volume":           ms.calculateTotalVolume(),
			},
		}
		
		newsOutput, err := ms.aiClient.GenerateNewsAI(context)
		if err == nil && newsOutput != nil {
			// AI生成成功
			log.Printf("AI Generated News: %s", newsOutput.Headline)
			return newsOutput.Headline, newsOutput.Description
		}
		
		// AI失败，回退到模板
		log.Printf("AI news generation failed: %v, using template", err)
	}
	
	// 回退到模板生成（AI不可用或失败时）
	return ms.generateNewsTemplate(sector, sentimentDelta)
}

// generateNewsTemplate 使用模板生成新闻（回退方案）
func (ms *MarketSimulator) generateNewsTemplate(sector string, sentimentDelta float64) (string, string) {
	// 根据情绪值确定新闻类型
	isPositive := sentimentDelta > 0
	
	// 新闻模板
	templates := map[string][]struct {
		positive string
		negative string
	}{
		"Technology": {
			{positive: "科技突破：%s行业迎来创新浪潮", negative: "技术危机：%s行业面临重大挑战"},
			{positive: "AI革命：%s公司发布突破性产品", negative: "网络安全：%s行业遭遇数据泄露"},
			{positive: "市场扩张：%s领域需求激增", negative: "监管压力：%s行业面临新规限制"},
		},
		"Finance": {
			{positive: "金融创新：%s行业盈利能力提升", negative: "信贷危机：%s行业坏账率上升"},
			{positive: "市场信心：%s板块获机构增持", negative: "流动性紧张：%s行业融资困难"},
			{positive: "政策利好：%s领域获政府支持", negative: "监管风暴：%s行业面临严查"},
		},
		"Healthcare": {
			{positive: "医疗突破：%s领域新药获批", negative: "临床失败：%s行业研发受挫"},
			{positive: "需求增长：%s市场规模扩大", negative: "价格压力：%s行业利润下滑"},
			{positive: "并购整合：%s板块迎来重组", negative: "安全事故：%s行业遭遇信任危机"},
		},
		"Energy": {
			{positive: "能源转型：%s行业投资激增", negative: "供应短缺：%s行业面临危机"},
			{positive: "价格上涨：%s板块盈利改善", negative: "环保压力：%s行业面临转型"},
			{positive: "技术进步：%s领域效率提升", negative: "需求疲软：%s行业前景黯淡"},
		},
	}
	
	// 选择模板
	sectorTemplates := templates[sector]
	if len(sectorTemplates) == 0 {
		sectorTemplates = templates["Technology"]
	}
	
	template := sectorTemplates[rand.Intn(len(sectorTemplates))]
	
	var title, description string
	if isPositive {
		title = fmt.Sprintf(template.positive, sector)
		description = fmt.Sprintf("据悉，%s行业近期出现新的发展动态，多家企业正在推进相关业务布局。", sector)
	} else {
		title = fmt.Sprintf(template.negative, sector)
		description = fmt.Sprintf("消息人士透露，%s行业近期面临新的挑战，部分企业正在调整经营策略。", sector)
	}
	
	return title, description
}

// calculateAvgPriceChange 计算平均价格变化
func (ms *MarketSimulator) calculateAvgPriceChange() float64 {
	if len(ms.stocks) == 0 {
		return 0
	}
	
	total := 0.0
	for _, stock := range ms.stocks {
		total += stock.ChangePercent
	}
	return total / float64(len(ms.stocks))
}

// calculateTotalVolume 计算总成交量
func (ms *MarketSimulator) calculateTotalVolume() int64 {
	total := int64(0)
	for _, stock := range ms.stocks {
		total += stock.Volume
	}
	return total
}

// translateText 翻译文本到中文（如果AI服务可用）
func (ms *MarketSimulator) translateText(text string) string {
	if !ms.aiEnabled || ms.aiClient == nil || text == "" {
		return text
	}
	
	translated, err := ms.aiClient.TranslateText(text, "zh")
	if err != nil {
		log.Printf("Translation failed, using original text: %v", err)
		return text
	}
	
	return translated
}

// broadcastNewsEvent 广播新闻事件（翻译后发送中文，数据库存储中英文）
func (ms *MarketSimulator) broadcastNewsEvent(titleEn, descriptionEn, sector string, sentiment float64, affectedSymbols []string, duration int) {
	// 立即翻译英文到中文
	titleZh := ms.translateText(titleEn)
	descriptionZh := ms.translateText(descriptionEn)
	
	// 广播中文版本给客户端
	newsEvent := map[string]interface{}{
		"type": "news_event",
		"data": map[string]interface{}{
			"title":           titleZh,
			"description":     descriptionZh,
			"sector":          sector,
			"sentiment":       sentiment,
			"affectedSymbols": affectedSymbols,
			"duration":        duration,
			"timestamp":       ms.getGameTimeUnix(),
		},
	}
	
	if data, err := json.Marshal(newsEvent); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			log.Println("Broadcast channel full, skipping news event")
		}
	}
	
	// 保存到数据库（同时存储中英文）
	if ms.db != nil {
		go func() {
			event := database.NewsEvent{
				Timestamp:       ms.getGameTimeValue(),
				GameTime:        ms.getGameTimeUnix(),
				EventType:       "news",
				Title:           titleZh,
				TitleEn:         titleEn,
				Description:     descriptionZh,
				DescriptionEn:   descriptionEn,
				Sector:          sector,
				Sentiment:       sentiment,
				AffectedSymbols: affectedSymbols,
				Metadata:        fmt.Sprintf(`{"duration":%d}`, duration),
			}
			if err := ms.db.SaveNewsEvent(event); err != nil {
				log.Printf("Failed to save news event to database: %v", err)
			}
		}()
	}
}

// updateSocialSentiment 更新社交情绪 - 均值回归 + 随机变化
func (ms *MarketSimulator) updateSocialSentiment() {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	for _, stock := range ms.stocks {
		// 情绪均值回归：强力拉向0（每10秒衰减5%）
		// 这是防止情绪永远顶格的关键机制
		stock.BaseSentiment *= 0.95
		
		// 随机扰动（对称）
		stock.BaseSentiment += (rand.Float64() - 0.5) * 2.0
		
		// 限制范围
		if stock.BaseSentiment > 30 {
			stock.BaseSentiment = 30
		}
		if stock.BaseSentiment < -30 {
			stock.BaseSentiment = -30
		}
	}
}

// cleanupExpiredModifiers 清理所有股票的过期修正器
func (ms *MarketSimulator) cleanupExpiredModifiers() {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	for _, stock := range ms.stocks {
		stock.CleanupExpiredModifiers()
	}
}

// updateIntrinsicValue 更新内在价值（有涨有跌，不总是上升）
func (ms *MarketSimulator) updateIntrinsicValue(stock *Stock) {
	// 基本公式：growth - debt cost + 随机冲击
	growthContribution := stock.GrowthRate * ms.gdpGrowth
	debtCost := stock.DebtRatio * ms.interestRate
	
	// 随机冲击：可能是正面也可能是负面（模拟意外事件）
	randomShock := (rand.Float64() - 0.5) * 0.01 // ±0.5%
	
	change := growthContribution - debtCost + randomShock
	stock.IntrinsicValue += stock.IntrinsicValue * change
	
	// 内在价值不能低于初始价格的20%
	minValue := stock.OpenPrice * 0.2
	if stock.IntrinsicValue < minValue {
		stock.IntrinsicValue = minValue
	}
	
	log.Printf("%s: Intrinsic Value updated to $%.2f (Growth: %.4f%%, Debt Cost: %.4f%%, Shock: %.4f%%)", 
		stock.Symbol, stock.IntrinsicValue, growthContribution*100, debtCost*100, randomShock*100)
}

// publishEarnings 发布财报（有好有坏，不总是正面）
func (ms *MarketSimulator) publishEarnings(stock *Stock) {
	// 基于增长率更新收入（增长率可能为负）
	stock.Revenue *= (1 + stock.GrowthRate)
	
	// 利润率波动：-5% 到 +20%，受宏观环境影响
	profitMargin := 0.05 + (rand.Float64()-0.5)*0.2 + ms.gdpGrowth*0.5
	if profitMargin < -0.05 {
		profitMargin = -0.05
	}
	if profitMargin > 0.20 {
		profitMargin = 0.20
	}
	stock.Profit = stock.Revenue * profitMargin
	
	// 增长率自然衰减：防止无限增长
	// 高增长公司增长率逐渐下降，低增长公司可能恢复
	stock.GrowthRate *= 0.92 // 每个DayCycle衰减8%
	stock.GrowthRate += (rand.Float64() - 0.55) * 0.03 // 略偏负的随机扰动
	if stock.GrowthRate > 0.30 {
		stock.GrowthRate = 0.30
	}
	if stock.GrowthRate < -0.15 {
		stock.GrowthRate = -0.15
	}
	
	// 负债率也会波动
	stock.DebtRatio += (rand.Float64() - 0.45) * 0.02 // 略偏正（负债倾向增加）
	if stock.DebtRatio < 0.05 {
		stock.DebtRatio = 0.05
	}
	if stock.DebtRatio > 0.8 {
		stock.DebtRatio = 0.8
	}
	
	// 计算EPS
	sharesOutstanding := stock.MarketCap / stock.Price
	if sharesOutstanding <= 0 {
		sharesOutstanding = 1e9
	}
	eps := stock.Profit / sharesOutstanding
	
	// 财报惊喜影响情绪
	surprise := 0.0
	if stock.ExpectedEPS != 0 {
		surprise = (eps - stock.ExpectedEPS) / math.Abs(stock.ExpectedEPS)
	}
	sentimentImpact := surprise * 8 // 降低影响系数
	
	stock.BaseSentiment += sentimentImpact
	if stock.BaseSentiment > 30 {
		stock.BaseSentiment = 30
	}
	if stock.BaseSentiment < -30 {
		stock.BaseSentiment = -30
	}
	
	// 更新预期EPS（加入噪声，不总是准确预测）
	stock.ExpectedEPS = eps * (1 + (rand.Float64()-0.5)*0.2)
	
	log.Printf("%s: Earnings - Revenue=$%.0f, Profit=$%.0f (margin=%.1f%%), EPS=%.2f, GrowthRate=%.2f%%, Sentiment impact: %.1f", 
		stock.Symbol, stock.Revenue, stock.Profit, profitMargin*100, eps, stock.GrowthRate*100, sentimentImpact)
}

// updateStockRandom 使用随机波动更新股票（已废弃，保留作为备用）
func (ms *MarketSimulator) updateStockRandom(stock *Stock) {
	// 随机波动 -0.5% 到 +0.5%
	changePercent := (rand.Float64() - 0.5) * 1.0
	priceChange := stock.Price * changePercent / 100.0

	// 更新价格
	stock.Price += priceChange

	// 确保价格不会太离谱
	if stock.Price < stock.OpenPrice*0.5 {
		stock.Price = stock.OpenPrice * 0.5
	}
	if stock.Price > stock.OpenPrice*2.0 {
		stock.Price = stock.OpenPrice * 2.0
	}

	// 计算相对基准价格的变化
	stock.Change = stock.Price - stock.BasePrice
	stock.ChangePercent = (stock.Change / stock.BasePrice) * 100.0

	// 更新成交量
	stock.Volume += int64(rand.Intn(10000))
}

// updateKLines 更新K线数据（实时更新当前K线）
func (ms *MarketSimulator) updateKLines() {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	currentTime := ms.getGameTimeUnix()
	
	for _, stock := range ms.stocks {
		// 初始化K线缓冲区
		if stock.kLinePriceBuffer == nil {
			stock.kLinePriceBuffer = make([]float64, 0, 10)
			stock.kLineStartTime = currentTime
			stock.kLineHistory = make([]*KLineData, 0, 200)
			log.Printf("[%s] Initialized kline buffer", stock.Symbol)
		}
		
		// 添加当前价格到缓冲区
		stock.kLinePriceBuffer = append(stock.kLinePriceBuffer, stock.Price)
		
		// 计算当前K线的OHLC
		open := stock.kLinePriceBuffer[0]
		close := stock.kLinePriceBuffer[len(stock.kLinePriceBuffer)-1]
		high := maxFloat(stock.kLinePriceBuffer)
		low := minFloat(stock.kLinePriceBuffer)
		
		kline := &KLineData{
			Time:   stock.kLineStartTime,
			Open:   open,
			High:   high,
			Low:    low,
			Close:  close,
			Volume: stock.Volume,
		}
		
		// 每次价格更新都广播当前K线状态
		ms.broadcastKLine(stock.Symbol, kline)
		
		// 如果累积了10个价格点，完成当前K线并开始新的K线
		if len(stock.kLinePriceBuffer) >= 10 {
			log.Printf("[%s] Completed KLine: O=%.2f H=%.2f L=%.2f C=%.2f (range: %.2f, %.2f%%)",
				stock.Symbol, open, high, low, close, high-low, (high-low)/open*100)
			
			// 保存到历史记录（保留最近200根）
			stock.kLineHistory = append(stock.kLineHistory, kline)
			if len(stock.kLineHistory) > 200 {
				stock.kLineHistory = stock.kLineHistory[len(stock.kLineHistory)-200:]
			}
			
			// 保存到数据库
			if ms.db != nil {
				go func(k *KLineData, symbol string) {
					dbKLine := database.KLineData{
						Timestamp: k.Time,
						Symbol:    symbol,
						Open:      k.Open,
						High:      k.High,
						Low:       k.Low,
						Close:     k.Close,
						Volume:    k.Volume,
					}
					if err := ms.db.SaveKLine(dbKLine); err != nil {
						log.Printf("⚠️ Failed to save kline to database: %v", err)
					}
				}(kline, stock.Symbol)
			}
			
			// 重置缓冲区，开始新K线
			stock.kLinePriceBuffer = make([]float64, 0, 10)
			stock.kLineStartTime = currentTime
		}
	}
}

// 辅助函数：获取切片中的最大值
func maxFloat(slice []float64) float64 {
	if len(slice) == 0 {
		return 0
	}
	max := slice[0]
	for _, v := range slice {
		if v > max {
			max = v
		}
	}
	return max
}

// 辅助函数：获取切片中的最小值
func minFloat(slice []float64) float64 {
	if len(slice) == 0 {
		return 0
	}
	min := slice[0]
	for _, v := range slice {
		if v < min {
			min = v
		}
	}
	return min
}

// broadcastKLine 广播K线数据
func (ms *MarketSimulator) broadcastKLine(symbol string, kline *KLineData) {
	message := map[string]interface{}{
		"type": "kline",
		"data": map[string]interface{}{
			"symbol": symbol,
			"time":   kline.Time,
			"open":   math.Round(kline.Open*100) / 100,
			"high":   math.Round(kline.High*100) / 100,
			"low":    math.Round(kline.Low*100) / 100,
			"close":  math.Round(kline.Close*100) / 100,
			"volume": kline.Volume,
		},
	}
	
	if data, err := json.Marshal(message); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			// Channel full, skip
		}
	}
}

// GetHistoricalKLines 获取历史K线数据
func (ms *MarketSimulator) GetHistoricalKLines(symbol string) []*KLineData {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	
	stock, exists := ms.stocks[symbol]
	if !exists || stock.kLineHistory == nil {
		return []*KLineData{}
	}
	
	// 返回副本，避免并发问题
	history := make([]*KLineData, len(stock.kLineHistory))
	copy(history, stock.kLineHistory)
	return history
}

// GetAllHistoricalKLines 获取所有股票的历史K线数据
func (ms *MarketSimulator) GetAllHistoricalKLines() interface{} {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	
	result := make(map[string][]*KLineData)
	for symbol, stock := range ms.stocks {
		if stock.kLineHistory != nil && len(stock.kLineHistory) > 0 {
			history := make([]*KLineData, len(stock.kLineHistory))
			copy(history, stock.kLineHistory)
			result[symbol] = history
		}
	}
	return result
}

// broadcastUpdate 广播更新
func (ms *MarketSimulator) broadcastUpdate() {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// 为每个股票发送市场数据更新（不包含timestamp，由gateway添加）
	for _, stock := range ms.stocks {
		msg := map[string]interface{}{
			"type": "market_data",
			"data": map[string]interface{}{
				"symbol":  stock.Symbol,
				"price":   math.Round(stock.Price*100) / 100,
				"volume":  stock.Volume,
				"bid":     math.Round((stock.Price-0.01)*100) / 100,
				"ask":     math.Round((stock.Price+0.01)*100) / 100,
				"bidSize": rand.Intn(1000) + 100,
				"askSize": rand.Intn(1000) + 100,
			},
		}

		if data, err := json.Marshal(msg); err == nil {
			select {
			case ms.broadcast <- data:
			default:
				// 频道满了，跳过
			}
		}
	}

	// 发送公司列表更新
	companies := make([]map[string]interface{}, 0, len(ms.stocks))
	for _, stock := range ms.stocks {
		companyData := map[string]interface{}{
			"symbol":        stock.Symbol,
			"name":          stock.Name,
			"sector":        stock.Sector,
			"price":         math.Round(stock.Price*100) / 100,
			"change":        math.Round(stock.Change*100) / 100,
			"changePercent": math.Round(stock.ChangePercent*100) / 100,
			"volume":        stock.Volume,
			"marketCap":     stock.MarketCap,
		}
		if stock.ParentCompany != "" {
			companyData["parentCompany"] = stock.ParentCompany
		}
		if stock.IsBankrupt {
			companyData["isBankrupt"] = true
		}
		companies = append(companies, companyData)
	}

	companiesMsg := map[string]interface{}{
		"type": "companies",
		"data": companies,
	}

	if data, err := json.Marshal(companiesMsg); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			log.Println("Broadcast channel full, skipping companies update")
		}
	}
}

// IsAIEnabled 检查AI是否启用
func (ms *MarketSimulator) IsAIEnabled() bool {
	return ms.aiEnabled
}

// RunDayCycle 运行AI日循环
func (ms *MarketSimulator) RunDayCycle() error {
	if !ms.aiEnabled {
		return nil
	}
	return ms.aiClient.RunDayCycle()
}

// RunWeekCycle 运行AI周循环
func (ms *MarketSimulator) RunWeekCycle() error {
	if !ms.aiEnabled {
		return nil
	}
	return ms.aiClient.RunWeekCycle()
}

// GenerateEvent 生成市场事件
func (ms *MarketSimulator) GenerateEvent(eventType string) error {
	if !ms.aiEnabled {
		return nil
	}
	
	ms.mu.RLock()
	symbols := make([]string, 0, len(ms.stocks))
	sectors := make(map[string]bool)
	for _, stock := range ms.stocks {
		symbols = append(symbols, stock.Symbol)
		sectors[stock.Sector] = true
	}
	ms.mu.RUnlock()
	
	sectorList := make([]string, 0, len(sectors))
	for sector := range sectors {
		sectorList = append(sectorList, sector)
	}
	
	event, err := ms.aiClient.GenerateEvent(eventType, symbols, sectorList)
	if err != nil {
		return err
	}
	
	log.Printf("Generated event: %s - %s", event.Type, event.Title)
	
	// 广播事件到客户端
	eventMsg := map[string]interface{}{
		"type": "market_event",
		"data": event,
	}
	
	if data, err := json.Marshal(eventMsg); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			log.Println("Broadcast channel full, skipping event")
		}
	}
	
	return nil
}

// getEnvDuration 从环境变量读取时间间隔（毫秒），如果不存在则返回默认值
func getEnvDuration(key string, defaultMs int) time.Duration {
	if val := os.Getenv(key); val != "" {
		if ms, err := strconv.Atoi(val); err == nil && ms > 0 {
			return time.Duration(ms) * time.Millisecond
		}
	}
	return time.Duration(defaultMs) * time.Millisecond
}

// getEnvFloat 从环境变量读取浮点数，如果不存在则返回默认值
func getEnvFloat(key string, defaultVal float64) float64 {
	if val := os.Getenv(key); val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil && f > 0 {
			return f
		}
	}
	return defaultVal
}

// callNewsAI 调用新闻AI - 让AI决定是否发布新闻
func (ms *MarketSimulator) callNewsAI() {
	ms.mu.RLock()
	
	// 收集市场状态和公司信息（包括描述）
	companies := make([]map[string]interface{}, 0, len(ms.stocks))
	for _, stock := range ms.stocks {
		companies = append(companies, map[string]interface{}{
			"symbol":         stock.Symbol,
			"name":           stock.Name,
			"sector":         stock.Sector,
			"description":    stock.Description, // 添加公司描述防止AI幻觉
			"change_percent": stock.ChangePercent,
			"volume":         stock.Volume,
		})
	}
	
	context := map[string]interface{}{
		"market_state": map[string]interface{}{
			"avg_price_change": ms.calculateAvgPriceChange(),
			"volatility":       ms.baseVolatility,
			"volume":           ms.calculateTotalVolume(),
		},
		"companies": companies,
	}
	
	ms.mu.RUnlock()
	
	// 调用AI
	output, err := ms.aiClient.GenerateNewsAI(context)
	if err != nil {
		log.Printf("News AI call failed: %v", err)
		return
	}
	
	// 检查AI是否决定发布新闻
	if output == nil || output.Headline == "" {
		log.Printf("News AI: No newsworthy events at this time")
		return
	}
	
	// AI决定发布新闻，应用影响
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	log.Printf("News AI: Publishing news - %s", output.Headline)
	log.Printf("News Impact: Sentiment=%.1f, Volatility=%.3f", output.Sentiment, output.VolatilityImpact)
	
	// 确定受影响的股票
	affectedSymbols := make([]string, 0)
	duration := 30 + rand.Intn(90) // 30-120秒
	expireTime := time.Now().Add(time.Duration(duration) * time.Second)
	
	// 如果指定了sector，影响该行业
	if output.Sector != "" {
		for _, stock := range ms.stocks {
			if stock.Sector == output.Sector {
				stock.ActiveModifiers = append(stock.ActiveModifiers, EventModifier{
					SentimentDelta:  output.Sentiment,
					VolatilityDelta: output.VolatilityImpact,
					ExpireTime:      expireTime,
				})
				affectedSymbols = append(affectedSymbols, stock.Symbol)
				
				// 重大新闻导致价格跳跃
				if math.Abs(output.Sentiment) > 20 {
					priceJump := output.Sentiment / 100.0 * 0.3
					stock.Price *= (1 + priceJump)
					stock.FairPrice *= (1 + priceJump)
					log.Printf("%s: Price jump %.2f%% due to major news", stock.Symbol, priceJump*100)
				}
			}
		}
	} else if len(output.AffectedSymbols) > 0 {
		// 如果指定了具体股票
		for _, symbol := range output.AffectedSymbols {
			if stock, exists := ms.stocks[symbol]; exists {
				stock.ActiveModifiers = append(stock.ActiveModifiers, EventModifier{
					SentimentDelta:  output.Sentiment,
					VolatilityDelta: output.VolatilityImpact,
					ExpireTime:      expireTime,
				})
				affectedSymbols = append(affectedSymbols, symbol)
				
				// 重大新闻导致价格跳跃
				if math.Abs(output.Sentiment) > 20 {
					priceJump := output.Sentiment / 100.0 * 0.3
					stock.Price *= (1 + priceJump)
					stock.FairPrice *= (1 + priceJump)
					log.Printf("%s: Price jump %.2f%% due to major news", stock.Symbol, priceJump*100)
				}
			}
		}
	}
	
	// 广播新闻事件
	ms.broadcastNewsEvent(output.Headline, output.Description, output.Sector, output.Sentiment, affectedSymbols, duration)
}

// callCentralBankAI 调用央行AI - 让AI决定是否调整政策
func (ms *MarketSimulator) callCentralBankAI() {
	ms.mu.RLock()
	
	// 构建context
	context := map[string]interface{}{
		"macro_state": map[string]interface{}{
			"interest_rate":     ms.interestRate,
			"inflation_rate":    ms.inflationRate,
			"gdp_growth":        ms.gdpGrowth,
			"unemployment_rate": 0.05, // 简化，使用固定值
		},
		"market_state": map[string]interface{}{
			"avg_price_change": ms.calculateAvgPriceChange(),
			"volatility":       ms.baseVolatility,
			"volume":           ms.calculateTotalVolume(),
		},
	}
	
	ms.mu.RUnlock()
	
	// 调用AI
	output, err := ms.aiClient.CallCentralBank(context)
	if err != nil {
		log.Printf("Central Bank AI call failed: %v", err)
		return
	}
	
	// 检查AI是否决定采取行动
	if output.InterestRateChange == 0 && output.LiquidityInjection == 0 {
		log.Printf("Central Bank: Maintaining current policy")
		return
	}
	
	// AI决定采取行动，应用央行决策
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	// 应用利率变化
	oldRate := ms.interestRate
	ms.interestRate += output.InterestRateChange
	if ms.interestRate < 0 {
		ms.interestRate = 0
	}
	if ms.interestRate > 0.15 {
		ms.interestRate = 0.15
	}
	
	log.Printf("央行决策: 利率 %.2f%% -> %.2f%% (%s), 流动性注入: $%.0f",
		oldRate*100, ms.interestRate*100, output.PolicyTone, output.LiquidityInjection)
	log.Printf("央行理由: %s", output.Reasoning)
	
	// 广播央行决策
	ms.broadcastCentralBankDecision(output)
	
	// 流动性注入影响市场（降低波动率）
	if output.LiquidityInjection > 0 {
		liquidityFactor := output.LiquidityInjection / 10000000 // 归一化
		for _, stock := range ms.stocks {
			stock.BaseVolatility *= (1 - liquidityFactor*0.1)
			if stock.BaseVolatility < 0.01 {
				stock.BaseVolatility = 0.01
			}
		}
	}
}

// callGovernmentAI 调用政府AI - 让AI决定是否出台政策
func (ms *MarketSimulator) callGovernmentAI() {
	ms.mu.RLock()
	
	// 收集行业列表
	sectors := make(map[string]bool)
	for _, stock := range ms.stocks {
		sectors[stock.Sector] = true
	}
	sectorList := make([]string, 0, len(sectors))
	for sector := range sectors {
		sectorList = append(sectorList, sector)
	}
	
	// 构建context
	context := map[string]interface{}{
		"macro_state": map[string]interface{}{
			"gdp_growth":        ms.gdpGrowth,
			"unemployment_rate": 0.05,
			"debt_ratio":        0.6,
		},
		"sectors": sectorList,
	}
	
	ms.mu.RUnlock()
	
	// 调用AI
	output, err := ms.aiClient.CallGovernment(context)
	if err != nil {
		log.Printf("Government AI call failed: %v", err)
		return
	}
	
	// 检查AI是否决定采取行动
	if output.TaxChange == 0 && output.RegulationLevel == 0 && output.TargetSector == "" {
		log.Printf("Government: No policy changes at this time")
		return
	}
	
	// AI决定采取行动，应用政府政策
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	log.Printf("政府政策: 税收变化 %.2f%%, 监管水平 %.2f, 目标行业: %s",
		output.TaxChange*100, output.RegulationLevel, output.TargetSector)
	log.Printf("政府理由: %s", output.Reasoning)
	
	// 税收影响所有公司利润
	if output.TaxChange != 0 {
		for _, stock := range ms.stocks {
			// 税收增加降低利润，减少增长率
			stock.GrowthRate *= (1 - output.TaxChange)
		}
	}
	
	// 监管影响特定行业
	if output.TargetSector != "" {
		for _, stock := range ms.stocks {
			if stock.Sector == output.TargetSector {
				// 高监管降低增长但降低风险
				stock.GrowthRate *= (1 - output.RegulationLevel*0.1)
				stock.BaseVolatility *= (1 - output.RegulationLevel*0.2)
			}
		}
	}
	
	// 广播政府决策
	ms.broadcastGovernmentDecision(output)
}

// callSocialAI 调用社交AI - 让AI决定是否有社交热点
func (ms *MarketSimulator) callSocialAI() {
	ms.mu.RLock()
	
	// 收集公司信息
	companies := make([]map[string]interface{}, 0, len(ms.stocks))
	for _, stock := range ms.stocks {
		companies = append(companies, map[string]interface{}{
			"symbol":         stock.Symbol,
			"change_percent": stock.ChangePercent,
		})
	}
	
	// 构建context
	context := map[string]interface{}{
		"market_state": map[string]interface{}{
			"avg_price_change": ms.calculateAvgPriceChange(),
			"volatility":       ms.baseVolatility,
		},
		"companies":    companies,
		"recent_news":  []interface{}{}, // 简化，后续可以添加新闻历史
	}
	
	ms.mu.RUnlock()
	
	// 调用AI
	output, err := ms.aiClient.AnalyzeSocial(context)
	if err != nil {
		log.Printf("Social AI call failed: %v", err)
		return
	}
	
	// 检查AI是否检测到社交活动
	if output.HypeLevel == 0 && output.FearLevel == 0 && len(output.TrendingSymbols) == 0 {
		log.Printf("Social AI: Social media is quiet")
		return
	}
	
	// AI检测到社交活动，应用社交情绪
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	log.Printf("社交情绪: 炒作 %.1f, 恐慌 %.1f, 情绪转变 %.1f",
		output.HypeLevel, output.FearLevel, output.SentimentShift)
	
	// 炒作和恐慌影响市场整体情绪
	globalSentimentShift := (output.HypeLevel - output.FearLevel) / 10
	
	for _, stock := range ms.stocks {
		// 应用全局情绪转变
		stock.BaseSentiment += globalSentimentShift
		if stock.BaseSentiment > 30 {
			stock.BaseSentiment = 30
		}
		if stock.BaseSentiment < -30 {
			stock.BaseSentiment = -30
		}
		
		// trending股票获得额外关注
		for _, symbol := range output.TrendingSymbols {
			if stock.Symbol == symbol {
				stock.BaseSentiment += output.SentimentShift
				stock.BaseVolatility *= 1.2 // trending增加波动
			}
		}
	}
	
	// 广播社交情绪
	ms.broadcastSocialSentiment(output)
}

// generateNewsEvent 生成新闻事件 - 已废弃，由callNewsAI替代
// 保留作为备用
func (ms *MarketSimulator) generateNewsEvent() {
	ms.mu.RLock()
	
	// 构建context
	context := map[string]interface{}{
		"macro_state": map[string]interface{}{
			"interest_rate":     ms.interestRate,
			"inflation_rate":    ms.inflationRate,
			"gdp_growth":        ms.gdpGrowth,
			"unemployment_rate": 0.05, // 简化，使用固定值
		},
		"market_state": map[string]interface{}{
			"avg_price_change": ms.calculateAvgPriceChange(),
			"volatility":       ms.baseVolatility,
			"volume":           ms.calculateTotalVolume(),
		},
	}
	
	ms.mu.RUnlock()
	
	// 调用AI
	output, err := ms.aiClient.CallCentralBank(context)
	if err != nil {
		log.Printf("Central Bank AI call failed: %v", err)
		return
	}
	
	// 应用央行决策
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	// 应用利率变化
	oldRate := ms.interestRate
	ms.interestRate += output.InterestRateChange
	if ms.interestRate < 0 {
		ms.interestRate = 0
	}
	if ms.interestRate > 0.15 {
		ms.interestRate = 0.15
	}
	
	log.Printf("央行决策: 利率 %.2f%% -> %.2f%% (%s), 流动性注入: $%.0f",
		oldRate*100, ms.interestRate*100, output.PolicyTone, output.LiquidityInjection)
	log.Printf("央行理由: %s", output.Reasoning)
	
	// 广播央行决策
	ms.broadcastCentralBankDecision(output)
	
	// 流动性注入影响市场（降低波动率）
	if output.LiquidityInjection > 0 {
		liquidityFactor := output.LiquidityInjection / 10000000 // 归一化
		for _, stock := range ms.stocks {
			stock.BaseVolatility *= (1 - liquidityFactor*0.1)
			if stock.BaseVolatility < 0.01 {
				stock.BaseVolatility = 0.01
			}
		}
	}
}

// broadcastCentralBankDecision 广播央行决策（翻译后发送中文，数据库存储中英文）
func (ms *MarketSimulator) broadcastCentralBankDecision(output *ai.CentralBankOutput) {
	// 立即翻译英文到中文
	policyToneZh := ms.translateText(output.PolicyTone)
	riskWarningZh := ms.translateText(output.RiskWarning)
	reasoningZh := ms.translateText(output.Reasoning)
	
	// 广播中文版本给客户端
	message := map[string]interface{}{
		"type": "central_bank_decision",
		"data": map[string]interface{}{
			"interest_rate_change": output.InterestRateChange,
			"new_interest_rate":    ms.interestRate,
			"liquidity_injection":  output.LiquidityInjection,
			"policy_tone":          policyToneZh,
			"risk_warning":         riskWarningZh,
			"reasoning":            reasoningZh,
			"timestamp":            ms.getGameTimeUnix(),
		},
	}
	
	if data, err := json.Marshal(message); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			log.Println("Broadcast channel full, skipping central bank decision")
		}
	}
	
	// 保存到数据库（同时存储中英文）
	if ms.db != nil {
		go func() {
			metricsJSON, _ := json.Marshal(map[string]interface{}{
				"interest_rate_change": output.InterestRateChange,
				"new_interest_rate":    ms.interestRate,
				"liquidity_injection":  output.LiquidityInjection,
			})
			
			decision := database.AIDecision{
				Timestamp:    ms.getGameTimeValue(),
				GameTime:     ms.getGameTimeUnix(),
				DecisionType: "central_bank",
				Symbol:       "",
				Title:        fmt.Sprintf("央行决策: 利率调整至 %.2f%%", ms.interestRate*100),
				TitleEn:      fmt.Sprintf("Central Bank: Interest Rate Adjusted to %.2f%%", ms.interestRate*100),
				Content:      policyToneZh,
				ContentEn:    output.PolicyTone,
				Reasoning:    reasoningZh,
				ReasoningEn:  output.Reasoning,
				Metrics:      string(metricsJSON),
				Metadata:     fmt.Sprintf(`{"risk_warning":"%s","risk_warning_en":"%s"}`, riskWarningZh, output.RiskWarning),
			}
			if err := ms.db.SaveAIDecision(decision); err != nil {
				log.Printf("Failed to save central bank decision to database: %v", err)
			}
		}()
	}
}

// broadcastGovernmentDecision 广播政府决策（翻译后发送中文，数据库存储中英文）
func (ms *MarketSimulator) broadcastGovernmentDecision(output *ai.GovernmentOutput) {
	// 立即翻译英文到中文
	reasoningZh := ms.translateText(output.Reasoning)
	
	// 广播中文版本给客户端
	message := map[string]interface{}{
		"type": "government_decision",
		"data": map[string]interface{}{
			"tax_change":       output.TaxChange,
			"regulation_level": output.RegulationLevel,
			"trade_tensions":   output.TradeTensions,
			"target_sector":    output.TargetSector,
			"reasoning":        reasoningZh,
			"timestamp":        ms.getGameTimeUnix(),
		},
	}
	
	if data, err := json.Marshal(message); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			log.Println("Broadcast channel full, skipping government decision")
		}
	}
	
	// 保存到数据库（同时存储中英文）
	if ms.db != nil {
		go func() {
			metricsJSON, _ := json.Marshal(map[string]interface{}{
				"tax_change":       output.TaxChange,
				"regulation_level": output.RegulationLevel,
				"trade_tensions":   output.TradeTensions,
				"target_sector":    output.TargetSector,
			})
			
			decision := database.AIDecision{
				Timestamp:    ms.getGameTimeValue(),
				GameTime:     ms.getGameTimeUnix(),
				DecisionType: "government",
				Symbol:       "",
				Title:        fmt.Sprintf("政府政策: %s行业调整", output.TargetSector),
				TitleEn:      fmt.Sprintf("Government Policy: %s Sector Adjustment", output.TargetSector),
				Content:      fmt.Sprintf("税率变化: %.2f%%, 监管水平: %.2f", output.TaxChange*100, output.RegulationLevel),
				ContentEn:    fmt.Sprintf("Tax Change: %.2f%%, Regulation Level: %.2f", output.TaxChange*100, output.RegulationLevel),
				Reasoning:    reasoningZh,
				ReasoningEn:  output.Reasoning,
				Metrics:      string(metricsJSON),
				Metadata:     "",
			}
			if err := ms.db.SaveAIDecision(decision); err != nil {
				log.Printf("Failed to save government decision to database: %v", err)
			}
		}()
	}
}

// broadcastSocialSentiment 广播社交情绪（翻译后发送中文，数据库存储中英文）
func (ms *MarketSimulator) broadcastSocialSentiment(output *ai.SocialOutput) {
	// 立即翻译英文到中文
	reasoningZh := ms.translateText(output.Reasoning)
	
	// 广播中文版本给客户端
	message := map[string]interface{}{
		"type": "social_sentiment",
		"data": map[string]interface{}{
			"hype_level":         output.HypeLevel,
			"fear_level":         output.FearLevel,
			"sentiment_shift":    output.SentimentShift,
			"rumor_probability":  output.RumorProbability,
			"trending_symbols":   output.TrendingSymbols,
			"reasoning":          reasoningZh,
			"timestamp":          ms.getGameTimeUnix(),
		},
	}
	
	if data, err := json.Marshal(message); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			log.Println("Broadcast channel full, skipping social sentiment")
		}
	}
	
	// 保存到数据库
	if ms.db != nil {
		go func() {
			metricsJSON, _ := json.Marshal(map[string]interface{}{
				"hype_level":        output.HypeLevel,
				"fear_level":        output.FearLevel,
				"sentiment_shift":   output.SentimentShift,
				"rumor_probability": output.RumorProbability,
				"trending_symbols":  output.TrendingSymbols,
			})
			
			decision := database.AIDecision{
				Timestamp:    ms.getGameTimeValue(),
				GameTime:     ms.getGameTimeUnix(),
				DecisionType: "social",
				Symbol:       "",
				Title:        "社交情绪分析",
				Content:      fmt.Sprintf("炒作指数: %.1f%%, 恐慌指数: %.1f%%", output.HypeLevel*100, output.FearLevel*100),
				Reasoning:    output.Reasoning,
				Metrics:      string(metricsJSON),
				Metadata:     "",
			}
			if err := ms.db.SaveAIDecision(decision); err != nil {
				log.Printf("Failed to save social sentiment to database: %v", err)
			}
		}()
	}
}

// initializeAIFunds 初始化AI基金
func (ms *MarketSimulator) initializeAIFunds() {
	log.Println("Initializing AI funds...")
	
	// 创建5个不同策略的AI基金
	fundConfigs := []struct {
		name          string
		strategyType  string
		riskTolerance float64
		capital       float64
	}{
		{"激进成长基金", "aggressive", 0.8, 1000000},
		{"稳健价值基金", "conservative", 0.3, 1000000},
		{"平衡配置基金", "balanced", 0.5, 1000000},
		{"科技创新基金", "aggressive", 0.7, 800000},
		{"防御型基金", "conservative", 0.2, 1200000},
	}
	
	ms.aiFunds = make([]*AIFund, 0, len(fundConfigs))
	
	for i, config := range fundConfigs {
		fund := &AIFund{
			ID:            fmt.Sprintf("FUND_%d", i+1),
			Name:          config.name,
			StrategyType:  config.strategyType,
			RiskTolerance: config.riskTolerance,
			Capital:       config.capital,
			Cash:          config.capital,
			Positions:     make(map[string]int),
			NetValue:      config.capital,
			Returns:       0,
			TradeCount:    0,
			LastUpdate:    time.Now(),
		}
		
		ms.aiFunds = append(ms.aiFunds, fund)
		log.Printf("Created AI fund: %s (%s, Risk: %.1f, Capital: $%.0f)",
			fund.Name, fund.StrategyType, fund.RiskTolerance, fund.Capital)
	}
}

// callAIFunds 调用AI基金进行交易决策（异步）
func (ms *MarketSimulator) callAIFunds() {
	if !ms.aiEnabled || len(ms.aiFunds) == 0 {
		return
	}
	
	ms.mu.RLock()
	
	// 构建市场状态
	companies := make([]map[string]interface{}, 0, len(ms.stocks))
	for _, stock := range ms.stocks {
		companies = append(companies, map[string]interface{}{
			"symbol":         stock.Symbol,
			"price":          stock.Price,
			"change_percent": stock.ChangePercent,
			"sector":         stock.Sector,
			"volume":         stock.Volume,
		})
	}
	
	marketState := map[string]interface{}{
		"trend":      ms.getMarketTrend(),
		"volatility": ms.baseVolatility,
	}
	
	ms.mu.RUnlock()
	
	// 为每个基金异步调用AI（不阻塞主循环）
	for _, fund := range ms.aiFunds {
		go ms.callSingleFund(fund, companies, marketState)
	}
}

// callSingleFund 为单个基金调用AI
func (ms *MarketSimulator) callSingleFund(fund *AIFund, companies []map[string]interface{}, marketState map[string]interface{}) {
	// 构建基金context
	context := map[string]interface{}{
		"fund_info": map[string]interface{}{
			"strategy_type":  fund.StrategyType,
			"risk_tolerance": fund.RiskTolerance,
			"capital":        fund.Capital,
		},
		"companies":    companies,
		"portfolio":    fund.Positions,
		"market_state": marketState,
	}
	
	// 调用AI
	output, err := ms.aiClient.CallFund(context)
	if err != nil {
		log.Printf("Fund %s AI call failed: %v", fund.Name, err)
		return
	}
	
	// 执行交易动作
	ms.executeFundActions(fund, output)
}

// executeFundActions 执行基金的交易动作
func (ms *MarketSimulator) executeFundActions(fund *AIFund, output *ai.FundOutput) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	if len(output.Actions) == 0 {
		return
	}
	
	log.Printf("Fund %s executing %d actions", fund.Name, len(output.Actions))
	
	for _, action := range output.Actions {
		stock, exists := ms.stocks[action.Symbol]
		if !exists {
			continue
		}
		
		switch action.Action {
		case "buy":
			ms.executeFundBuy(fund, stock, action.Quantity)
		case "sell":
			ms.executeFundSell(fund, stock, action.Quantity)
		}
		
		fund.TradeCount++
	}
	
	// 更新基金净值
	ms.updateFundNetValue(fund)
	
	// 广播基金交易
	ms.broadcastFundUpdate(fund)
}

// executeFundBuy 执行基金买入
func (ms *MarketSimulator) executeFundBuy(fund *AIFund, stock *Stock, quantity int) {
	cost := stock.Price * float64(quantity)
	
	// 检查现金是否足够
	if fund.Cash < cost {
		// 资金不足，按可用资金买入
		quantity = int(fund.Cash / stock.Price)
		if quantity == 0 {
			return
		}
		cost = stock.Price * float64(quantity)
	}
	
	// 扣除现金
	fund.Cash -= cost
	
	// 增加持仓
	fund.Positions[stock.Symbol] += quantity
	
	// 影响市场（增加买压）
	stock.BidVolume += int64(quantity * 2)
	stock.Volume += int64(quantity)
	
	log.Printf("Fund %s bought %d shares of %s at $%.2f", 
		fund.Name, quantity, stock.Symbol, stock.Price)
}

// executeFundSell 执行基金卖出
func (ms *MarketSimulator) executeFundSell(fund *AIFund, stock *Stock, quantity int) {
	currentPosition := fund.Positions[stock.Symbol]
	
	// 检查持仓是否足够
	if currentPosition < quantity {
		quantity = currentPosition
	}
	
	if quantity == 0 {
		return
	}
	
	// 增加现金
	revenue := stock.Price * float64(quantity)
	fund.Cash += revenue
	
	// 减少持仓
	fund.Positions[stock.Symbol] -= quantity
	if fund.Positions[stock.Symbol] == 0 {
		delete(fund.Positions, stock.Symbol)
	}
	
	// 影响市场（增加卖压）
	stock.AskVolume += int64(quantity * 2)
	stock.Volume += int64(quantity)
	
	log.Printf("Fund %s sold %d shares of %s at $%.2f", 
		fund.Name, quantity, stock.Symbol, stock.Price)
}

// updateFundNetValue 更新基金净值
func (ms *MarketSimulator) updateFundNetValue(fund *AIFund) {
	netValue := fund.Cash
	
	// 计算持仓市值
	for symbol, quantity := range fund.Positions {
		if stock, exists := ms.stocks[symbol]; exists {
			netValue += stock.Price * float64(quantity)
		}
	}
	
	fund.NetValue = netValue
	fund.Returns = (netValue - fund.Capital) / fund.Capital * 100
	fund.LastUpdate = time.Now()
}

// getMarketTrend 获取市场趋势
func (ms *MarketSimulator) getMarketTrend() string {
	avgChange := ms.calculateAvgPriceChange()
	
	if avgChange > 1.0 {
		return "bullish"
	} else if avgChange < -1.0 {
		return "bearish"
	}
	return "neutral"
}

// broadcastFundUpdate 广播基金更新
func (ms *MarketSimulator) broadcastFundUpdate(fund *AIFund) {
	message := map[string]interface{}{
		"type": "fund_update",
		"data": map[string]interface{}{
			"id":             fund.ID,
			"name":           fund.Name,
			"strategy_type":  fund.StrategyType,
			"net_value":      fund.NetValue,
			"returns":        fund.Returns,
			"cash":           fund.Cash,
			"positions":      fund.Positions,
			"trade_count":    fund.TradeCount,
			"timestamp":      ms.getGameTimeUnix(),
		},
	}
	
	if data, err := json.Marshal(message); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			// Channel full, skip
		}
	}
	
	// 保存到数据库
	if ms.db != nil {
		go func() {
			positionsJSON, _ := json.Marshal(fund.Positions)
			
			update := database.FundUpdate{
				Timestamp:    ms.getGameTimeValue(),
				GameTime:     ms.getGameTimeUnix(),
				FundID:       fund.ID,
				FundName:     fund.Name,
				StrategyType: fund.StrategyType,
				NetValue:     fund.NetValue,
				Returns:      fund.Returns,
				Cash:         fund.Cash,
				TradeCount:   int32(fund.TradeCount),
				Positions:    string(positionsJSON),
			}
			if err := ms.db.SaveFundUpdate(update); err != nil {
				log.Printf("Failed to save fund update to database: %v", err)
			}
		}()
	}
}

// broadcastFundRanking 广播基金排行榜
func (ms *MarketSimulator) broadcastFundRanking() {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	
	// 构建基金列表
	funds := make([]map[string]interface{}, 0, len(ms.aiFunds))
	for _, fund := range ms.aiFunds {
		funds = append(funds, map[string]interface{}{
			"id":            fund.ID,
			"name":          fund.Name,
			"strategy_type": fund.StrategyType,
			"net_value":     fund.NetValue,
			"returns":       fund.Returns,
			"trade_count":   fund.TradeCount,
		})
	}
	
	message := map[string]interface{}{
		"type": "fund_ranking",
		"data": funds,
	}
	
	if data, err := json.Marshal(message); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			// Channel full, skip
		}
	}
}

// GetAIFunds 获取所有AI基金
func (ms *MarketSimulator) GetAIFunds() []*AIFund {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	
	funds := make([]*AIFund, len(ms.aiFunds))
	copy(funds, ms.aiFunds)
	return funds
}

// checkCEOTriggers 检查是否需要触发CEO决策（条件触发 + 随机概率）
func (ms *MarketSimulator) checkCEOTriggers() {
	ms.mu.Lock()
	
	now := time.Now()
	minInterval := 3 * time.Minute // CEO决策最小间隔
	
	var triggered []*Stock
	
	for _, stock := range ms.stocks {
		// 冷却期检查：距离上次决策至少3分钟
		if !stock.LastCEOTime.IsZero() && now.Sub(stock.LastCEOTime) < minInterval {
			continue
		}
		
		score := 0.0
		
		// 条件1: 价格大幅偏离内在价值（>10%）
		if stock.IntrinsicValue > 0 {
			deviation := math.Abs(stock.Price-stock.IntrinsicValue) / stock.IntrinsicValue
			if deviation > 0.10 {
				score += deviation * 3.0 // 偏离越大，越可能触发
			}
		}
		
		// 条件2: 自上次CEO决策以来价格变化剧烈（>8%）
		if stock.LastCEOPrice > 0 {
			priceChange := math.Abs(stock.Price-stock.LastCEOPrice) / stock.LastCEOPrice
			if priceChange > 0.08 {
				score += priceChange * 2.0
			}
		}
		
		// 条件3: 情绪极端（|sentiment| > 15）
		sentiment := stock.GetEffectiveSentiment()
		if math.Abs(sentiment) > 15 {
			score += math.Abs(sentiment) / 30.0 * 0.5
		}
		
		// 条件4: 利润为负（公司亏损）
		if stock.Profit < 0 {
			score += 0.3
		}
		
		// 条件5: 负债率过高（>60%）
		if stock.DebtRatio > 0.6 {
			score += 0.2
		}
		
		// 条件6: 基础随机概率（每次检查约2%概率无条件触发）
		score += rand.Float64() * 0.04
		
		// 总分超过阈值则触发（阈值0.3，意味着需要至少一个显著条件或运气好）
		if score > 0.3 {
			log.Printf("🎯 CEO触发条件满足 %s: score=%.2f (价格偏离=%.1f%%, 情绪=%.1f, 利润=%.0f)",
				stock.Symbol, score,
				func() float64 {
					if stock.IntrinsicValue > 0 {
						return math.Abs(stock.Price-stock.IntrinsicValue) / stock.IntrinsicValue * 100
					}
					return 0
				}(),
				sentiment, stock.Profit)
			triggered = append(triggered, stock)
		}
	}
	
	ms.mu.Unlock()
	
	// 异步调用CEO AI（不持锁）
	for _, stock := range triggered {
		s := stock // capture
		go func() {
			ms.mu.Lock()
			s.LastCEOTime = time.Now()
			s.LastCEOPrice = s.Price
			// callCEOAI expects lock held, will unlock/lock internally for AI call
			ms.callCEOAI(s)
			ms.mu.Unlock()
		}()
	}
}


// callCEOAI 调用CEO AI
func (ms *MarketSimulator) callCEOAI(stock *Stock) {
	// 构建公司context
	context := map[string]interface{}{
		"company": map[string]interface{}{
			"name":               stock.Name,
			"symbol":             stock.Symbol,
			"revenue":            stock.Revenue,
			"profit":             stock.Profit,
			"cash":               stock.MarketCap * 0.1, // 简化：假设现金为市值的10%
			"debt":               stock.MarketCap * stock.DebtRatio,
			"price":              stock.Price,
			"shares_outstanding": stock.SharesOutstanding,
		},
		"market_state": map[string]interface{}{
			"sector_performance": ms.calculateAvgPriceChange(),
			"sentiment":          stock.GetEffectiveSentiment(),
		},
	}
	
	// 调用AI（需要临时释放锁）
	ms.mu.Unlock()
	output, err := ms.aiClient.CallCEO(context)
	ms.mu.Lock()
	
	if err != nil {
		log.Printf("⚠️ CEO AI call failed for %s: %v", stock.Symbol, err)
		// 超时或失败时，仍然广播一个声明（AI可以选择不做调整）
		output = &ai.CEOOutput{
			Buyback:         0,
			IssueShares:     0,
			DividendChange:  0,
			ProductAnnounce: "",
			Reasoning:       "Company maintains current strategy. Operations are stable and no immediate actions required.",
		}
		log.Printf("📢 CEO声明 (%s): %s", stock.Symbol, output.Reasoning)
	} else {
		log.Printf("CEO决策 (%s): 回购=%d, 增发=%d, 股息变化=%.2f%%",
			stock.Symbol, output.Buyback, output.IssueShares, output.DividendChange*100)
	}
	
	// 执行CEO决策（如果有的话）
	ms.executeCEODecisions(stock, output)
	
	// 广播CEO决策/声明
	ms.broadcastCEODecision(stock, output)
}

// executeCEODecisions 执行CEO决策
func (ms *MarketSimulator) executeCEODecisions(stock *Stock, output *ai.CEOOutput) {
	// 1. 股票回购
	if output.Buyback > 0 {
		ms.executeStockBuyback(stock, output.Buyback)
	}
	
	// 2. 股票增发
	if output.IssueShares > 0 {
		ms.executeStockIssuance(stock, output.IssueShares)
	}
	
	// 3. 股息政策调整
	if output.DividendChange != 0 {
		ms.adjustDividendPolicy(stock, output.DividendChange)
	}
	
	// 4. 产品发布公告
	if output.ProductAnnounce != "" {
		ms.announceProduct(stock, output.ProductAnnounce)
	}
}

// executeStockBuyback 执行股票回购
func (ms *MarketSimulator) executeStockBuyback(stock *Stock, shares int) {
	if shares <= 0 || stock.SharesOutstanding <= 0 {
		return
	}
	
	// 限制回购数量（最多10%）
	maxBuyback := int64(float64(stock.SharesOutstanding) * 0.1)
	if int64(shares) > maxBuyback {
		shares = int(maxBuyback)
	}
	
	// 减少流通股
	oldShares := stock.SharesOutstanding
	stock.SharesOutstanding -= int64(shares)
	
	if stock.SharesOutstanding <= 0 {
		stock.SharesOutstanding = oldShares // 回滚
		return
	}
	
	// 回购提升每股价值（正面影响，但适度）
	priceImpact := float64(shares) / float64(oldShares) * 0.5
	stock.BaseSentiment += priceImpact * 3 // 从10降到3
	if stock.BaseSentiment > 30 {
		stock.BaseSentiment = 30
	}
	
	log.Printf("%s: 回购 %d 股，流通股从 %d 减少到 %d",
		stock.Symbol, shares, oldShares, stock.SharesOutstanding)
}

// executeStockIssuance 执行股票增发
func (ms *MarketSimulator) executeStockIssuance(stock *Stock, shares int) {
	if shares <= 0 {
		return
	}
	
	// 限制增发数量（最多20%）
	maxIssuance := int64(float64(stock.SharesOutstanding) * 0.2)
	if int64(shares) > maxIssuance {
		shares = int(maxIssuance)
	}
	
	// 增加流通股
	oldShares := stock.SharesOutstanding
	stock.SharesOutstanding += int64(shares)
	
	// 增发稀释股东权益（负面影响）
	priceImpact := float64(shares) / float64(oldShares) * 0.5
	stock.BaseSentiment -= priceImpact * 5 // 增发的负面影响比回购的正面影响更大
	if stock.BaseSentiment < -30 {
		stock.BaseSentiment = -30
	}
	
	log.Printf("%s: 增发 %d 股，流通股从 %d 增加到 %d",
		stock.Symbol, shares, oldShares, stock.SharesOutstanding)
}

// adjustDividendPolicy 调整股息政策
func (ms *MarketSimulator) adjustDividendPolicy(stock *Stock, change float64) {
	// 调整股息率
	oldYield := stock.DividendYield
	stock.DividendYield *= (1 + change)
	
	// 限制股息率范围 [0, 0.1]
	if stock.DividendYield < 0 {
		stock.DividendYield = 0
	}
	if stock.DividendYield > 0.1 {
		stock.DividendYield = 0.1
	}
	
	// 股息政策影响情绪
	if change > 0 {
		// 提高股息 -> 正面
		stock.BaseSentiment += change * 5
	} else {
		// 降低股息 -> 负面
		stock.BaseSentiment += change * 5
	}
	
	// 限制情绪范围
	if stock.BaseSentiment > 30 {
		stock.BaseSentiment = 30
	}
	if stock.BaseSentiment < -30 {
		stock.BaseSentiment = -30
	}
	
	log.Printf("%s: 股息率从 %.2f%% 调整到 %.2f%%",
		stock.Symbol, oldYield*100, stock.DividendYield*100)
}

// announceProduct 产品发布公告
func (ms *MarketSimulator) announceProduct(stock *Stock, product string) {
	// 产品发布影响情绪（短期），但不直接改变增长率
	// 增长率由财报周期自然调整
	stock.BaseSentiment += 3 // 降低情绪提升（从5降到3）
	
	if stock.BaseSentiment > 30 {
		stock.BaseSentiment = 30
	}
	
	log.Printf("%s: 发布新产品 '%s'，情绪提升到 %.1f",
		stock.Symbol, product, stock.BaseSentiment)
}

// broadcastCEODecision 广播CEO决策（翻译后发送中文，数据库存储中英文）
func (ms *MarketSimulator) broadcastCEODecision(stock *Stock, output *ai.CEOOutput) {
	// 立即翻译英文到中文
	productAnnounceZh := ms.translateText(output.ProductAnnounce)
	reasoningZh := ms.translateText(output.Reasoning)
	
	// 广播中文版本给客户端
	message := map[string]interface{}{
		"type": "ceo_decision",
		"data": map[string]interface{}{
			"symbol":           stock.Symbol,
			"company_name":     stock.Name,
			"buyback":          output.Buyback,
			"issue_shares":     output.IssueShares,
			"dividend_change":  output.DividendChange,
			"product_announce": productAnnounceZh,
			"reasoning":        reasoningZh,
			"shares_outstanding": stock.SharesOutstanding,
			"dividend_yield":   stock.DividendYield,
			"timestamp":        ms.getGameTimeUnix(),
		},
	}
	
	if data, err := json.Marshal(message); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			log.Println("Broadcast channel full, skipping CEO decision")
		}
	}
	
	// 保存到数据库（同时存储中英文）
	if ms.db != nil {
		go func() {
			metricsJSON, _ := json.Marshal(map[string]interface{}{
				"buyback":          output.Buyback,
				"issue_shares":     output.IssueShares,
				"dividend_change":  output.DividendChange,
			})
			
			decision := database.AIDecision{
				Timestamp:    ms.getGameTimeValue(),
				GameTime:     ms.getGameTimeUnix(),
				DecisionType: "ceo",
				Symbol:       stock.Symbol,
				Title:        fmt.Sprintf("%s CEO决策", stock.Name),
				TitleEn:      fmt.Sprintf("%s CEO Decision", stock.Name),
				Content:      productAnnounceZh,
				ContentEn:    output.ProductAnnounce,
				Reasoning:    reasoningZh,
				ReasoningEn:  output.Reasoning,
				Metrics:      string(metricsJSON),
				Metadata:     "",
			}
			if err := ms.db.SaveAIDecision(decision); err != nil {
				log.Printf("Failed to save CEO decision to database: %v", err)
			}
		}()
	}
}

// loadHistoricalKLines 从数据库加载历史K线数据（最近12小时）
func (ms *MarketSimulator) loadHistoricalKLines() error {
	if ms.db == nil {
		return fmt.Errorf("database not initialized")
	}
	
	log.Println("📊 Loading recent K-line data (last 12 hours) from database...")
	
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	loadedCount := 0
	for symbol, stock := range ms.stocks {
		// 加载最近12小时的K线数据
		klines, err := ms.db.GetRecentKLines(symbol, 12)
		if err != nil {
			log.Printf("⚠️ Failed to load recent klines for %s: %v", symbol, err)
			continue
		}
		
		if len(klines) > 0 {
			// 转换数据库格式到内存格式
			stock.kLineHistory = make([]*KLineData, 0, len(klines))
			for _, dbKLine := range klines {
				stock.kLineHistory = append(stock.kLineHistory, &KLineData{
					Time:   dbKLine.Timestamp,
					Open:   dbKLine.Open,
					High:   dbKLine.High,
					Low:    dbKLine.Low,
					Close:  dbKLine.Close,
					Volume: dbKLine.Volume,
				})
			}
			
			// 重要：使用最后一根K线的收盘价作为当前价格
			// 但要检查价格是否合理（不能偏离内在价值太远）
			lastKLine := klines[len(klines)-1]
			if lastKLine.Close > 0 && !math.IsNaN(lastKLine.Close) {
				// 安全检查：如果价格偏离内在价值超过200%，重置为内在价值
				if stock.IntrinsicValue > 0 {
					ratio := lastKLine.Close / stock.IntrinsicValue
					if ratio > 3.0 || ratio < 0.2 {
						log.Printf("  ⚠️ %s: DB price $%.2f is too far from intrinsic $%.2f (ratio=%.2f), resetting to intrinsic value",
							symbol, lastKLine.Close, stock.IntrinsicValue, ratio)
						stock.Price = stock.IntrinsicValue
						stock.FairPrice = stock.IntrinsicValue
						stock.BasePrice = stock.IntrinsicValue
						stock.OpenPrice = stock.IntrinsicValue
					} else {
						stock.Price = lastKLine.Close
						stock.FairPrice = lastKLine.Close
					}
				} else {
					stock.Price = lastKLine.Close
					stock.FairPrice = lastKLine.Close
				}
				
				if stock.BasePrice > 0 {
					stock.Change = stock.Price - stock.BasePrice
					stock.ChangePercent = (stock.Change / stock.BasePrice) * 100.0
				}
				log.Printf("  ✓ Loaded %d K-lines (12h) for %s, current price: $%.2f (%.2f%%)", 
					len(klines), symbol, stock.Price, stock.ChangePercent)
			} else {
				log.Printf("  ⚠️ Loaded %d K-lines for %s but last close price is invalid (%.2f)", len(klines), symbol, lastKLine.Close)
			}
			
			loadedCount += len(klines)
		}
	}
	
	log.Printf("✅ Loaded %d K-lines from database", loadedCount)
	return nil
}

// savePriceUpdate 保存价格更新到数据库
func (ms *MarketSimulator) savePriceUpdate(stock *Stock, eventType, eventDetail string) {
	if ms.db == nil {
		return
	}
	
	go func() {
		update := database.PriceUpdate{
			Timestamp:   ms.getGameTimeValue(),
			GameTime:    ms.getGameTimeUnix(),
			Symbol:      stock.Symbol,
			Price:       stock.Price,
			Change:      stock.Change,
			Volume:      stock.Volume,
			MarketCap:   stock.MarketCap,
			Sentiment:   stock.GetEffectiveSentiment(),
			EventType:   eventType,
			EventDetail: eventDetail,
		}
		
		if err := ms.db.SavePriceUpdate(update); err != nil {
			log.Printf("⚠️ Failed to save price update: %v", err)
		}
	}()
}

// Close 关闭市场模拟器和数据库连接
func (ms *MarketSimulator) Close() error {
	ms.running = false
	if ms.db != nil {
		return ms.db.Close()
	}
	return nil
}

// GetHistoryMessages 从数据库获取历史消息
func (ms *MarketSimulator) GetHistoryMessages(limit int, language string) ([]map[string]interface{}, error) {
	if ms.db == nil {
		return []map[string]interface{}{}, nil
	}
	
	messages, err := ms.db.GetAllMessages(limit, language)
	if err != nil {
		return nil, err
	}
	
	return messages, nil
}

// ========== IPO系统：AI动态创建新公司 ==========

// checkIPO 检查是否应该IPO新公司
func (ms *MarketSimulator) checkIPO() {
	ms.mu.RLock()
	activeCount := 0
	for _, stock := range ms.stocks {
		if !stock.IsBankrupt {
			activeCount++
		}
	}
	ms.mu.RUnlock()
	
	// 已达到最大公司数量
	if activeCount >= ms.maxCompanies {
		log.Printf("IPO check: Already at max companies (%d/%d)", activeCount, ms.maxCompanies)
		return
	}
	
	// IPO冷却期：至少10分钟（现实时间）间隔
	minIPOInterval := 10 * time.Minute
	if !ms.lastIPOTime.IsZero() && time.Since(ms.lastIPOTime) < minIPOInterval {
		return
	}
	
	// 随机概率：每次DayCycle约20%概率触发IPO检查
	if rand.Float64() > 0.20 {
		return
	}
	
	log.Printf("🏢 IPO检查触发：当前 %d 家公司，最大 %d 家", activeCount, ms.maxCompanies)
	
	// 收集现有公司信息
	ms.mu.RLock()
	existingCompanies := make([]map[string]interface{}, 0, len(ms.stocks))
	existingSectors := make(map[string]bool)
	existingSymbols := make(map[string]bool)
	
	for _, stock := range ms.stocks {
		existingCompanies = append(existingCompanies, map[string]interface{}{
			"symbol": stock.Symbol,
			"name":   stock.Name,
			"sector": stock.Sector,
			"price":  stock.Price,
		})
		existingSectors[stock.Sector] = true
		existingSymbols[stock.Symbol] = true
	}
	
	sectorList := make([]string, 0, len(existingSectors))
	for sector := range existingSectors {
		sectorList = append(sectorList, sector)
	}
	ms.mu.RUnlock()
	
	// 调用AI生成新公司
	context := map[string]interface{}{
		"existing_companies": existingCompanies,
		"existing_sectors":   sectorList,
		"macro_state": map[string]interface{}{
			"interest_rate": ms.interestRate,
			"gdp_growth":    ms.gdpGrowth,
		},
	}
	
	output, err := ms.aiClient.CallIPO(context)
	if err != nil {
		log.Printf("⚠️ IPO AI call failed: %v", err)
		return
	}
	
	// 验证symbol不重复
	if existingSymbols[output.Symbol] {
		log.Printf("⚠️ IPO rejected: symbol %s already exists", output.Symbol)
		return
	}
	
	// 创建新股票
	ms.mu.Lock()
	
	newStock := &Stock{
		Symbol:            output.Symbol,
		Name:              output.Name,
		Sector:            output.Sector,
		Description:       output.Description,
		Price:             output.IPOPrice,
		OpenPrice:         output.IPOPrice,
		BasePrice:         output.IPOPrice,
		Volume:            0,
		MarketCap:         output.MarketCap,
		IntrinsicValue:    output.IPOPrice,
		FairPrice:         output.IPOPrice,
		BaseSentiment:     5, // IPO初始正面情绪
		BaseVolatility:    0.03, // IPO初期波动较大
		BidVolume:         300000,
		AskVolume:         300000,
		Revenue:           output.Revenue,
		Profit:            output.Profit,
		GrowthRate:        output.GrowthRate,
		DebtRatio:         output.DebtRatio,
		ExpectedEPS:       output.Profit / float64(output.SharesOutstanding+1),
		SharesOutstanding: output.SharesOutstanding,
		DividendYield:     0,
		LastDividend:      0,
		LastCEOPrice:      output.IPOPrice,
		IPOTime:           ms.getGameTimeUnix(),
		kLinePriceBuffer:  make([]float64, 0, 10),
		kLineStartTime:    ms.getGameTimeUnix(),
		kLineHistory:      make([]*KLineData, 0, 200),
	}
	
	ms.stocks[output.Symbol] = newStock
	ms.lastIPOTime = time.Now()
	
	log.Printf("🎉 新公司IPO成功: %s (%s) - %s, 价格: $%.2f, 行业: %s",
		output.Symbol, output.Name, output.Description, output.IPOPrice, output.Sector)
	
	ms.mu.Unlock()
	
	// 同步到AI服务
	if ms.aiEnabled {
		companyData := ai.CompanyData{
			Symbol:         output.Symbol,
			Name:           output.Name,
			Sector:         output.Sector,
			IntrinsicValue: output.IPOPrice,
			Revenue:        output.Revenue,
			Profit:         output.Profit,
			Debt:           output.MarketCap * output.DebtRatio,
			Cash:           output.MarketCap * 0.1,
			Assets:         output.MarketCap * 0.5,
		}
		if err := ms.aiClient.CreateCompany(companyData); err != nil {
			log.Printf("⚠️ Failed to sync IPO company to AI: %v", err)
		}
	}
	
	// 广播IPO事件
	ms.broadcastIPOEvent(newStock, output.Reasoning)
}

// broadcastIPOEvent 广播IPO事件
func (ms *MarketSimulator) broadcastIPOEvent(stock *Stock, reasoning string) {
	reasoningZh := ms.translateText(reasoning)
	descZh := ms.translateText(stock.Description)
	
	message := map[string]interface{}{
		"type": "corporate_action",
		"data": map[string]interface{}{
			"action_type":  "ipo",
			"symbol":       stock.Symbol,
			"company_name": stock.Name,
			"sector":       stock.Sector,
			"description":  descZh,
			"ipo_price":    stock.Price,
			"market_cap":   stock.MarketCap,
			"reasoning":    reasoningZh,
			"timestamp":    ms.getGameTimeUnix(),
		},
	}
	
	if data, err := json.Marshal(message); err == nil {
		select {
		case ms.broadcast <- data:
		default:
			log.Println("Broadcast channel full, skipping IPO event")
		}
	}
	
	// 同时作为新闻广播
	title := fmt.Sprintf("新股上市: %s (%s) 以 $%.2f 价格IPO", stock.Name, stock.Symbol, stock.Price)
	desc := fmt.Sprintf("%s行业新公司上市。%s", stock.Sector, descZh)
	ms.broadcastNewsEvent(title, desc, stock.Sector, 5, []string{stock.Symbol}, 120)
}

// ========== 公司行为系统：收购、控股、破产 ==========

// checkCorporateActions 检查公司行为
func (ms *MarketSimulator) checkCorporateActions() {
	ms.mu.RLock()
	
	// 收集公司信息
	companies := make([]map[string]interface{}, 0, len(ms.stocks))
	for _, stock := range ms.stocks {
		if stock.IsBankrupt {
			continue
		}
		companies = append(companies, map[string]interface{}{
			"symbol":      stock.Symbol,
			"name":        stock.Name,
			"sector":      stock.Sector,
			"price":       stock.Price,
			"revenue":     stock.Revenue,
			"profit":      stock.Profit,
			"debt_ratio":  stock.DebtRatio,
			"growth_rate": stock.GrowthRate,
			"market_cap":  stock.MarketCap,
		})
	}
	
	ms.mu.RUnlock()
	
	// 至少需要4家公司才检查公司行为
	if len(companies) < 4 {
		return
	}
	
	// 冷却期：至少5分钟
	minInterval := 5 * time.Minute
	if !ms.lastCorpActionTime.IsZero() && time.Since(ms.lastCorpActionTime) < minInterval {
		return
	}
	
	context := map[string]interface{}{
		"companies": companies,
		"macro_state": map[string]interface{}{
			"interest_rate": ms.interestRate,
			"gdp_growth":    ms.gdpGrowth,
		},
	}
	
	output, err := ms.aiClient.CallCorporateAction(context)
	if err != nil {
		log.Printf("⚠️ Corporate action AI call failed: %v", err)
		return
	}
	
	ms.lastCorpActionTime = time.Now()
	
	if output.ActionType == "none" || output.ActionType == "" {
		log.Printf("Corporate action check: No action needed")
		return
	}
	
	switch output.ActionType {
	case "acquisition":
		ms.executeAcquisition(output)
	case "subsidiary":
		ms.executeSubsidiary(output)
	case "bankruptcy":
		ms.executeBankruptcy(output)
	default:
		log.Printf("Unknown corporate action type: %s", output.ActionType)
	}
}

// executeAcquisition 执行收购
func (ms *MarketSimulator) executeAcquisition(output *ai.CorporateActionOutput) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	acquirer, aExists := ms.stocks[output.AcquirerSymbol]
	target, tExists := ms.stocks[output.TargetSymbol]
	
	if !aExists || !tExists {
		log.Printf("⚠️ Acquisition failed: company not found (acquirer=%s, target=%s)", output.AcquirerSymbol, output.TargetSymbol)
		return
	}
	
	if acquirer.IsBankrupt || target.IsBankrupt {
		return
	}
	
	// 收购溢价
	premium := output.Premium
	if premium < 0.1 {
		premium = 0.1
	}
	
	// 目标公司价格跳涨（收购溢价）
	oldTargetPrice := target.Price
	target.Price *= (1 + premium)
	target.FairPrice = target.Price
	target.BaseSentiment = 20 // 被收购利好
	
	// 收购方价格小幅下跌（支付溢价）
	acquirer.Price *= 0.97
	acquirer.FairPrice = acquirer.Price
	acquirer.BaseSentiment -= 3
	
	// 合并财务数据到收购方
	acquirer.Revenue += target.Revenue
	acquirer.Profit += target.Profit
	acquirer.MarketCap += target.MarketCap
	
	// 标记目标公司为被收购（将在后续被移除）
	target.IsBankrupt = true // 复用字段，被收购的公司也从市场移除
	target.ParentCompany = acquirer.Symbol
	
	log.Printf("🤝 收购完成: %s 收购 %s，溢价 %.0f%%，目标价格 $%.2f -> $%.2f",
		acquirer.Symbol, target.Symbol, premium*100, oldTargetPrice, target.Price)
	
	// 广播收购事件
	ms.broadcastCorporateAction("acquisition", acquirer, target, output.Reasoning, premium)
}

// executeSubsidiary 执行控股（成为子公司）
func (ms *MarketSimulator) executeSubsidiary(output *ai.CorporateActionOutput) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	acquirer, aExists := ms.stocks[output.AcquirerSymbol]
	target, tExists := ms.stocks[output.TargetSymbol]
	
	if !aExists || !tExists {
		log.Printf("⚠️ Subsidiary failed: company not found")
		return
	}
	
	if acquirer.IsBankrupt || target.IsBankrupt {
		return
	}
	
	stake := output.StakePercent
	if stake < 0.2 {
		stake = 0.3
	}
	if stake > 0.49 {
		stake = 0.49
	}
	
	// 目标公司成为子公司
	target.ParentCompany = acquirer.Symbol
	ms.subsidiaries[target.Symbol] = acquirer.Symbol
	
	// 目标公司价格小幅上涨
	target.Price *= (1 + stake*0.1)
	target.FairPrice = target.Price
	target.BaseSentiment += 5
	
	// 收购方价格微调
	acquirer.BaseSentiment += 2
	
	log.Printf("📊 控股完成: %s 持有 %s %.0f%% 股份",
		acquirer.Symbol, target.Symbol, stake*100)
	
	// 广播控股事件
	ms.broadcastCorporateAction("subsidiary", acquirer, target, output.Reasoning, stake)
}

// executeBankruptcy 执行破产
func (ms *MarketSimulator) executeBankruptcy(output *ai.CorporateActionOutput) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	
	target, exists := ms.stocks[output.TargetSymbol]
	if !exists || target.IsBankrupt {
		return
	}
	
	// 严格检查：只有真正财务困难的公司才能破产
	if target.Profit >= 0 || target.DebtRatio < 0.6 {
		log.Printf("⚠️ Bankruptcy rejected for %s: profit=%.0f, debtRatio=%.2f (not distressed enough)",
			target.Symbol, target.Profit, target.DebtRatio)
		return
	}
	
	// 标记破产
	target.IsBankrupt = true
	ms.bankruptCompanies[target.Symbol] = true
	
	// 价格暴跌
	target.Price *= 0.1 // 跌到10%
	target.FairPrice = target.Price
	target.BaseSentiment = -30
	target.BaseVolatility = 0.001 // 几乎不再波动
	
	log.Printf("💀 公司破产: %s (%s)，最终价格 $%.2f",
		target.Symbol, target.Name, target.Price)
	
	// 广播破产事件
	ms.broadcastCorporateAction("bankruptcy", nil, target, output.Reasoning, 0)
}

// broadcastCorporateAction 广播公司行为事件
func (ms *MarketSimulator) broadcastCorporateAction(actionType string, acquirer *Stock, target *Stock, reasoning string, value float64) {
	reasoningZh := ms.translateText(reasoning)
	
	data := map[string]interface{}{
		"action_type": actionType,
		"reasoning":   reasoningZh,
		"timestamp":   ms.getGameTimeUnix(),
	}
	
	var newsTitle, newsDesc string
	var affectedSymbols []string
	
	switch actionType {
	case "acquisition":
		data["acquirer_symbol"] = acquirer.Symbol
		data["acquirer_name"] = acquirer.Name
		data["target_symbol"] = target.Symbol
		data["target_name"] = target.Name
		data["premium"] = value
		affectedSymbols = []string{acquirer.Symbol, target.Symbol}
		newsTitle = fmt.Sprintf("重大收购: %s 宣布收购 %s，溢价 %.0f%%", acquirer.Name, target.Name, value*100)
		newsDesc = reasoningZh
		
	case "subsidiary":
		data["acquirer_symbol"] = acquirer.Symbol
		data["acquirer_name"] = acquirer.Name
		data["target_symbol"] = target.Symbol
		data["target_name"] = target.Name
		data["stake_percent"] = value
		affectedSymbols = []string{acquirer.Symbol, target.Symbol}
		newsTitle = fmt.Sprintf("战略投资: %s 取得 %s %.0f%% 控股权", acquirer.Name, target.Name, value*100)
		newsDesc = reasoningZh
		
	case "bankruptcy":
		data["target_symbol"] = target.Symbol
		data["target_name"] = target.Name
		affectedSymbols = []string{target.Symbol}
		newsTitle = fmt.Sprintf("公司破产: %s 宣布破产清算", target.Name)
		newsDesc = reasoningZh
	}
	
	message := map[string]interface{}{
		"type": "corporate_action",
		"data": data,
	}
	
	if jsonData, err := json.Marshal(message); err == nil {
		select {
		case ms.broadcast <- jsonData:
		default:
			log.Println("Broadcast channel full, skipping corporate action")
		}
	}
	
	// 同时作为新闻广播
	sentiment := 0.0
	switch actionType {
	case "acquisition":
		sentiment = 10
	case "subsidiary":
		sentiment = 5
	case "bankruptcy":
		sentiment = -20
	}
	ms.broadcastNewsEvent(newsTitle, newsDesc, "", sentiment, affectedSymbols, 180)
}
