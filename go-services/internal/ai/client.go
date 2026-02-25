package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// AIClient AI服务客户端
type AIClient struct {
	baseURL    string
	httpClient *http.Client
}

// CompanyData 公司数据
type CompanyData struct {
	Symbol         string  `json:"symbol"`
	Name           string  `json:"name"`
	Sector         string  `json:"sector"`
	IntrinsicValue float64 `json:"intrinsic_value"`
	FairPrice      float64 `json:"fair_price"`
	DisplayPrice   float64 `json:"display_price"`
	Revenue        float64 `json:"revenue"`
	Profit         float64 `json:"profit"`
	Debt           float64 `json:"debt"`
	Cash           float64 `json:"cash"`
	Assets         float64 `json:"assets"`
}

// MacroState 宏观经济状态
type MacroState struct {
	InterestRate float64 `json:"interest_rate"`
	Inflation    float64 `json:"inflation"`
	GDP          float64 `json:"gdp"`
	Unemployment float64 `json:"unemployment"`
}

// Event 事件
type Event struct {
	ID               string   `json:"id"`
	Type             string   `json:"type"`
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	Severity         float64  `json:"severity"`
	AffectedSymbols  []string `json:"affected_symbols"`
	AffectedSectors  []string `json:"affected_sectors"`
	ImpactMultiplier float64  `json:"impact_multiplier"`
	Duration         int      `json:"duration"`
}

// NewAIClient 创建AI客户端
func NewAIClient(baseURL string) *AIClient {
	return &AIClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second, // 增加到30秒，适应慢速模型
		},
	}
}

// GetCompanies 获取所有公司
func (c *AIClient) GetCompanies() ([]CompanyData, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/economy/companies")
	if err != nil {
		return nil, fmt.Errorf("failed to get companies: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var companies []CompanyData
	if err := json.NewDecoder(resp.Body).Decode(&companies); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return companies, nil
}

// GetCompany 获取单个公司
func (c *AIClient) GetCompany(symbol string) (*CompanyData, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/economy/companies/" + symbol)
	if err != nil {
		return nil, fmt.Errorf("failed to get company: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s", resp.Status)
	}

	var company CompanyData
	if err := json.NewDecoder(resp.Body).Decode(&company); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &company, nil
}

// RunDayCycle 运行日循环
func (c *AIClient) RunDayCycle() error {
	resp, err := c.httpClient.Post(c.baseURL+"/economy/day-cycle", "application/json", nil)
	if err != nil {
		return fmt.Errorf("failed to run day cycle: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	return nil
}

// RunWeekCycle 运行周循环
func (c *AIClient) RunWeekCycle() error {
	resp, err := c.httpClient.Post(c.baseURL+"/economy/week-cycle", "application/json", nil)
	if err != nil {
		return fmt.Errorf("failed to run week cycle: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error: %s", resp.Status)
	}

	return nil
}

// GetMacroState 获取宏观经济状态
func (c *AIClient) GetMacroState() (*MacroState, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/macro/state")
	if err != nil {
		return nil, fmt.Errorf("failed to get macro state: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s", resp.Status)
	}

	var state MacroState
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &state, nil
}

// GenerateEvent 生成事件
func (c *AIClient) GenerateEvent(eventType string, symbols, sectors []string) (*Event, error) {
	payload := map[string]interface{}{
		"event_type": eventType,
		"symbols":    symbols,
		"sectors":    sectors,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/events/generate", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to generate event: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var event Event
	if err := json.NewDecoder(resp.Body).Decode(&event); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &event, nil
}

// CreateCompany 创建公司
func (c *AIClient) CreateCompany(company CompanyData) error {
	data, err := json.Marshal(company)
	if err != nil {
		return fmt.Errorf("failed to marshal company: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/economy/companies", "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create company: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	return nil
}

// HealthCheck 健康检查
func (c *AIClient) HealthCheck() (bool, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/health")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unhealthy: %s", resp.Status)
	}

	var health map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		return false, err
	}

	status, ok := health["status"].(string)
	return ok && status == "healthy", nil
}

// InitializeCompanies 初始化公司数据到AI服务
func (c *AIClient) InitializeCompanies(companies []CompanyData) error {
	log.Println("Initializing companies in AI service...")
	
	for _, company := range companies {
		if err := c.CreateCompany(company); err != nil {
			log.Printf("Warning: Failed to create company %s: %v", company.Symbol, err)
			// 继续处理其他公司
		} else {
			log.Printf("Created company %s in AI service", company.Symbol)
		}
	}
	
	return nil
}

// NewsOutput AI生成的新闻输出
type NewsOutput struct {
	Headline         string   `json:"headline"`
	Description      string   `json:"description"`
	Sector           string   `json:"sector"`
	Sentiment        float64  `json:"sentiment"`
	VolatilityImpact float64  `json:"volatility_impact"`
	Credibility      float64  `json:"credibility"`
	AffectedSymbols  []string `json:"affected_symbols"`
}

// CentralBankOutput 央行政策输出
type CentralBankOutput struct {
	InterestRateChange float64 `json:"interest_rate_change"`
	LiquidityInjection float64 `json:"liquidity_injection"`
	PolicyTone         string  `json:"policy_tone"`
	RiskWarning        string  `json:"risk_warning"`
	Reasoning          string  `json:"reasoning"`
}

// GovernmentOutput 政府政策输出
type GovernmentOutput struct {
	TaxChange        float64 `json:"tax_change"`
	RegulationLevel  float64 `json:"regulation_level"`
	TradeTensions    float64 `json:"trade_tensions"`
	TargetSector     string  `json:"target_sector"`
	Reasoning        string  `json:"reasoning"`
}

// SocialOutput 社交情绪输出
type SocialOutput struct {
	HypeLevel         float64  `json:"hype_level"`
	FearLevel         float64  `json:"fear_level"`
	SentimentShift    float64  `json:"sentiment_shift"`
	RumorProbability  float64  `json:"rumor_probability"`
	TrendingSymbols   []string `json:"trending_symbols"`
	Reasoning         string   `json:"reasoning"`
}

// AnalystOutput 分析师输出
type AnalystOutput struct {
	MarketPhase       string             `json:"market_phase"`
	CrashProbability  float64            `json:"crash_probability"`
	BubbleScore       float64            `json:"bubble_score"`
	SectorRotation    map[string]float64 `json:"sector_rotation"`
	Reasoning         string             `json:"reasoning"`
}

// GenerateNewsAI 使用AI生成新闻
func (c *AIClient) GenerateNewsAI(context map[string]interface{}) (*NewsOutput, error) {
	data, err := json.Marshal(context)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal context: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/news/generate", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to generate news: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success bool        `json:"success"`
		Output  NewsOutput  `json:"output"`
		Error   string      `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("AI generation failed: %s", result.Error)
	}

	return &result.Output, nil
}

// CallCentralBank 调用央行AI
func (c *AIClient) CallCentralBank(context map[string]interface{}) (*CentralBankOutput, error) {
	data, err := json.Marshal(context)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal context: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/central-bank/decide", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to call central bank: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success bool                `json:"success"`
		Output  CentralBankOutput   `json:"output"`
		Error   string              `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("AI call failed: %s", result.Error)
	}

	return &result.Output, nil
}

// CallGovernment 调用政府AI
func (c *AIClient) CallGovernment(context map[string]interface{}) (*GovernmentOutput, error) {
	data, err := json.Marshal(context)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal context: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/government/decide", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to call government: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success bool             `json:"success"`
		Output  GovernmentOutput `json:"output"`
		Error   string           `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("AI call failed: %s", result.Error)
	}

	return &result.Output, nil
}

// AnalyzeSocial 分析社交情绪
func (c *AIClient) AnalyzeSocial(context map[string]interface{}) (*SocialOutput, error) {
	data, err := json.Marshal(context)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal context: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/social/analyze", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to analyze social: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success bool         `json:"success"`
		Output  SocialOutput `json:"output"`
		Error   string       `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("AI call failed: %s", result.Error)
	}

	return &result.Output, nil
}

// CallAnalyst 调用分析师AI
func (c *AIClient) CallAnalyst(context map[string]interface{}) (*AnalystOutput, error) {
	data, err := json.Marshal(context)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal context: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/analyst/analyze", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to call analyst: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success bool          `json:"success"`
		Output  AnalystOutput `json:"output"`
		Error   string        `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("AI call failed: %s", result.Error)
	}

	return &result.Output, nil
}


// FundAction 基金交易动作
type FundAction struct {
	Symbol    string  `json:"symbol"`
	Action    string  `json:"action"`    // "buy", "sell", "hold"
	Quantity  int     `json:"quantity"`
	Urgency   float64 `json:"urgency"`
	Reasoning string  `json:"reasoning"`
}

// FundOutput 基金输出
type FundOutput struct {
	Actions         []FundAction `json:"actions"`
	OverallStrategy string       `json:"overall_strategy"`
	RiskAssessment  string       `json:"risk_assessment"`
}

// CallFund 调用基金AI
func (c *AIClient) CallFund(context map[string]interface{}) (*FundOutput, error) {
	data, err := json.Marshal(context)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal context: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/fund/decide", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to call fund: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success bool       `json:"success"`
		Output  FundOutput `json:"output"`
		Error   string     `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("AI call failed: %s", result.Error)
	}

	return &result.Output, nil
}


// CEOOutput CEO决策输出
type CEOOutput struct {
	Buyback         int     `json:"buyback"`
	IssueShares     int     `json:"issue_shares"`
	DividendChange  float64 `json:"dividend_change"`
	ProductAnnounce string  `json:"product_announce"`
	Reasoning       string  `json:"reasoning"`
}

// IPOOutput AI生成的新公司IPO数据
type IPOOutput struct {
	Symbol         string  `json:"symbol"`
	Name           string  `json:"name"`
	Sector         string  `json:"sector"`
	Description    string  `json:"description"`
	IPOPrice       float64 `json:"ipo_price"`
	Revenue        float64 `json:"revenue"`
	Profit         float64 `json:"profit"`
	GrowthRate     float64 `json:"growth_rate"`
	DebtRatio      float64 `json:"debt_ratio"`
	MarketCap      float64 `json:"market_cap"`
	SharesOutstanding int64 `json:"shares_outstanding"`
	Reasoning      string  `json:"reasoning"`
}

// CorporateActionOutput 公司行为输出（收购/破产等）
type CorporateActionOutput struct {
	ActionType     string  `json:"action_type"`      // "acquisition", "subsidiary", "bankruptcy", "merger"
	AcquirerSymbol string  `json:"acquirer_symbol"`   // 收购方
	TargetSymbol   string  `json:"target_symbol"`     // 被收购方/目标
	Premium        float64 `json:"premium"`           // 收购溢价 (0-1)
	StakePercent   float64 `json:"stake_percent"`     // 持股比例 (0-1)
	Reasoning      string  `json:"reasoning"`
}

// CallCEO 调用CEO AI
func (c *AIClient) CallCEO(context map[string]interface{}) (*CEOOutput, error) {
	data, err := json.Marshal(context)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal context: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/ceo/decide", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to call CEO: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success bool      `json:"success"`
		Output  CEOOutput `json:"output"`
		Error   string    `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("AI call failed: %s", result.Error)
	}

	return &result.Output, nil
}

// CallIPO 调用AI生成新公司IPO
func (c *AIClient) CallIPO(context map[string]interface{}) (*IPOOutput, error) {
	data, err := json.Marshal(context)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal context: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/ipo/generate", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to call IPO: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success bool      `json:"success"`
		Output  IPOOutput `json:"output"`
		Error   string    `json:"error"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("AI call failed: %s", result.Error)
	}

	return &result.Output, nil
}

// CallCorporateAction 调用AI决定公司行为（收购/破产等）
func (c *AIClient) CallCorporateAction(context map[string]interface{}) (*CorporateActionOutput, error) {
	data, err := json.Marshal(context)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal context: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/corporate-action/decide", "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to call corporate action: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success bool                  `json:"success"`
		Output  CorporateActionOutput `json:"output"`
		Error   string                `json:"error"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("AI call failed: %s", result.Error)
	}

	return &result.Output, nil
}

// TranslateText 翻译文本到目标语言
func (c *AIClient) TranslateText(text string, targetLanguage string) (string, error) {
	payload := map[string]interface{}{
		"text":            text,
		"target_language": targetLanguage,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/ai/translate", "application/json", bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("failed to translate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Success        bool   `json:"success"`
		TranslatedText string `json:"translated_text"`
		Error          string `json:"error"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if !result.Success {
		return "", fmt.Errorf("translation failed: %s", result.Error)
	}

	// Extract pure text from JSON-wrapped response if needed
	translatedText := result.TranslatedText
	
	// Log the original response for debugging
	log.Printf("🔍 Translation API raw response: %s", translatedText)
	
	// Remove markdown code blocks if present
	translatedText = strings.TrimSpace(translatedText)
	if strings.HasPrefix(translatedText, "```json") {
		log.Printf("🔍 Detected markdown json block, removing...")
		translatedText = strings.TrimPrefix(translatedText, "```json")
		translatedText = strings.TrimSuffix(translatedText, "```")
		translatedText = strings.TrimSpace(translatedText)
	} else if strings.HasPrefix(translatedText, "```") {
		log.Printf("🔍 Detected markdown block, removing...")
		translatedText = strings.TrimPrefix(translatedText, "```")
		translatedText = strings.TrimSuffix(translatedText, "```")
		translatedText = strings.TrimSpace(translatedText)
	}
	
	// Check if the response is JSON-wrapped
	if strings.HasPrefix(translatedText, "{") {
		log.Printf("🔍 Detected JSON format, extracting...")
		// Try to extract from JSON
		var jsonData map[string]interface{}
		if err := json.Unmarshal([]byte(translatedText), &jsonData); err == nil {
			// Try different possible keys
			if val, ok := jsonData["translation"].(string); ok {
				translatedText = val
				log.Printf("🔍 Extracted from 'translation' key: %s", translatedText)
			} else if val, ok := jsonData["translated_text"].(string); ok {
				translatedText = val
				log.Printf("🔍 Extracted from 'translated_text' key: %s", translatedText)
			} else if val, ok := jsonData["text"].(string); ok {
				translatedText = val
				log.Printf("🔍 Extracted from 'text' key: %s", translatedText)
			} else {
				log.Printf("⚠️ JSON parsed but no known key found, keys: %v", jsonData)
			}
		} else {
			log.Printf("⚠️ Failed to parse as JSON: %v", err)
		}
	}
	
	// Clean up any remaining formatting
	translatedText = strings.TrimSpace(translatedText)
	translatedText = strings.Trim(translatedText, "\"")
	
	log.Printf("✅ Final translated text: %s", translatedText)
	
	return translatedText, nil
}
