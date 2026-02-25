"""AI Agent Prompt Builders and Output Parsers"""

from typing import Dict, List, Any, Optional
from dataclasses import dataclass
import json


@dataclass
class NewsOutput:
    """News generation output"""
    headline: str
    description: str
    sector: str
    sentiment: float  # [-30, 30]
    volatility_impact: float  # [0, 0.05]
    credibility: float  # [0, 1]
    affected_symbols: List[str]


@dataclass
class CentralBankOutput:
    """Central bank policy output"""
    interest_rate_change: float  # [-0.5, 0.5]
    liquidity_injection: float  # >= 0
    policy_tone: str  # "dovish", "neutral", "hawkish"
    risk_warning: str
    reasoning: str


@dataclass
class GovernmentOutput:
    """Government policy output"""
    tax_change: float  # [-0.1, 0.1]
    regulation_level: float  # [0, 1]
    trade_tensions: float  # [0, 1]
    target_sector: Optional[str]
    reasoning: str


@dataclass
class SocialOutput:
    """Social sentiment output"""
    hype_level: float  # [0, 100]
    fear_level: float  # [0, 100]
    sentiment_shift: float  # [-10, 10]
    rumor_probability: float  # [0, 1]
    trending_symbols: List[str]
    reasoning: str


@dataclass
class AnalystOutput:
    """Market analyst output"""
    market_phase: str  # "bull", "bear", "sideways"
    crash_probability: float  # [0, 1]
    bubble_score: float  # [0, 100]
    sector_rotation: Dict[str, float]  # sector -> weight
    reasoning: str


@dataclass
class FundAction:
    """Fund trading action"""
    symbol: str
    action: str  # "buy", "sell", "hold"
    quantity: int
    urgency: float  # [0, 1]
    reasoning: str


@dataclass
class FundOutput:
    """Fund manager output"""
    actions: List[FundAction]
    overall_strategy: str
    risk_assessment: str


@dataclass
class CEOOutput:
    """CEO decision output"""
    buyback: int  # shares to buyback
    issue_shares: int  # shares to issue
    dividend_change: float  # [-0.5, 0.5]
    product_announce: Optional[str]
    reasoning: str


@dataclass
class IPOOutput:
    """IPO company creation output"""
    symbol: str
    name: str
    sector: str
    description: str
    ipo_price: float
    revenue: float
    profit: float
    growth_rate: float
    debt_ratio: float
    market_cap: float
    shares_outstanding: int
    reasoning: str


@dataclass
class CorporateActionOutput:
    """Corporate action output"""
    action_type: str  # "acquisition", "subsidiary", "bankruptcy", "none"
    acquirer_symbol: Optional[str]
    target_symbol: Optional[str]
    premium: float  # [0, 0.5]
    stake_percent: float  # [0, 1]
    reasoning: str


class AgentPromptBuilder:
    """Builds prompts for different AI agents"""
    
    @staticmethod
    def build_news_prompt(context: Dict[str, Any]) -> str:
        """Build prompt for NewsGPT - decides whether to generate news"""
        market_state = context.get("market_state", {})
        companies = context.get("companies", [])
        
        # 构建公司信息（包括描述）
        company_info = "\n".join([
            f"- {c.get('symbol')} ({c.get('name')}): {c.get('change_percent', 0):+.2f}%\n  Sector: {c.get('sector')}\n  Business: {c.get('description', 'N/A')}"
            for c in companies[:5]
        ])
        
        return f"""You are a financial news AI. Observe the market and decide if there's newsworthy activity.

Current Market State:
- Average price change: {market_state.get('avg_price_change', 0):.2f}%
- Market volatility: {market_state.get('volatility', 0.02):.4f}
- Trading volume: {market_state.get('volume', 1000000):,}

Companies Information:
{company_info}

CRITICAL RULES TO PREVENT HALLUCINATION:
1. ONLY generate news related to each company's actual business (see "Business" field above)
2. RHODES is a pharmaceutical/healthcare company - news about vaccines, drugs, medical equipment
3. ENDFIELD is an industrial/manufacturing company - news about machinery, construction, mining
4. SISUITAI is a media/entertainment company - news about content, streaming, entertainment
5. DO NOT mix up company businesses (e.g., don't give SISUITAI pharmaceutical news!)

WRITING STYLE - ACT LIKE A REAL NEWS AGENCY:
1. Report ONLY the facts of the event. Do NOT mention stock prices, market impact, or investor sentiment.
2. Do NOT say things like "this may cause stock prices to rise/fall" or "investors are optimistic/worried".
3. Write like Reuters or Bloomberg breaking news - just the event itself.
4. Let readers draw their own conclusions about market impact.
5. Good example: "罗德岛新型疫苗三期临床试验达到主要终点"
6. Bad example: "罗德岛新药获批，预计将推动股价上涨，投资者情绪乐观"

IMPORTANT: Only generate news if something significant is happening:
- Large price movements (>2%)
- High volatility
- Unusual trading volume
- Or create realistic random events (earnings, product launches, scandals, etc.)

If nothing significant is happening, set "should_publish" to false.

Respond in JSON format:
{{
  "should_publish": <true if newsworthy, false otherwise>,
  "headline": "Brief factual headline, NO market impact language (max 100 chars)" or null,
  "description": "Factual description of the event only, NO stock/market impact (max 300 chars)" or null,
  "sector": "Technology|Finance|Healthcare|Energy|Industrial|Media" or null,
  "sentiment": <float between -30 and 30> or 0,
  "volatility_impact": <float between 0 and 0.1> or 0,
  "credibility": <float between 0 and 1> or 0,
  "reasoning": "Why this is/isn't newsworthy"
}}"""
    
    @staticmethod
    def build_central_bank_prompt(context: Dict[str, Any]) -> str:
        """Build prompt for CentralBankGPT - decides whether to take action"""
        macro_state = context.get("macro_state", {})
        market_state = context.get("market_state", {})
        
        return f"""You are the Central Bank Governor. Observe economic conditions and decide if policy action is needed.

Current Economic Indicators:
- Interest Rate: {macro_state.get('interest_rate', 0.05) * 100:.2f}%
- Inflation Rate: {macro_state.get('inflation_rate', 0.02) * 100:.2f}%
- GDP Growth: {macro_state.get('gdp_growth', 0.03) * 100:.2f}%
- Unemployment: {macro_state.get('unemployment_rate', 0.05) * 100:.2f}%

Market Conditions:
- Average stock price change: {market_state.get('avg_price_change', 0):.2f}%
- Market volatility: {market_state.get('volatility', 0.02):.4f}
- Trading volume: {market_state.get('volume', 1000000):,}

Your mandate: Maintain price stability (2% inflation target) and support economic growth.

IMPORTANT: Only take action if conditions warrant it:
- Inflation far from 2% target
- Economic crisis or overheating
- Market instability
- Otherwise, maintain current policy (set "should_act" to false)

Central banks don't change policy every day!

Respond in JSON format:
{{
  "should_act": <true if action needed, false to maintain current policy>,
  "interest_rate_change": <float between -0.5 and 0.5> or 0,
  "liquidity_injection": <float >= 0> or 0,
  "policy_tone": <"dovish" | "neutral" | "hawkish">,
  "risk_warning": "Any risks you see" or "",
  "reasoning": "Explain your decision"
}}"""
    
    @staticmethod
    def build_government_prompt(context: Dict[str, Any]) -> str:
        """Build prompt for GovernmentGPT - decides whether to take action"""
        macro_state = context.get("macro_state", {})
        sectors = context.get("sectors", [])
        
        return f"""You are the Government. Observe economic conditions and decide if policy action is needed.

Economic Situation:
- GDP Growth: {macro_state.get('gdp_growth', 0.03) * 100:.2f}%
- Unemployment: {macro_state.get('unemployment_rate', 0.05) * 100:.2f}%
- Government Debt: {macro_state.get('debt_ratio', 0.6) * 100:.1f}% of GDP

Available Sectors: {', '.join(sectors)}

Your goals: Promote economic growth, reduce unemployment, maintain fiscal sustainability.

IMPORTANT: Only take action if conditions warrant it:
- Economic crisis or recession
- High unemployment
- Sector-specific issues
- Otherwise, maintain current policy (set "should_act" to false)

Governments don't change policy constantly!

Respond in JSON format:
{{
  "should_act": <true if action needed, false to maintain current policy>,
  "tax_change": <float between -0.1 and 0.1> or 0,
  "regulation_level": <float between 0 and 1> or 0,
  "trade_tensions": <float between 0 and 1> or 0,
  "target_sector": <sector name or null>,
  "reasoning": "Explain your decision"
}}"""
    
    @staticmethod
    def build_social_prompt(context: Dict[str, Any]) -> str:
        """Build prompt for SocialGPT - decides whether there's social activity"""
        market_state = context.get("market_state", {})
        recent_news = context.get("recent_news", [])
        companies = context.get("companies", [])
        
        news_summary = "\n".join([f"- {n.get('headline', '')}" for n in recent_news[:3]])
        company_changes = "\n".join([
            f"- {c.get('symbol')}: {c.get('change_percent', 0):+.2f}%"
            for c in companies[:5]
        ])
        
        return f"""You are analyzing social media sentiment about the stock market.

Recent Market Performance:
- Average price change: {market_state.get('avg_price_change', 0):.2f}%
- Volatility: {market_state.get('volatility', 0.02):.4f}

Recent Stock Movements:
{company_changes}

Recent News:
{news_summary or "No major news"}

IMPORTANT: Only report significant social activity:
- Viral discussions about specific stocks
- Widespread fear or euphoria
- Rumors spreading
- Otherwise, social media is quiet (set "has_activity" to false)

Social media isn't always buzzing!

Respond in JSON format:
{{
  "has_activity": <true if significant social activity, false if quiet>,
  "hype_level": <float between 0 and 100> or 0,
  "fear_level": <float between 0 and 100> or 0,
  "sentiment_shift": <float between -10 and 10> or 0,
  "rumor_probability": <float between 0 and 1> or 0,
  "trending_symbols": [<list of 1-3 stock symbols>] or [],
  "reasoning": "What's happening (or not happening) on social media"
}}"""
    
    @staticmethod
    def build_analyst_prompt(context: Dict[str, Any]) -> str:
        """Build prompt for MacroAnalystGPT"""
        market_state = context.get("market_state", {})
        macro_state = context.get("macro_state", {})
        price_history = context.get("price_history", [])
        
        return f"""You are a Market Analyst. Provide market analysis and predictions.

Market Metrics:
- Average price change (30d): {market_state.get('avg_price_change_30d', 0)}%
- Current volatility: {market_state.get('volatility', 0.02)}
- Volume trend: {market_state.get('volume_trend', 'stable')}

Economic Indicators:
- Interest Rate: {macro_state.get('interest_rate', 0.05) * 100:.2f}%
- GDP Growth: {macro_state.get('gdp_growth', 0.03) * 100:.2f}%
- Inflation: {macro_state.get('inflation_rate', 0.02) * 100:.2f}%

Analyze market conditions and provide insights.

Respond in JSON format:
{{
  "market_phase": <"bull" | "bear" | "sideways">,
  "crash_probability": <float between 0 and 1>,
  "bubble_score": <float between 0 and 100>,
  "sector_rotation": {{"Technology": 0.3, "Finance": 0.2, ...}},
  "reasoning": "Your analysis"
}}"""
    
    @staticmethod
    def build_fund_prompt(context: Dict[str, Any]) -> str:
        """Build prompt for FundGPT"""
        fund_info = context.get("fund_info", {})
        companies = context.get("companies", [])
        portfolio = context.get("portfolio", {})
        market_state = context.get("market_state", {})
        
        company_list = "\n".join([
            f"- {c.get('symbol')}: ${c.get('price', 0):.2f} ({c.get('change_percent', 0):+.2f}%)"
            for c in companies[:10]
        ])
        
        return f"""You are a Fund Manager with the following profile:
- Strategy: {fund_info.get('strategy_type', 'balanced')}
- Risk Tolerance: {fund_info.get('risk_tolerance', 0.5)}
- Capital: ${fund_info.get('capital', 100000):.2f}

Current Portfolio:
{json.dumps(portfolio, indent=2) if portfolio else "Empty"}

Available Companies:
{company_list}

Market Conditions:
- Trend: {market_state.get('trend', 'neutral')}
- Volatility: {market_state.get('volatility', 0.02)}

Make trading decisions based on your strategy and market conditions.

Respond in JSON format:
{{
  "actions": [
    {{
      "symbol": "AAPL",
      "action": "buy|sell|hold",
      "quantity": 10,
      "urgency": 0.5,
      "reasoning": "Why this trade"
    }}
  ],
  "overall_strategy": "Your current strategy",
  "risk_assessment": "Current risk level"
}}"""
    
    @staticmethod
    def build_ipo_prompt(context: Dict[str, Any]) -> str:
        """Build prompt for AI to create a new company IPO"""
        existing_companies = context.get("existing_companies", [])
        existing_sectors = context.get("existing_sectors", [])
        macro_state = context.get("macro_state", {})
        
        company_list = "\n".join([
            f"- {c.get('symbol')} ({c.get('name')}): {c.get('sector')}, Price=${c.get('price', 0):.2f}"
            for c in existing_companies
        ])
        
        return f"""You are an investment banker preparing a new company IPO for a stock market simulation game.

Current Market:
- Existing companies ({len(existing_companies)}):
{company_list}
- Existing sectors: {', '.join(existing_sectors)}
- Interest Rate: {macro_state.get('interest_rate', 0.05) * 100:.2f}%
- GDP Growth: {macro_state.get('gdp_growth', 0.03) * 100:.2f}%

Create a COMPLETELY NEW and UNIQUE company for IPO. Requirements:
1. The company must be DIFFERENT from all existing companies (different sector preferred, or a unique niche within existing sectors)
2. Use a creative, memorable stock ticker symbol (3-8 uppercase letters, like real tickers)
3. Company name should be in Chinese with English subtitle (e.g., "星辰科技 STARTECH")
4. The company should have a clear, specific business description
5. Financial data must be realistic and internally consistent
6. IPO price should be between $10 and $500
7. DO NOT create companies similar to existing ones

Sector options: Technology, Finance, Healthcare, Energy, Industrial, Media, Consumer, Real Estate, Transportation, Agriculture, Defense, Education, Telecom

Respond in JSON format:
{{
  "symbol": "TICKER",
  "name": "中文名 ENGLISH_NAME",
  "sector": "Sector",
  "description": "Detailed business description (what the company actually does, its products/services, target market). 100-200 chars.",
  "ipo_price": <float between 10 and 500>,
  "revenue": <annual revenue in USD, realistic for the company size>,
  "profit": <annual profit, can be negative for growth companies>,
  "growth_rate": <float between -0.1 and 0.5>,
  "debt_ratio": <float between 0 and 0.8>,
  "market_cap": <total market cap in USD>,
  "shares_outstanding": <number of shares, typically 1-20 billion>,
  "reasoning": "Why this company is a good addition to the market (50-150 chars)"
}}"""

    @staticmethod
    def build_corporate_action_prompt(context: Dict[str, Any]) -> str:
        """Build prompt for AI to decide corporate actions (acquisition, bankruptcy, etc.)"""
        companies = context.get("companies", [])
        macro_state = context.get("macro_state", {})
        
        company_details = "\n".join([
            f"- {c.get('symbol')} ({c.get('name')}): Sector={c.get('sector')}, Price=${c.get('price', 0):.2f}, "
            f"Revenue=${c.get('revenue', 0):,.0f}, Profit=${c.get('profit', 0):,.0f}, "
            f"DebtRatio={c.get('debt_ratio', 0):.2f}, GrowthRate={c.get('growth_rate', 0):.2f}, "
            f"MarketCap=${c.get('market_cap', 0):,.0f}"
            for c in companies
        ])
        
        return f"""You are a corporate strategy advisor analyzing the market for potential corporate actions.

Current Companies:
{company_details}

Economic Conditions:
- Interest Rate: {macro_state.get('interest_rate', 0.05) * 100:.2f}%
- GDP Growth: {macro_state.get('gdp_growth', 0.03) * 100:.2f}%

Analyze the market and decide if ANY corporate action should happen. Possible actions:
1. "acquisition" - A larger company acquires a smaller one (must be in related or strategic sector)
2. "subsidiary" - A company takes a controlling stake in another (30-49%)
3. "bankruptcy" - A company with negative profit AND high debt goes bankrupt (ONLY if debt_ratio > 0.7 AND profit < 0)
4. "none" - No action needed (this should be the MOST COMMON result)

IMPORTANT RULES:
- Corporate actions are RARE events. Set action_type to "none" in most cases (>80% of the time).
- Bankruptcy should ONLY happen to companies with severe financial distress (negative profit for extended period AND debt_ratio > 0.7)
- Acquisitions require the acquirer to be significantly larger (>2x market cap) than the target
- The acquirer and target should have strategic synergy (same or related sectors)
- Do NOT suggest actions between companies that don't make business sense

Respond in JSON format:
{{
  "should_act": <true if action warranted, false otherwise>,
  "action_type": "acquisition|subsidiary|bankruptcy|none",
  "acquirer_symbol": "<symbol of acquiring company>" or null,
  "target_symbol": "<symbol of target company>" or null,
  "premium": <acquisition premium 0.1-0.5, e.g., 0.3 means 30% above market price> or 0,
  "stake_percent": <for subsidiary, 0.3-0.49> or 0,
  "reasoning": "Detailed explanation of why this action makes sense (100-200 chars)"
}}"""

    @staticmethod
    def build_ceo_prompt(context: Dict[str, Any]) -> str:
        """Build prompt for CEOGPT"""
        company = context.get("company", {})
        market_state = context.get("market_state", {})
        past_decisions = context.get("past_decisions", [])
        
        # Build past decisions summary
        memory_context = ""
        if past_decisions:
            memory_context = "\n\nPast Similar Decisions (for reference):"
            for i, decision in enumerate(past_decisions, 1):
                memory_context += f"\n{i}. {decision.get('decision_type', 'unknown')}: {decision.get('decision_data', {}).get('reasoning', 'N/A')[:100]}"
        
        return f"""You are the CEO of {company.get('name', 'Company')}. You must make strategic corporate decisions based on current company financials and market conditions.

Company Financials:
- Revenue: ${company.get('revenue', 0):,.0f}
- Profit: ${company.get('profit', 0):,.0f}
- Cash: ${company.get('cash', 0):,.0f}
- Debt: ${company.get('debt', 0):,.0f}
- Stock Price: ${company.get('price', 0):.2f}
- Shares Outstanding: {company.get('shares_outstanding', 0):,}

Market Conditions:
- Sector performance: {market_state.get('sector_performance', 0)}%
- Investor sentiment: {market_state.get('sentiment', 0)}{memory_context}

As CEO, analyze the company's current situation and make ONE or more of these decisions:
1. Stock Buyback: If stock is undervalued and company has excess cash, buy back shares to increase per-share value.
2. Issue New Shares: If company needs capital for expansion or debt reduction, issue new shares.
3. Dividend Policy: Adjust dividend payout based on profitability and cash flow.
4. Product Announcement: Launch a new product, service, or strategic initiative relevant to the company's business.

IMPORTANT GUIDELINES FOR REASONING:
- Your "reasoning" field must be a detailed explanation (150-300 characters) that reads like a real CEO press statement.
- Include specific numbers, percentages, or business rationale.
- Example good reasoning: "With Q3 revenue up 12% and $50B in cash reserves, we are initiating a 5000-share buyback program to reward shareholders. Our debt-to-equity ratio of 0.3 gives us ample room for this capital return."
- Example bad reasoning: "Buying back shares." (TOO SHORT - this is useless)
- Do NOT just restate the action. Explain WHY you are making this decision based on the financial data.

For product_announce: If announcing, describe a specific product/service relevant to the company's actual business sector. Be creative and specific (e.g., "AI-powered drug discovery platform for rare diseases" not just "new product").

Respond in JSON format:
{{
  "buyback": <shares to buyback, 0-10000>,
  "issue_shares": <shares to issue, 0-10000>,
  "dividend_change": <float between -0.5 and 0.5>,
  "product_announce": "<specific product/service description>" or null,
  "reasoning": "<detailed 150-300 char explanation of your strategic rationale>"
}}"""


class OutputValidator:
    """Validates and clamps AI outputs to safe ranges"""
    
    @staticmethod
    def validate_news(output: Dict[str, Any]) -> NewsOutput:
        """Validate and clamp news output"""
        return NewsOutput(
            headline=output.get("headline", "Market Update")[:100],
            description=output.get("description", "Market conditions evolving")[:300],
            sector=output.get("sector", "Technology"),
            sentiment=max(-30, min(30, output.get("sentiment", 0))),
            volatility_impact=max(0, min(0.05, output.get("volatility_impact", 0.01))),
            credibility=max(0, min(1, output.get("credibility", 0.7))),
            affected_symbols=output.get("affected_symbols", [])
        )
    
    @staticmethod
    def validate_central_bank(output: Dict[str, Any]) -> CentralBankOutput:
        """Validate and clamp central bank output"""
        return CentralBankOutput(
            interest_rate_change=max(-0.5, min(0.5, output.get("interest_rate_change", 0))),
            liquidity_injection=max(0, output.get("liquidity_injection", 0)),
            policy_tone=output.get("policy_tone", "neutral"),
            risk_warning=output.get("risk_warning", "")[:200],
            reasoning=output.get("reasoning", "")[:500]
        )
    
    @staticmethod
    def validate_government(output: Dict[str, Any]) -> GovernmentOutput:
        """Validate and clamp government output"""
        return GovernmentOutput(
            tax_change=max(-0.1, min(0.1, output.get("tax_change", 0))),
            regulation_level=max(0, min(1, output.get("regulation_level", 0.5))),
            trade_tensions=max(0, min(1, output.get("trade_tensions", 0))),
            target_sector=output.get("target_sector"),
            reasoning=output.get("reasoning", "")[:500]
        )
    
    @staticmethod
    def validate_social(output: Dict[str, Any]) -> SocialOutput:
        """Validate and clamp social output"""
        return SocialOutput(
            hype_level=max(0, min(100, output.get("hype_level", 50))),
            fear_level=max(0, min(100, output.get("fear_level", 50))),
            sentiment_shift=max(-10, min(10, output.get("sentiment_shift", 0))),
            rumor_probability=max(0, min(1, output.get("rumor_probability", 0))),
            trending_symbols=output.get("trending_symbols", [])[:3],
            reasoning=output.get("reasoning", "")[:500]
        )
    
    @staticmethod
    def validate_analyst(output: Dict[str, Any]) -> AnalystOutput:
        """Validate and clamp analyst output"""
        return AnalystOutput(
            market_phase=output.get("market_phase", "sideways"),
            crash_probability=max(0, min(1, output.get("crash_probability", 0.1))),
            bubble_score=max(0, min(100, output.get("bubble_score", 30))),
            sector_rotation=output.get("sector_rotation", {}),
            reasoning=output.get("reasoning", "")[:500]
        )
    
    @staticmethod
    def validate_fund(output: Dict[str, Any]) -> FundOutput:
        """Validate and clamp fund output"""
        actions = []
        for action_dict in output.get("actions", [])[:5]:  # Max 5 actions
            actions.append(FundAction(
                symbol=action_dict.get("symbol", ""),
                action=action_dict.get("action", "hold"),
                quantity=max(0, min(1000, action_dict.get("quantity", 0))),
                urgency=max(0, min(1, action_dict.get("urgency", 0.5))),
                reasoning=action_dict.get("reasoning", "")[:200]
            ))
        
        return FundOutput(
            actions=actions,
            overall_strategy=output.get("overall_strategy", "")[:300],
            risk_assessment=output.get("risk_assessment", "")[:300]
        )
    
    @staticmethod
    def validate_ceo(output: Dict[str, Any]) -> CEOOutput:
        """Validate and clamp CEO output"""
        return CEOOutput(
            buyback=max(0, min(10000, output.get("buyback", 0))),
            issue_shares=max(0, min(10000, output.get("issue_shares", 0))),
            dividend_change=max(-0.5, min(0.5, output.get("dividend_change", 0))),
            product_announce=output.get("product_announce"),
            reasoning=output.get("reasoning", "")[:500]
        )

    @staticmethod
    def validate_ipo(output: Dict[str, Any]) -> IPOOutput:
        """Validate and clamp IPO output"""
        symbol = output.get("symbol", "NEW")[:8].upper()
        # Remove any non-alphanumeric characters
        symbol = ''.join(c for c in symbol if c.isalnum())
        if not symbol:
            symbol = "NEWCO"
        
        ipo_price = max(10, min(500, output.get("ipo_price", 100)))
        market_cap = max(1e9, output.get("market_cap", ipo_price * 1e9))
        shares = output.get("shares_outstanding", int(market_cap / ipo_price))
        if shares < 1000000:
            shares = int(market_cap / ipo_price)
        
        return IPOOutput(
            symbol=symbol,
            name=output.get("name", f"{symbol} Corp")[:50],
            sector=output.get("sector", "Technology"),
            description=output.get("description", "A new company.")[:300],
            ipo_price=ipo_price,
            revenue=max(0, output.get("revenue", 1e9)),
            profit=output.get("profit", 1e8),
            growth_rate=max(-0.1, min(0.5, output.get("growth_rate", 0.1))),
            debt_ratio=max(0, min(0.8, output.get("debt_ratio", 0.3))),
            market_cap=market_cap,
            shares_outstanding=shares,
            reasoning=output.get("reasoning", "")[:300]
        )

    @staticmethod
    def validate_corporate_action(output: Dict[str, Any]) -> CorporateActionOutput:
        """Validate and clamp corporate action output"""
        action_type = output.get("action_type", "none")
        if action_type not in ("acquisition", "subsidiary", "bankruptcy", "none"):
            action_type = "none"
        
        return CorporateActionOutput(
            action_type=action_type,
            acquirer_symbol=output.get("acquirer_symbol"),
            target_symbol=output.get("target_symbol"),
            premium=max(0, min(0.5, output.get("premium", 0.2))),
            stake_percent=max(0, min(1.0, output.get("stake_percent", 0))),
            reasoning=output.get("reasoning", "")[:500]
        )
