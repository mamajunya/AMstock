package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/ClickHouse/clickhouse-go/v2"
)

type ClickHouseDB struct {
	db *sql.DB
}

// PriceUpdate 价格更新记录
type PriceUpdate struct {
	Timestamp   time.Time
	GameTime    int64
	Symbol      string
	Price       float64
	Change      float64
	Volume      int64
	MarketCap   float64
	Sentiment   float64
	EventType   string
	EventDetail string
}

// KLineData K线数据
type KLineData struct {
	Timestamp int64
	Symbol    string
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    int64
}

// NewsEvent 新闻事件
type NewsEvent struct {
	Timestamp       time.Time
	GameTime        int64
	EventType       string   // 'news', 'central_bank', 'government', 'social', 'analyst', 'ceo'
	Title           string
	TitleEn         string   // 英文原文
	Description     string
	DescriptionEn   string   // 英文原文
	Sector          string
	Sentiment       float64
	AffectedSymbols []string
	Metadata        string // JSON格式的额外数据
}

// NewClickHouseDB 创建 ClickHouse 连接
func NewClickHouseDB(url string) (*ClickHouseDB, error) {
	// 使用 TCP 协议连接 ClickHouse
	// 格式: clickhouse://username:password@host:port/database
	dsn := "clickhouse://amstock:amstock123@clickhouse:9000/amstock"
	
	db, err := sql.Open("clickhouse", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ClickHouse: %w", err)
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping ClickHouse: %w", err)
	}

	chDB := &ClickHouseDB{db: db}
	
	// 初始化表结构
	if err := chDB.InitTables(); err != nil {
		return nil, fmt.Errorf("failed to init tables: %w", err)
	}

	log.Println("✅ ClickHouse connected and tables initialized")
	return chDB, nil
}

// InitTables 初始化数据库表
func (ch *ClickHouseDB) InitTables() error {
	ctx := context.Background()

	// 创建价格更新表（永久保留，不设置TTL）
	priceUpdateTable := `
	CREATE TABLE IF NOT EXISTS price_updates (
		timestamp DateTime64(3),
		game_time Int64,
		symbol String,
		price Float64,
		change Float64,
		volume Int64,
		market_cap Float64,
		sentiment Float64,
		event_type String,
		event_detail String
	) ENGINE = MergeTree()
	ORDER BY (symbol, timestamp)
	PARTITION BY toYYYYMM(timestamp)
	`

	if _, err := ch.db.ExecContext(ctx, priceUpdateTable); err != nil {
		return fmt.Errorf("failed to create price_updates table: %w", err)
	}

	// 创建K线数据表（永久保留，不设置TTL）
	klineTable := `
	CREATE TABLE IF NOT EXISTS kline_data (
		timestamp Int64,
		symbol String,
		open Float64,
		high Float64,
		low Float64,
		close Float64,
		volume Int64
	) ENGINE = MergeTree()
	ORDER BY (symbol, timestamp)
	PARTITION BY toYYYYMM(toDateTime(timestamp))
	`

	if _, err := ch.db.ExecContext(ctx, klineTable); err != nil {
		return fmt.Errorf("failed to create kline_data table: %w", err)
	}

	// 创建新闻事件表（永久保留，包含中英文）
	newsTable := `
	CREATE TABLE IF NOT EXISTS news_events (
		timestamp DateTime64(3),
		game_time Int64,
		event_type String,
		title String,
		title_en String,
		description String,
		description_en String,
		sector String,
		sentiment Float64,
		affected_symbols Array(String),
		metadata String
	) ENGINE = MergeTree()
	ORDER BY (timestamp, event_type)
	PARTITION BY toYYYYMM(timestamp)
	`

	if _, err := ch.db.ExecContext(ctx, newsTable); err != nil {
		return fmt.Errorf("failed to create news_events table: %w", err)
	}

	// 创建AI决策表（央行、政府、分析师、CEO等，包含中英文）
	aiDecisionsTable := `
	CREATE TABLE IF NOT EXISTS ai_decisions (
		timestamp DateTime64(3),
		game_time Int64,
		decision_type String,
		symbol String,
		title String,
		title_en String,
		content String,
		content_en String,
		reasoning String,
		reasoning_en String,
		metrics String,
		metadata String
	) ENGINE = MergeTree()
	ORDER BY (timestamp, decision_type)
	PARTITION BY toYYYYMM(timestamp)
	`

	if _, err := ch.db.ExecContext(ctx, aiDecisionsTable); err != nil {
		return fmt.Errorf("failed to create ai_decisions table: %w", err)
	}

	// 创建基金更新表
	fundUpdatesTable := `
	CREATE TABLE IF NOT EXISTS fund_updates (
		timestamp DateTime64(3),
		game_time Int64,
		fund_id String,
		fund_name String,
		strategy_type String,
		net_value Float64,
		returns Float64,
		cash Float64,
		trade_count Int32,
		positions String
	) ENGINE = MergeTree()
	ORDER BY (timestamp, fund_id)
	PARTITION BY toYYYYMM(timestamp)
	`

	if _, err := ch.db.ExecContext(ctx, fundUpdatesTable); err != nil {
		return fmt.Errorf("failed to create fund_updates table: %w", err)
	}

	log.Println("✅ Database tables created/verified")
	return nil
}

// SavePriceUpdate 保存价格更新
func (ch *ClickHouseDB) SavePriceUpdate(update PriceUpdate) error {
	ctx := context.Background()
	
	query := `
		INSERT INTO price_updates (
			timestamp, game_time, symbol, price, change, 
			volume, market_cap, sentiment, event_type, event_detail
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := ch.db.ExecContext(ctx, query,
		update.Timestamp,
		update.GameTime,
		update.Symbol,
		update.Price,
		update.Change,
		update.Volume,
		update.MarketCap,
		update.Sentiment,
		update.EventType,
		update.EventDetail,
	)

	if err != nil {
		return fmt.Errorf("failed to save price update: %w", err)
	}

	return nil
}

// SaveKLine 保存K线数据
func (ch *ClickHouseDB) SaveKLine(kline KLineData) error {
	ctx := context.Background()
	
	query := `
		INSERT INTO kline_data (timestamp, symbol, open, high, low, close, volume)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := ch.db.ExecContext(ctx, query,
		kline.Timestamp,
		kline.Symbol,
		kline.Open,
		kline.High,
		kline.Low,
		kline.Close,
		kline.Volume,
	)

	if err != nil {
		return fmt.Errorf("failed to save kline: %w", err)
	}

	return nil
}

// GetPriceHistory 获取价格历史
func (ch *ClickHouseDB) GetPriceHistory(symbol string, limit int) ([]PriceUpdate, error) {
	ctx := context.Background()
	
	query := `
		SELECT timestamp, game_time, symbol, price, change, 
		       volume, market_cap, sentiment, event_type, event_detail
		FROM price_updates
		WHERE symbol = ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := ch.db.QueryContext(ctx, query, symbol, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query price history: %w", err)
	}
	defer rows.Close()

	var updates []PriceUpdate
	for rows.Next() {
		var u PriceUpdate
		err := rows.Scan(
			&u.Timestamp, &u.GameTime, &u.Symbol, &u.Price, &u.Change,
			&u.Volume, &u.MarketCap, &u.Sentiment, &u.EventType, &u.EventDetail,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		updates = append(updates, u)
	}

	return updates, nil
}

// GetKLineHistory 获取K线历史
func (ch *ClickHouseDB) GetKLineHistory(symbol string, limit int) ([]KLineData, error) {
	ctx := context.Background()
	
	query := `
		SELECT timestamp, symbol, open, high, low, close, volume
		FROM kline_data
		WHERE symbol = ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := ch.db.QueryContext(ctx, query, symbol, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query kline history: %w", err)
	}
	defer rows.Close()

	var klines []KLineData
	for rows.Next() {
		var k KLineData
		err := rows.Scan(&k.Timestamp, &k.Symbol, &k.Open, &k.High, &k.Low, &k.Close, &k.Volume)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		klines = append(klines, k)
	}

	// 反转顺序（从旧到新）
	for i, j := 0, len(klines)-1; i < j; i, j = i+1, j-1 {
		klines[i], klines[j] = klines[j], klines[i]
	}

	return klines, nil
}

// GetAllKLineHistory 获取所有股票的K线历史
func (ch *ClickHouseDB) GetAllKLineHistory(limit int) (map[string][]KLineData, error) {
	ctx := context.Background()
	
	// 先获取所有symbol
	symbolQuery := `SELECT DISTINCT symbol FROM kline_data`
	symbolRows, err := ch.db.QueryContext(ctx, symbolQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to query symbols: %w", err)
	}
	defer symbolRows.Close()

	var symbols []string
	for symbolRows.Next() {
		var symbol string
		if err := symbolRows.Scan(&symbol); err != nil {
			return nil, fmt.Errorf("failed to scan symbol: %w", err)
		}
		symbols = append(symbols, symbol)
	}

	// 为每个symbol获取K线数据
	result := make(map[string][]KLineData)
	for _, symbol := range symbols {
		klines, err := ch.GetKLineHistory(symbol, limit)
		if err != nil {
			log.Printf("⚠️ Failed to get kline history for %s: %v", symbol, err)
			continue
		}
		result[symbol] = klines
	}

	return result, nil
}

// GetKLinesByTimeRange 按时间范围获取K线数据
func (ch *ClickHouseDB) GetKLinesByTimeRange(symbol string, startTime, endTime int64, limit int) ([]KLineData, error) {
	ctx := context.Background()
	
	query := `
		SELECT timestamp, symbol, open, high, low, close, volume
		FROM kline_data
		WHERE symbol = ? AND timestamp >= ? AND timestamp <= ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := ch.db.QueryContext(ctx, query, symbol, startTime, endTime, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query kline by time range: %w", err)
	}
	defer rows.Close()

	var klines []KLineData
	for rows.Next() {
		var k KLineData
		err := rows.Scan(&k.Timestamp, &k.Symbol, &k.Open, &k.High, &k.Low, &k.Close, &k.Volume)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		klines = append(klines, k)
	}

	// 反转顺序（从旧到新）
	for i, j := 0, len(klines)-1; i < j; i, j = i+1, j-1 {
		klines[i], klines[j] = klines[j], klines[i]
	}

	return klines, nil
}

// GetRecentKLines 获取最近N小时的K线数据
func (ch *ClickHouseDB) GetRecentKLines(symbol string, hours int) ([]KLineData, error) {
	ctx := context.Background()
	
	// 计算时间范围（使用游戏时间）
	endTime := time.Now().Unix()
	startTime := endTime - int64(hours*3600)
	
	query := `
		SELECT timestamp, symbol, open, high, low, close, volume
		FROM kline_data
		WHERE symbol = ? AND timestamp >= ?
		ORDER BY timestamp ASC
	`

	rows, err := ch.db.QueryContext(ctx, query, symbol, startTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent klines: %w", err)
	}
	defer rows.Close()

	var klines []KLineData
	for rows.Next() {
		var k KLineData
		err := rows.Scan(&k.Timestamp, &k.Symbol, &k.Open, &k.High, &k.Low, &k.Close, &k.Volume)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		klines = append(klines, k)
	}

	return klines, nil
}

// Close 关闭数据库连接
func (ch *ClickHouseDB) Close() error {
	return ch.db.Close()
}

// SaveNewsEvent 保存新闻事件（包含中英文）
func (ch *ClickHouseDB) SaveNewsEvent(event NewsEvent) error {
	ctx := context.Background()
	
	query := `
		INSERT INTO news_events (
			timestamp, game_time, event_type, title, title_en, description, description_en,
			sector, sentiment, affected_symbols, metadata
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := ch.db.ExecContext(ctx, query,
		event.Timestamp,
		event.GameTime,
		event.EventType,
		event.Title,
		event.TitleEn,
		event.Description,
		event.DescriptionEn,
		event.Sector,
		event.Sentiment,
		event.AffectedSymbols,
		event.Metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to save news event: %w", err)
	}

	return nil
}

// GetRecentNews 获取最近的新闻事件
func (ch *ClickHouseDB) GetRecentNews(limit int) ([]NewsEvent, error) {
	ctx := context.Background()
	
	query := `
		SELECT timestamp, game_time, event_type, title, description,
		       sector, sentiment, affected_symbols, metadata
		FROM news_events
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := ch.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query news events: %w", err)
	}
	defer rows.Close()

	var events []NewsEvent
	for rows.Next() {
		var e NewsEvent
		err := rows.Scan(
			&e.Timestamp, &e.GameTime, &e.EventType, &e.Title, &e.Description,
			&e.Sector, &e.Sentiment, &e.AffectedSymbols, &e.Metadata,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		events = append(events, e)
	}

	return events, nil
}

// GetNewsByType 按类型获取新闻事件
func (ch *ClickHouseDB) GetNewsByType(eventType string, limit int) ([]NewsEvent, error) {
	ctx := context.Background()
	
	query := `
		SELECT timestamp, game_time, event_type, title, description,
		       sector, sentiment, affected_symbols, metadata
		FROM news_events
		WHERE event_type = ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := ch.db.QueryContext(ctx, query, eventType, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query news events by type: %w", err)
	}
	defer rows.Close()

	var events []NewsEvent
	for rows.Next() {
		var e NewsEvent
		err := rows.Scan(
			&e.Timestamp, &e.GameTime, &e.EventType, &e.Title, &e.Description,
			&e.Sector, &e.Sentiment, &e.AffectedSymbols, &e.Metadata,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		events = append(events, e)
	}

	return events, nil
}

// AIDecision AI决策记录
type AIDecision struct {
	Timestamp    time.Time
	GameTime     int64
	DecisionType string // 'central_bank', 'government', 'analyst', 'social', 'ceo'
	Symbol       string
	Title        string
	TitleEn      string // 英文原文
	Content      string
	ContentEn    string // 英文原文
	Reasoning    string
	ReasoningEn  string // 英文原文
	Metrics      string // JSON格式的指标数据
	Metadata     string // JSON格式的额外数据
}

// FundUpdate 基金更新记录
type FundUpdate struct {
	Timestamp    time.Time
	GameTime     int64
	FundID       string
	FundName     string
	StrategyType string
	NetValue     float64
	Returns      float64
	Cash         float64
	TradeCount   int32
	Positions    string // JSON格式的持仓数据
}

// SaveAIDecision 保存AI决策（包含中英文）
func (ch *ClickHouseDB) SaveAIDecision(decision AIDecision) error {
	ctx := context.Background()
	
	query := `
		INSERT INTO ai_decisions (
			timestamp, game_time, decision_type, symbol, title, title_en,
			content, content_en, reasoning, reasoning_en, metrics, metadata
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := ch.db.ExecContext(ctx, query,
		decision.Timestamp,
		decision.GameTime,
		decision.DecisionType,
		decision.Symbol,
		decision.Title,
		decision.TitleEn,
		decision.Content,
		decision.ContentEn,
		decision.Reasoning,
		decision.ReasoningEn,
		decision.Metrics,
		decision.Metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to save AI decision: %w", err)
	}

	return nil
}

// SaveFundUpdate 保存基金更新
func (ch *ClickHouseDB) SaveFundUpdate(update FundUpdate) error {
	ctx := context.Background()
	
	query := `
		INSERT INTO fund_updates (
			timestamp, game_time, fund_id, fund_name, strategy_type,
			net_value, returns, cash, trade_count, positions
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := ch.db.ExecContext(ctx, query,
		update.Timestamp,
		update.GameTime,
		update.FundID,
		update.FundName,
		update.StrategyType,
		update.NetValue,
		update.Returns,
		update.Cash,
		update.TradeCount,
		update.Positions,
	)

	if err != nil {
		return fmt.Errorf("failed to save fund update: %w", err)
	}

	return nil
}

// GetAIDecisions 获取AI决策记录
func (ch *ClickHouseDB) GetAIDecisions(decisionType string, limit int) ([]AIDecision, error) {
	ctx := context.Background()
	
	var query string
	var rows *sql.Rows
	var err error
	
	if decisionType == "" {
		// 获取所有类型
		query = `
			SELECT timestamp, game_time, decision_type, symbol, title,
				   content, reasoning, metrics, metadata
			FROM ai_decisions
			ORDER BY timestamp DESC
			LIMIT ?
		`
		rows, err = ch.db.QueryContext(ctx, query, limit)
	} else {
		// 获取特定类型
		query = `
			SELECT timestamp, game_time, decision_type, symbol, title,
				   content, reasoning, metrics, metadata
			FROM ai_decisions
			WHERE decision_type = ?
			ORDER BY timestamp DESC
			LIMIT ?
		`
		rows, err = ch.db.QueryContext(ctx, query, decisionType, limit)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to query AI decisions: %w", err)
	}
	defer rows.Close()

	var decisions []AIDecision
	for rows.Next() {
		var d AIDecision
		err := rows.Scan(
			&d.Timestamp, &d.GameTime, &d.DecisionType, &d.Symbol, &d.Title,
			&d.Content, &d.Reasoning, &d.Metrics, &d.Metadata,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		decisions = append(decisions, d)
	}

	return decisions, nil
}

// GetFundUpdates 获取基金更新记录
func (ch *ClickHouseDB) GetFundUpdates(fundID string, limit int) ([]FundUpdate, error) {
	ctx := context.Background()
	
	var query string
	var rows *sql.Rows
	var err error
	
	if fundID == "" {
		// 获取所有基金
		query = `
			SELECT timestamp, game_time, fund_id, fund_name, strategy_type,
				   net_value, returns, cash, trade_count, positions
			FROM fund_updates
			ORDER BY timestamp DESC
			LIMIT ?
		`
		rows, err = ch.db.QueryContext(ctx, query, limit)
	} else {
		// 获取特定基金
		query = `
			SELECT timestamp, game_time, fund_id, fund_name, strategy_type,
				   net_value, returns, cash, trade_count, positions
			FROM fund_updates
			WHERE fund_id = ?
			ORDER BY timestamp DESC
			LIMIT ?
		`
		rows, err = ch.db.QueryContext(ctx, query, fundID, limit)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to query fund updates: %w", err)
	}
	defer rows.Close()

	var updates []FundUpdate
	for rows.Next() {
		var u FundUpdate
		err := rows.Scan(
			&u.Timestamp, &u.GameTime, &u.FundID, &u.FundName, &u.StrategyType,
			&u.NetValue, &u.Returns, &u.Cash, &u.TradeCount, &u.Positions,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		updates = append(updates, u)
	}

	return updates, nil
}

// GetAllMessages 获取所有消息（新闻+AI决策），支持语言过滤
func (ch *ClickHouseDB) GetAllMessages(limit int, language string) ([]map[string]interface{}, error) {
	ctx := context.Background()
	
	// 使用COALESCE确保如果中文字段为空，返回英文字段作为后备
	var titleFieldNews, contentFieldNews, titleFieldAI, contentFieldAI string
	if language == "en" {
		titleFieldNews = "title_en"
		contentFieldNews = "description_en"
		titleFieldAI = "title_en"
		contentFieldAI = "content_en"
	} else {
		// 中文优先，如果为空则使用英文
		titleFieldNews = "if(length(title) > 0, title, title_en)"
		contentFieldNews = "if(length(description) > 0, description, description_en)"
		titleFieldAI = "if(length(title) > 0, title, title_en)"
		contentFieldAI = "if(length(content) > 0, content, content_en)"
	}
	
	// 使用UNION ALL合并新闻和AI决策
	query := fmt.Sprintf(`
		SELECT 
			timestamp,
			game_time,
			event_type as type,
			%s as title,
			%s as content,
			metadata
		FROM news_events
		UNION ALL
		SELECT 
			timestamp,
			game_time,
			decision_type as type,
			%s as title,
			%s as content,
			metadata
		FROM ai_decisions
		ORDER BY timestamp DESC
		LIMIT ?
	`, titleFieldNews, contentFieldNews, titleFieldAI, contentFieldAI)

	rows, err := ch.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query all messages: %w", err)
	}
	defer rows.Close()

	var messages []map[string]interface{}
	for rows.Next() {
		var timestamp time.Time
		var gameTime int64
		var msgType, title, content, metadata string
		
		err := rows.Scan(&timestamp, &gameTime, &msgType, &title, &content, &metadata)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		
		messages = append(messages, map[string]interface{}{
			"timestamp": timestamp,
			"game_time": gameTime,
			"type":      msgType,
			"title":     title,
			"content":   content,
			"metadata":  metadata,
		})
	}

	return messages, nil
}
