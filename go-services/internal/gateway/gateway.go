package gateway

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 生产环境需要更严格的检查
	},
}

// Gateway 网关服务器
type Gateway struct {
	clients    map[string]*Client
	clientsMux sync.RWMutex
	rooms      map[string]*Room
	roomsMux   sync.RWMutex
	gameTime   GameTimeInterface
}

// Client 客户端连接
type Client struct {
	ID       string
	Conn     *websocket.Conn
	RoomID   string
	PlayerID string
	Send     chan []byte
}

// Room 房间信息
type Room struct {
	ID      string
	Clients map[string]*Client
}

// Message 消息结构
type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// GameTimeInterface 游戏时间接口
type GameTimeInterface interface {
	GetCurrentTime() time.Time
}

// NewGateway 创建新的网关
func NewGateway() *Gateway {
	return &Gateway{
		clients: make(map[string]*Client),
		rooms:   make(map[string]*Room),
	}
}

// SetGameTime 设置游戏时间
func (g *Gateway) SetGameTime(gt GameTimeInterface) {
	g.gameTime = gt
}

// SetPlayerService 设置玩家服务（从外部注入）
var globalPlayerService interface {
	GetAccountInterface(playerID string) (interface{}, error)
	ExecuteTrade(playerID, symbol string, side string, quantity int, price float64) error
	SaveToFile() error
}

func SetPlayerService(ps interface {
	GetAccountInterface(playerID string) (interface{}, error)
	ExecuteTrade(playerID, symbol string, side string, quantity int, price float64) error
	SaveToFile() error
}) {
	globalPlayerService = ps
}

// SetMarketSimulator 设置市场模拟器（从外部注入）
var globalMarketSimulator MarketSimulatorInterface

type MarketSimulatorInterface interface {
	GetStocksInterface() interface{}
	GetBroadcastChannel() <-chan []byte
	GetAllHistoricalKLines() interface{} // 返回 map[string][]*KLineData
	GetStock(symbol string) interface{}  // 获取单个股票信息
}

func SetMarketSimulator(ms MarketSimulatorInterface) {
	globalMarketSimulator = ms
}

// HandleWebSocket 处理 WebSocket 连接
func (g *Gateway) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}

	// 创建客户端
	client := &Client{
		ID:   generateClientID(),
		Conn: conn,
		Send: make(chan []byte, 256),
	}

	g.clientsMux.Lock()
	g.clients[client.ID] = client
	g.clientsMux.Unlock()

	// 启动读写协程
	go g.readPump(client)
	go g.writePump(client)

	log.Printf("Client %s connected", client.ID)
}

// readPump 读取客户端消息
func (g *Gateway) readPump(client *Client) {
	defer func() {
		g.removeClient(client)
		client.Conn.Close()
	}()

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		// 解析消息
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("JSON unmarshal error: %v", err)
			continue
		}

		// 处理消息
		g.handleMessage(client, &msg)
	}
}

// writePump 向客户端发送消息
func (g *Gateway) writePump(client *Client) {
	defer client.Conn.Close()

	for message := range client.Send {
		if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			log.Printf("Write error: %v", err)
			return
		}
	}
}

// handleMessage 处理客户端消息
func (g *Gateway) handleMessage(client *Client, msg *Message) {
	switch msg.Type {
	case "subscribe":
		g.handleSubscribe(client, msg.Payload)
	case "join_room":
		g.handleJoinRoom(client, msg.Payload)
	case "submit_order":
		g.handleSubmitOrder(client, msg.Payload)
	case "cancel_order":
		g.handleCancelOrder(client, msg.Payload)
	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

// handleSubscribe 处理订阅请求
func (g *Gateway) handleSubscribe(client *Client, payload json.RawMessage) {
	var req struct {
		Channels []string `json:"channels"`
		PlayerID string   `json:"player_id"`
	}

	// 如果 payload 为空或解析失败，使用默认频道
	if len(payload) == 0 || json.Unmarshal(payload, &req) != nil {
		req.Channels = []string{"market_data", "trades", "orders"}
	}

	// 设置客户端的 PlayerID（必须在 sendInitialData 之前）
	if req.PlayerID != "" {
		client.PlayerID = req.PlayerID
		log.Printf("Client %s set player ID: %s", client.ID, req.PlayerID)
	}

	log.Printf("Client %s subscribed to channels: %v (PlayerID: %s)", client.ID, req.Channels, client.PlayerID)
	
	// 发送订阅确认
	response := Message{
		Type: "subscribed",
		Payload: json.RawMessage(fmt.Sprintf(`{"channels": %s}`, mustMarshal(req.Channels))),
	}
	
	if data, err := json.Marshal(response); err == nil {
		client.Send <- data
	}
	
	// 发送初始市场数据（此时 PlayerID 已经设置）
	g.sendInitialData(client)
}

// sendInitialData 发送初始数据给客户端
func (g *Gateway) sendInitialData(client *Client) {
	// 发送公司列表（从市场模拟器获取）
	var companies []map[string]interface{}
	
	if globalMarketSimulator != nil {
		stocksData := globalMarketSimulator.GetStocksInterface()
		if stocksData != nil {
			// 将 stocks 转换为 JSON
			stockBytes, _ := json.Marshal(stocksData)
			json.Unmarshal(stockBytes, &companies)
			log.Printf("Loaded %d companies from market simulator", len(companies))
		} else {
			log.Println("⚠️ GetStocksInterface returned nil, using default companies")
		}
	}
	
	// 如果没有获取到公司数据，使用默认数据（与后端 simulator.go 保持一致）
	if len(companies) == 0 {
		log.Println("Using default company data")
		companies = []map[string]interface{}{
			{
				"symbol":        "RHODES",
				"name":          "罗德岛 RHODES ISLAND",
				"sector":        "Healthcare",
				"price":         150.25,
				"change":        0.0,
				"changePercent": 0.0,
				"volume":        1000000,
				"marketCap":     2500000000000.0,
			},
			{
				"symbol":        "ENDFIELD",
				"name":          "终末地 ENDFIELD",
				"sector":        "Industrial",
				"price":         2800.50,
				"change":        0.0,
				"changePercent": 0.0,
				"volume":        500000,
				"marketCap":     1800000000000.0,
			},
			{
				"symbol":        "SISUITAI",
				"name":          "司岁台",
				"sector":        "Media",
				"price":         380.75,
				"change":        0.0,
				"changePercent": 0.0,
				"volume":        800000,
				"marketCap":     2800000000000.0,
			},
		}
	}
	
	msg := map[string]interface{}{
		"type": "companies",
		"data": companies,
	}
	
	log.Printf("Sending companies message with %d companies", len(companies))
	if data, err := json.Marshal(msg); err == nil {
		client.Send <- data
	} else {
		log.Printf("⚠️ Failed to marshal companies message: %v", err)
	}
	
	// 发送历史K线数据
	if globalMarketSimulator != nil {
		allKLinesInterface := globalMarketSimulator.GetAllHistoricalKLines()
		
		// 将interface{}转换为JSON再解析
		if allKLinesInterface != nil {
			klineBytes, _ := json.Marshal(allKLinesInterface)
			var allKLines map[string][]map[string]interface{}
			if err := json.Unmarshal(klineBytes, &allKLines); err == nil {
				for symbol, klines := range allKLines {
					// 为每个股票发送历史K线
					for _, kline := range klines {
						klineMsg := map[string]interface{}{
							"type": "kline",
							"data": map[string]interface{}{
								"symbol": symbol,
								"time":   kline["time"],
								"open":   kline["open"],
								"high":   kline["high"],
								"low":    kline["low"],
								"close":  kline["close"],
								"volume": kline["volume"],
							},
						}
						
						if data, err := json.Marshal(klineMsg); err == nil {
							client.Send <- data
						}
					}
				}
				log.Printf("Sent historical klines to client %s", client.ID)
			}
		}
	}
	
	// 获取玩家账户信息
	log.Printf("[DEBUG] ===== ACCOUNT DATA SECTION =====")
	log.Printf("[DEBUG] Checking account: PlayerID='%s', globalPlayerService=%v", client.PlayerID, globalPlayerService != nil)
	if client.PlayerID != "" && globalPlayerService != nil {
		log.Printf("[DEBUG] Fetching account for player: %s", client.PlayerID)
		accountData, err := globalPlayerService.GetAccountInterface(client.PlayerID)
		if err == nil {
			log.Printf("[DEBUG] Got account data for player %s", client.PlayerID)
			// 将账户数据转换为 map
			accountBytes, _ := json.Marshal(accountData)
			var accountMap map[string]interface{}
			json.Unmarshal(accountBytes, &accountMap)
			
			cash := 100000.0
			if c, ok := accountMap["cash"].(float64); ok {
				cash = c
			}
			
			// 获取持仓信息
			positions := []interface{}{}
			if posMap, ok := accountMap["positions"].(map[string]interface{}); ok {
				log.Printf("[DEBUG] Processing positions for player %s: %+v", client.PlayerID, posMap)
				for symbol, qty := range posMap {
					var quantity float64
					// 处理可能是 float64 或 int 的情况
					switch v := qty.(type) {
					case float64:
						quantity = v
					case int:
						quantity = float64(v)
					case int64:
						quantity = float64(v)
					default:
						log.Printf("[WARN] Unknown quantity type for %s: %T", symbol, qty)
						continue
					}
					
					if quantity > 0 {
						// 获取平均成本
						avgPrice := 0.0
						if avgPrices, ok := accountMap["avg_prices"].(map[string]interface{}); ok {
							if ap, ok := avgPrices[symbol].(float64); ok {
								avgPrice = ap
							}
						}
						
						// 获取当前价格
						currentPrice := 0.0
						if globalMarketSimulator != nil {
							if stockData := globalMarketSimulator.GetStock(symbol); stockData != nil {
								if stockMap, ok := stockData.(map[string]interface{}); ok {
									if price, ok := stockMap["price"].(float64); ok {
										currentPrice = price
									}
								}
							}
						}
						
						position := map[string]interface{}{
							"symbol":       symbol,
							"quantity":     int(quantity),
							"avgPrice":     avgPrice,
							"currentPrice": currentPrice,
							"value":        currentPrice * quantity,
							"profit":       (currentPrice - avgPrice) * quantity,
							"profitPercent": 0.0,
						}
						
						if avgPrice > 0 {
							position["profitPercent"] = ((currentPrice - avgPrice) / avgPrice) * 100
						}
						
						log.Printf("[DEBUG] Created position: %+v", position)
						positions = append(positions, position)
					}
				}
			}
			
			log.Printf("[DEBUG] Total positions for player %s: %d", client.PlayerID, len(positions))
			
			// 计算投资组合价值
			portfolioValue := 0.0
			for _, pos := range positions {
				if p, ok := pos.(map[string]interface{}); ok {
					if v, ok := p["value"].(float64); ok {
						portfolioValue += v
					}
				}
			}
			
			accountMsg := map[string]interface{}{
				"type": "account",
				"data": map[string]interface{}{
					"playerId":       client.PlayerID,
					"cash":           cash,
					"portfolioValue": portfolioValue,
					"totalValue":     cash + portfolioValue,
					"positions":      accountMap["positions"],      // 发送原始的 map[string]int
					"avg_prices":     accountMap["avg_prices"],     // 发送平均价格 map
				},
			}
			
			log.Printf("[DEBUG] Sending account data to player %s: cash=%.2f, positions=%d items", 
				client.PlayerID, cash, len(positions))
			
			if data, err := json.Marshal(accountMsg); err == nil {
				log.Printf("[DEBUG] Sending account message: %s", string(data))
				client.Send <- data
				log.Printf("[DEBUG] Account message sent successfully")
			} else {
				log.Printf("[ERROR] Failed to marshal account message: %v", err)
			}
		} else {
			log.Printf("[ERROR] Failed to get account for player %s: %v", client.PlayerID, err)
		}
	} else {
		log.Printf("[DEBUG] Skipping account data: PlayerID='%s', globalPlayerService=%v", client.PlayerID, globalPlayerService != nil)
	}
	log.Printf("[DEBUG] ===== END ACCOUNT DATA SECTION =====")
}

// mustMarshal 辅助函数
func mustMarshal(v interface{}) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("Marshal error: %v", err)
		return []byte("{}")
	}
	return data
}

// handleJoinRoom 处理加入房间请求
func (g *Gateway) handleJoinRoom(client *Client, payload json.RawMessage) {
	var req struct {
		RoomID   string `json:"room_id"`
		PlayerID string `json:"player_id"`
	}

	if err := json.Unmarshal(payload, &req); err != nil {
		log.Printf("Join room unmarshal error: %v", err)
		return
	}

	client.RoomID = req.RoomID
	client.PlayerID = req.PlayerID

	// 添加到房间
	g.roomsMux.Lock()
	room, exists := g.rooms[req.RoomID]
	if !exists {
		room = &Room{
			ID:      req.RoomID,
			Clients: make(map[string]*Client),
		}
		g.rooms[req.RoomID] = room
	}
	room.Clients[client.ID] = client
	g.roomsMux.Unlock()

	log.Printf("Client %s joined room %s as player %s", client.ID, req.RoomID, req.PlayerID)

	// 发送确认消息
	response := map[string]interface{}{
		"type": "joined_room",
		"payload": map[string]string{
			"room_id":   req.RoomID,
			"player_id": req.PlayerID,
		},
	}
	g.sendToClient(client, response)
}

// handleSubmitOrder 处理提交订单请求
func (g *Gateway) handleSubmitOrder(client *Client, payload json.RawMessage) {
	var order struct {
		Symbol   string  `json:"symbol"`
		Side     string  `json:"side"`
		Type     string  `json:"type"`
		Quantity int     `json:"quantity"`
		Price    float64 `json:"price"`
	}

	if err := json.Unmarshal(payload, &order); err != nil {
		log.Printf("Submit order unmarshal error: %v", err)
		g.sendOrderError(client, "Invalid order format")
		return
	}

	log.Printf("Submit order from player %s: %s %d %s @ %.2f", 
		client.PlayerID, order.Side, order.Quantity, order.Symbol, order.Price)

	// 验证订单
	if order.Symbol == "" || order.Side == "" || order.Quantity <= 0 {
		g.sendOrderError(client, "Invalid order parameters")
		return
	}

	if order.Side != "buy" && order.Side != "sell" {
		g.sendOrderError(client, "Invalid order side")
		return
	}

	// 获取当前市场价格
	var executionPrice float64
	if order.Type == "market" {
		// 市价单：使用当前市场价格
		if globalMarketSimulator != nil {
			stocks := globalMarketSimulator.GetStocksInterface()
			stockBytes, _ := json.Marshal(stocks)
			var stockList []map[string]interface{}
			json.Unmarshal(stockBytes, &stockList)
			
			found := false
			for _, stock := range stockList {
				if stock["symbol"] == order.Symbol {
					if price, ok := stock["price"].(float64); ok {
						executionPrice = price
						found = true
						break
					}
				}
			}
			
			if !found {
				g.sendOrderError(client, "Symbol not found")
				return
			}
		} else {
			g.sendOrderError(client, "Market data not available")
			return
		}
	} else if order.Type == "limit" {
		// 限价单：使用指定价格
		if order.Price <= 0 {
			g.sendOrderError(client, "Invalid limit price")
			return
		}
		executionPrice = order.Price
	} else {
		g.sendOrderError(client, "Unsupported order type")
		return
	}

	// 执行交易
	if globalPlayerService != nil {
		err := globalPlayerService.ExecuteTrade(client.PlayerID, order.Symbol, order.Side, order.Quantity, executionPrice)
		if err != nil {
			log.Printf("Trade execution failed: %v", err)
			g.sendOrderError(client, err.Error())
			return
		}

		// 立即保存玩家数据
		if err := globalPlayerService.SaveToFile(); err != nil {
			log.Printf("Failed to save player data after trade: %v", err)
		}

		// 交易成功，发送确认
		g.sendTradeConfirmation(client, order.Symbol, order.Side, order.Quantity, executionPrice)
		
		// 发送更新后的账户信息
		g.sendAccountUpdate(client)
		
		log.Printf("Trade executed: %s %d %s @ %.2f for player %s", 
			order.Side, order.Quantity, order.Symbol, executionPrice, client.PlayerID)
	} else {
		g.sendOrderError(client, "Player service not available")
	}
}

// sendOrderError 发送订单错误
func (g *Gateway) sendOrderError(client *Client, errorMsg string) {
	response := map[string]interface{}{
		"type": "order_error",
		"data": map[string]string{
			"error": errorMsg,
		},
	}
	g.sendToClient(client, response)
}

// sendTradeConfirmation 发送交易确认
func (g *Gateway) sendTradeConfirmation(client *Client, symbol, side string, quantity int, price float64) {
	var timestamp int64
	if g.gameTime != nil {
		timestamp = g.gameTime.GetCurrentTime().Unix()
	} else {
		timestamp = time.Now().Unix()
	}
	
	response := map[string]interface{}{
		"type": "trade",
		"data": map[string]interface{}{
			"symbol":    symbol,
			"side":      side,
			"quantity":  quantity,
			"price":     price,
			"timestamp": timestamp,
		},
	}
	g.sendToClient(client, response)
}

// sendAccountUpdate 发送账户更新
func (g *Gateway) sendAccountUpdate(client *Client) {
	if client.PlayerID == "" || globalPlayerService == nil {
		return
	}

	accountData, err := globalPlayerService.GetAccountInterface(client.PlayerID)
	if err != nil {
		log.Printf("Failed to get account: %v", err)
		return
	}

	// 将账户数据转换为 map
	accountBytes, _ := json.Marshal(accountData)
	var accountMap map[string]interface{}
	json.Unmarshal(accountBytes, &accountMap)

	// 计算投资组合价值
	portfolioValue := 0.0
	if globalMarketSimulator != nil {
		stocks := globalMarketSimulator.GetStocksInterface()
		stockBytes, _ := json.Marshal(stocks)
		var stockList []map[string]interface{}
		json.Unmarshal(stockBytes, &stockList)

		prices := make(map[string]float64)
		for _, stock := range stockList {
			if symbol, ok := stock["symbol"].(string); ok {
				if price, ok := stock["price"].(float64); ok {
					prices[symbol] = price
				}
			}
		}

		if positions, ok := accountMap["positions"].(map[string]interface{}); ok {
			for symbol, qty := range positions {
				if price, ok := prices[symbol]; ok {
					if quantity, ok := qty.(float64); ok {
						portfolioValue += quantity * price
					}
				}
			}
		}
	}

	cash := 0.0
	if c, ok := accountMap["cash"].(float64); ok {
		cash = c
	}

	// 发送原始的 positions 和 avg_prices 对象给前端
	// 前端会自己计算盈亏等信息
	accountMsg := map[string]interface{}{
		"type": "account_update",
		"data": map[string]interface{}{
			"player_id":      client.PlayerID,
			"cash":           cash,
			"portfolioValue": portfolioValue,
			"totalValue":     cash + portfolioValue,
			"positions":      accountMap["positions"],      // map[string]int 格式
			"avg_prices":     accountMap["avg_prices"],     // map[string]float64 格式
		},
	}
	
	// 调试日志：打印账户更新数据
	if accountBytes, err := json.Marshal(accountMsg); err == nil {
		log.Printf("Sending account update to %s: %s", client.PlayerID, string(accountBytes))
	}

	if data, err := json.Marshal(accountMsg); err == nil {
		client.Send <- data
	}
}

// handleCancelOrder 处理取消订单请求
func (g *Gateway) handleCancelOrder(client *Client, payload json.RawMessage) {
	// TODO: 转发到房间服务器/交易所引擎
	log.Printf("Cancel order from client %s: %s", client.ID, string(payload))
}

// sendToClient 向客户端发送消息
func (g *Gateway) sendToClient(client *Client, data interface{}) {
	message, err := json.Marshal(data)
	if err != nil {
		log.Printf("JSON marshal error: %v", err)
		return
	}

	select {
	case client.Send <- message:
	default:
		log.Printf("Client %s send buffer full", client.ID)
	}
}

// BroadcastToRoom 向房间广播消息
func (g *Gateway) BroadcastToRoom(roomID string, data interface{}) {
	message, err := json.Marshal(data)
	if err != nil {
		log.Printf("JSON marshal error: %v", err)
		return
	}

	g.roomsMux.RLock()
	room, exists := g.rooms[roomID]
	g.roomsMux.RUnlock()

	if !exists {
		return
	}

	for _, client := range room.Clients {
		select {
		case client.Send <- message:
		default:
			log.Printf("Client %s send buffer full", client.ID)
		}
	}
}

// BroadcastToAll 向所有客户端广播消息
func (g *Gateway) BroadcastToAll(message []byte) {
	g.clientsMux.RLock()
	defer g.clientsMux.RUnlock()

	for _, client := range g.clients {
		select {
		case client.Send <- message:
		default:
			// 客户端发送缓冲区满，跳过
		}
	}
}

// StartMarketDataBroadcast 启动市场数据广播监听
func (g *Gateway) StartMarketDataBroadcast() {
	if globalMarketSimulator == nil {
		log.Println("Market simulator not set, skipping market data broadcast")
		return
	}

	broadcastChan := globalMarketSimulator.GetBroadcastChannel()
	if broadcastChan == nil {
		log.Println("Market simulator broadcast channel is nil")
		return
	}

	log.Println("Starting market data broadcast...")
	go func() {
		for message := range broadcastChan {
			// 解析消息，添加游戏时间戳
			var msgMap map[string]interface{}
			if err := json.Unmarshal(message, &msgMap); err != nil {
				log.Printf("Failed to parse message: %v", err)
				g.BroadcastToAll(message)
				continue
			}
			
			// 使用游戏时间（如果可用），否则使用真实时间
			var gameTimestamp int64
			if g.gameTime != nil {
				gameTimestamp = g.gameTime.GetCurrentTime().Unix()
			} else {
				gameTimestamp = time.Now().Unix()
			}
			
			// 只对market_data类型的消息添加timestamp（data是map）
			// companies消息的data是数组，不需要添加timestamp
			if msgMap["type"] == "market_data" {
				if data, ok := msgMap["data"].(map[string]interface{}); ok {
					data["timestamp"] = gameTimestamp
					
					// 调试日志：每10条消息打印一次
					static_counter++
					if static_counter%10 == 0 {
						log.Printf("Adding game timestamp: %d to market_data (count: %d)", gameTimestamp, static_counter)
					}
				}
			}
			
			// 重新序列化
			if modifiedMessage, err := json.Marshal(msgMap); err == nil {
				g.BroadcastToAll(modifiedMessage)
				continue
			}
			
			// 如果处理失败，直接转发原消息
			g.BroadcastToAll(message)
		}
		log.Println("Market data broadcast stopped")
	}()
}

var static_counter int = 0

// removeClient 移除客户端
func (g *Gateway) removeClient(client *Client) {
	g.clientsMux.Lock()
	delete(g.clients, client.ID)
	g.clientsMux.Unlock()

	// 从房间移除
	if client.RoomID != "" {
		g.roomsMux.Lock()
		if room, exists := g.rooms[client.RoomID]; exists {
			delete(room.Clients, client.ID)
			if len(room.Clients) == 0 {
				delete(g.rooms, client.RoomID)
			}
		}
		g.roomsMux.Unlock()
	}

	close(client.Send)
	log.Printf("Client %s disconnected", client.ID)
}

// generateClientID 生成客户端 ID
func generateClientID() string {
	// 简单实现，生产环境应使用 UUID
	return "client_" + randomString(16)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}
