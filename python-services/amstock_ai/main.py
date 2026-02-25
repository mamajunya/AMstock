"""FastAPI main application"""

from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from typing import List, Optional, Dict, Any
import os
from dotenv import load_dotenv

from amstock_ai.engines import EconomyEngine, MacroEngine, EventEngine
from amstock_ai.models import Company, MacroState, Policy
from amstock_ai.ai.orchestrator import AIOrchestrator, AIRequest
from amstock_ai.ai.agents import (
    AgentPromptBuilder, OutputValidator,
    NewsOutput, CentralBankOutput, GovernmentOutput,
    SocialOutput, AnalystOutput, FundOutput, CEOOutput,
    IPOOutput, CorporateActionOutput
)
from amstock_ai.memory import VectorMemory

# Load environment variables
load_dotenv()

# Create FastAPI app
app = FastAPI(
    title="AMstock AI Services",
    description="AI and Economy Services for AMstock Game",
    version="0.1.0",
)

# Add CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Initialize engines
economy_engine = EconomyEngine()
macro_engine = MacroEngine()
event_engine = EventEngine()

# Initialize AI orchestrator (if API key available)
ai_orchestrator = None
openai_api_key = os.getenv("OPENAI_API_KEY")
openai_api_base = os.getenv("OPENAI_API_BASE", "https://api.openai.com/v1")

if openai_api_key and openai_api_key != "your_api_key_here":
    import logging
    logger = logging.getLogger("uvicorn")
    logger.info(f"Initializing AI with base URL: {openai_api_base}")
    ai_orchestrator = AIOrchestrator(
        api_key=openai_api_key,
        api_base=openai_api_base,
        model=os.getenv("OPENAI_MODEL", "gpt-3.5-turbo"),
        max_calls_per_minute=int(os.getenv("MAX_AI_CALLS_PER_MINUTE", "10")),
        skip_ssl_verify=os.getenv("OPENAI_SKIP_SSL_VERIFY", "false").lower() == "true",
    )
    logger.info(f"AI Orchestrator initialized with model: {os.getenv('OPENAI_MODEL', 'gpt-3.5-turbo')}")
else:
    import logging
    logger = logging.getLogger("uvicorn")
    logger.warning("AI Orchestrator disabled: No valid API key provided")

# Initialize Translation orchestrator (separate from main AI)
translation_orchestrator = None
translation_api_key = os.getenv("TRANSLATION_API_KEY") or openai_api_key
translation_api_base = os.getenv("TRANSLATION_API_BASE") or openai_api_base
translation_model = os.getenv("TRANSLATION_MODEL") or os.getenv("OPENAI_MODEL", "gpt-3.5-turbo")
translation_max_calls = os.getenv("TRANSLATION_MAX_CALLS_PER_MINUTE") or os.getenv("MAX_AI_CALLS_PER_MINUTE", "10")
translation_skip_ssl = os.getenv("TRANSLATION_SKIP_SSL_VERIFY") or os.getenv("OPENAI_SKIP_SSL_VERIFY", "false")

if translation_api_key and translation_api_key != "your_api_key_here":
    import logging
    logger = logging.getLogger("uvicorn")
    logger.info(f"Initializing Translation AI with base URL: {translation_api_base}")
    translation_orchestrator = AIOrchestrator(
        api_key=translation_api_key,
        api_base=translation_api_base,
        model=translation_model,
        max_calls_per_minute=int(translation_max_calls),
        skip_ssl_verify=translation_skip_ssl.lower() == "true",
    )
    logger.info(f"Translation Orchestrator initialized with model: {translation_model}")
else:
    import logging
    logger = logging.getLogger("uvicorn")
    logger.warning("Translation Orchestrator disabled: No valid API key provided")

# Initialize Vector Memory for CEO decisions
vector_memory = None
qdrant_url = os.getenv("QDRANT_URL", "http://localhost:6333")
try:
    vector_memory = VectorMemory(qdrant_url=qdrant_url)
    import logging
    logger = logging.getLogger("uvicorn")
    logger.info(f"Vector Memory initialized with Qdrant at: {qdrant_url}")
except Exception as e:
    import logging
    logger = logging.getLogger("uvicorn")
    logger.warning(f"Vector Memory disabled: {e}")


# Request/Response models
class CompanyCreate(BaseModel):
    symbol: str
    name: str
    sector: str
    intrinsic_value: float
    revenue: float
    profit: float
    debt: float
    cash: float
    assets: float


class AIRequestModel(BaseModel):
    agent_id: str
    prompt: str
    context: dict
    priority: int = 5


# Health check
@app.get("/health")
async def health_check():
    """Health check endpoint"""
    return {
        "status": "healthy",
        "ai_enabled": ai_orchestrator is not None,
        "translation_enabled": translation_orchestrator is not None,
        "vector_memory_enabled": vector_memory is not None,
        "companies": len(economy_engine.companies),
    }


# Economy endpoints
@app.post("/economy/companies")
async def create_company(company_data: CompanyCreate):
    """Create a new company"""
    company = Company(
        symbol=company_data.symbol,
        name=company_data.name,
        sector=company_data.sector,
        intrinsic_value=company_data.intrinsic_value,
        fair_price=company_data.intrinsic_value,
        display_price=company_data.intrinsic_value,
        opening_price=company_data.intrinsic_value,
        revenue=company_data.revenue,
        profit=company_data.profit,
        debt=company_data.debt,
        cash=company_data.cash,
        assets=company_data.assets,
    )
    
    economy_engine.add_company(company)
    return company


@app.get("/economy/companies")
async def get_companies():
    """Get all companies"""
    return economy_engine.get_all_companies()


@app.get("/economy/companies/{symbol}")
async def get_company(symbol: str):
    """Get a specific company"""
    company = economy_engine.get_company(symbol)
    if not company:
        raise HTTPException(status_code=404, detail="Company not found")
    return company


@app.post("/economy/day-cycle")
async def run_day_cycle():
    """Run daily cycle"""
    economy_engine.on_day_cycle()
    return {"status": "completed"}


@app.post("/economy/week-cycle")
async def run_week_cycle():
    """Run weekly cycle"""
    economy_engine.on_week_cycle()
    return {"status": "completed"}


# Macro endpoints
@app.get("/macro/state")
async def get_macro_state():
    """Get macro state"""
    return macro_engine.get_state()


@app.post("/macro/tick")
async def run_macro_tick():
    """Run macro tick"""
    macro_engine.on_macro_tick()
    return {"status": "completed"}


@app.post("/macro/cycle-tick")
async def run_cycle_tick():
    """Run cycle tick"""
    macro_engine.on_cycle_tick()
    return {"status": "completed"}


@app.post("/macro/policies")
async def apply_policy(policy: Policy):
    """Apply a policy"""
    macro_engine.apply_policy(policy)
    return {"status": "applied"}


# Event endpoints
@app.post("/events/generate")
async def generate_event(
    event_type: str,
    symbols: Optional[List[str]] = None,
    sectors: Optional[List[str]] = None,
):
    """Generate a random event"""
    event = event_engine.generate_random_event(
        event_type,
        symbols or [],
        sectors or [],
    )
    
    # Apply modifiers to affected companies
    if event.affected_symbols:
        modifier = event_engine.create_modifier_from_event(event)
        for symbol in event.affected_symbols:
            economy_engine.apply_event_modifier(symbol, modifier)
    
    return event


@app.get("/events/recent")
async def get_recent_events(hours: int = 24):
    """Get recent events"""
    return event_engine.get_recent_events(hours)


# AI endpoints
@app.post("/ai/request")
async def submit_ai_request(request: AIRequestModel):
    """Submit an AI request"""
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    ai_request = AIRequest(
        agent_id=request.agent_id,
        prompt=request.prompt,
        context=request.context,
        priority=request.priority,
    )
    
    response = await ai_orchestrator.submit_request(ai_request)
    
    if response is None:
        return {"status": "queued", "message": "Request queued due to rate limit"}
    
    return response


@app.post("/ai/process-queue")
async def process_ai_queue():
    """Process queued AI requests"""
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    await ai_orchestrator.process_queue()
    return {"status": "completed", "queue_size": len(ai_orchestrator.request_queue)}


# New AI Agent Endpoints
@app.post("/ai/news/generate")
async def generate_news(context: Dict[str, Any]):
    """Generate news using AI"""
    import logging
    logger = logging.getLogger("uvicorn")
    
    if not ai_orchestrator:
        logger.error("AI orchestrator not initialized")
        raise HTTPException(status_code=503, detail="AI service not available")
    
    try:
        logger.info(f"Generating news with context: {context}")
        prompt = AgentPromptBuilder.build_news_prompt(context)
        logger.info(f"Built prompt: {prompt[:100]}...")
        
        ai_request = AIRequest(
            agent_id="news",
            prompt=prompt,
            context=context,
            priority=7,
        )
        
        response = await ai_orchestrator.submit_request(ai_request)
        logger.info(f"Got response: {response}")
        
        if response and response.parsed_output:
            validated = OutputValidator.validate_news(response.parsed_output)
            logger.info(f"Validated output: {validated}")
            return {
                "success": True,
                "output": validated.__dict__,
                "raw_response": response.content
            }
        
        error_msg = "No response" if not response else f"No parsed output. Raw: {response.content[:200]}"
        logger.error(f"Failed to generate news: {error_msg}")
        return {"success": False, "error": error_msg}
    except Exception as e:
        logger.exception(f"Exception in generate_news: {e}")
        return {"success": False, "error": str(e)}


@app.post("/ai/central-bank/decide")
async def central_bank_decide(context: Dict[str, Any]):
    """Central bank policy decision"""
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    prompt = AgentPromptBuilder.build_central_bank_prompt(context)
    
    ai_request = AIRequest(
        agent_id="central_bank",
        prompt=prompt,
        context=context,
        priority=9,
    )
    
    response = await ai_orchestrator.submit_request(ai_request)
    
    if response and response.parsed_output:
        validated = OutputValidator.validate_central_bank(response.parsed_output)
        return {
            "success": True,
            "output": validated.__dict__,
            "raw_response": response.content
        }
    
    return {"success": False, "error": "Failed to get central bank decision"}


@app.post("/ai/government/decide")
async def government_decide(context: Dict[str, Any]):
    """Government policy decision"""
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    prompt = AgentPromptBuilder.build_government_prompt(context)
    
    ai_request = AIRequest(
        agent_id="government",
        prompt=prompt,
        context=context,
        priority=8,
    )
    
    response = await ai_orchestrator.submit_request(ai_request)
    
    if response and response.parsed_output:
        validated = OutputValidator.validate_government(response.parsed_output)
        return {
            "success": True,
            "output": validated.__dict__,
            "raw_response": response.content
        }
    
    return {"success": False, "error": "Failed to get government decision"}


@app.post("/ai/social/analyze")
async def social_analyze(context: Dict[str, Any]):
    """Analyze social sentiment"""
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    prompt = AgentPromptBuilder.build_social_prompt(context)
    
    ai_request = AIRequest(
        agent_id="social",
        prompt=prompt,
        context=context,
        priority=6,
    )
    
    response = await ai_orchestrator.submit_request(ai_request)
    
    if response and response.parsed_output:
        validated = OutputValidator.validate_social(response.parsed_output)
        return {
            "success": True,
            "output": validated.__dict__,
            "raw_response": response.content
        }
    
    return {"success": False, "error": "Failed to analyze social sentiment"}


@app.post("/ai/analyst/analyze")
async def analyst_analyze(context: Dict[str, Any]):
    """Market analyst analysis"""
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    prompt = AgentPromptBuilder.build_analyst_prompt(context)
    
    ai_request = AIRequest(
        agent_id="analyst",
        prompt=prompt,
        context=context,
        priority=7,
    )
    
    response = await ai_orchestrator.submit_request(ai_request)
    
    if response and response.parsed_output:
        validated = OutputValidator.validate_analyst(response.parsed_output)
        return {
            "success": True,
            "output": validated.__dict__,
            "raw_response": response.content
        }
    
    return {"success": False, "error": "Failed to get analyst analysis"}


@app.post("/ai/fund/decide")
async def fund_decide(context: Dict[str, Any]):
    """Fund manager trading decision"""
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    prompt = AgentPromptBuilder.build_fund_prompt(context)
    
    ai_request = AIRequest(
        agent_id="fund",
        prompt=prompt,
        context=context,
        priority=6,
    )
    
    response = await ai_orchestrator.submit_request(ai_request)
    
    if response and response.parsed_output:
        validated = OutputValidator.validate_fund(response.parsed_output)
        return {
            "success": True,
            "output": {
                "actions": [action.__dict__ for action in validated.actions],
                "overall_strategy": validated.overall_strategy,
                "risk_assessment": validated.risk_assessment
            },
            "raw_response": response.content
        }
    
    return {"success": False, "error": "Failed to get fund decision"}


@app.post("/ai/ceo/decide")
async def ceo_decide(context: Dict[str, Any]):
    """CEO strategic decision with memory"""
    import logging
    logger = logging.getLogger("uvicorn")
    
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    company = context.get("company", {})
    company_symbol = company.get("symbol", "UNKNOWN")
    
    # Recall similar past decisions from vector memory
    past_decisions = []
    if vector_memory:
        try:
            current_situation = f"Price: ${company.get('price', 0):.2f}, Profit: ${company.get('profit', 0):,.0f}"
            past_decisions = vector_memory.recall_similar_decisions(
                company_symbol=company_symbol,
                current_context=current_situation,
                limit=3
            )
            logger.info(f"Recalled {len(past_decisions)} past decisions for {company_symbol}")
        except Exception as e:
            logger.warning(f"Failed to recall past decisions: {e}")
    
    # Add past decisions to context
    if past_decisions:
        context["past_decisions"] = past_decisions
    
    prompt = AgentPromptBuilder.build_ceo_prompt(context)
    
    ai_request = AIRequest(
        agent_id="ceo",
        prompt=prompt,
        context=context,
        priority=5,
    )
    
    response = await ai_orchestrator.submit_request(ai_request)
    
    if response and response.parsed_output:
        validated = OutputValidator.validate_ceo(response.parsed_output)
        
        # Store decision in vector memory
        if vector_memory:
            try:
                decision_data = {
                    "buyback": validated.buyback,
                    "issue_shares": validated.issue_shares,
                    "dividend_change": validated.dividend_change,
                    "product_announce": validated.product_announce,
                    "reasoning": validated.reasoning,
                }
                
                # Determine decision type
                decision_type = "no_action"
                if validated.buyback > 0:
                    decision_type = "buyback"
                elif validated.issue_shares > 0:
                    decision_type = "issue_shares"
                elif validated.dividend_change != 0:
                    decision_type = "dividend_change"
                elif validated.product_announce:
                    decision_type = "product_announce"
                
                vector_memory.store_decision(
                    company_symbol=company_symbol,
                    decision_type=decision_type,
                    decision_data=decision_data
                )
                logger.info(f"Stored CEO decision for {company_symbol}: {decision_type}")
            except Exception as e:
                logger.warning(f"Failed to store decision: {e}")
        
        return {
            "success": True,
            "output": validated.__dict__,
            "raw_response": response.content,
            "used_memory": len(past_decisions) > 0
        }
    
    return {"success": False, "error": "Failed to get CEO decision"}


class TranslateRequest(BaseModel):
    text: str
    target_language: str = "zh"  # Default to Chinese


@app.post("/ai/ipo/generate")
async def generate_ipo(context: Dict[str, Any]):
    """Generate a new company IPO using AI"""
    import logging
    logger = logging.getLogger("uvicorn")
    
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    try:
        prompt = AgentPromptBuilder.build_ipo_prompt(context)
        
        ai_request = AIRequest(
            agent_id="ipo",
            prompt=prompt,
            context=context,
            priority=5,
        )
        
        response = await ai_orchestrator.submit_request(ai_request)
        
        if response and response.parsed_output:
            validated = OutputValidator.validate_ipo(response.parsed_output)
            return {
                "success": True,
                "output": validated.__dict__,
                "raw_response": response.content
            }
        
        error_msg = "No response" if not response else f"No parsed output. Raw: {response.content[:200] if response.content else 'empty'}"
        logger.error(f"Failed to generate IPO: {error_msg}")
        return {"success": False, "error": error_msg}
    except Exception as e:
        logger.exception(f"Exception in generate_ipo: {e}")
        return {"success": False, "error": str(e)}


@app.post("/ai/corporate-action/decide")
async def corporate_action_decide(context: Dict[str, Any]):
    """Decide corporate actions (acquisition, bankruptcy, etc.)"""
    import logging
    logger = logging.getLogger("uvicorn")
    
    if not ai_orchestrator:
        raise HTTPException(status_code=503, detail="AI service not available")
    
    try:
        prompt = AgentPromptBuilder.build_corporate_action_prompt(context)
        
        ai_request = AIRequest(
            agent_id="corporate_action",
            prompt=prompt,
            context=context,
            priority=6,
        )
        
        response = await ai_orchestrator.submit_request(ai_request)
        
        if response and response.parsed_output:
            validated = OutputValidator.validate_corporate_action(response.parsed_output)
            return {
                "success": True,
                "output": validated.__dict__,
                "raw_response": response.content
            }
        
        error_msg = "No response" if not response else f"No parsed output"
        return {"success": False, "error": error_msg}
    except Exception as e:
        logger.exception(f"Exception in corporate_action_decide: {e}")
        return {"success": False, "error": str(e)}


@app.post("/ai/translate")
async def translate_text(request: TranslateRequest):
    """Translate text to target language using dedicated translation orchestrator"""
    import logging
    import json as json_module
    logger = logging.getLogger("uvicorn")
    
    # Use translation orchestrator if available, otherwise fall back to main AI
    orchestrator = translation_orchestrator if translation_orchestrator else ai_orchestrator
    
    if not orchestrator:
        logger.error("No orchestrator available for translation")
        raise HTTPException(status_code=503, detail="Translation service not available")
    
    try:
        logger.info(f"Translating text to {request.target_language}: {request.text[:100]}...")
        
        # Build translation prompt - Explicit instructions to avoid JSON
        prompt = f"""你是一个专业翻译。请将下面的英文翻译成中文。

重要：只返回翻译后的中文文本，不要添加任何JSON格式、引号、代码块或其他格式。

英文原文：
{request.text}

中文翻译："""
        
        ai_request = AIRequest(
            agent_id="translator",
            prompt=prompt,
            context={"text": request.text, "target": request.target_language},
            priority=8,  # High priority for translations
        )
        
        response = await orchestrator.submit_request(ai_request)
        logger.info(f"Translation response: {response}")
        
        if response and response.content:
            # Extract translated text (remove any JSON formatting if present)
            translated = response.content.strip()
            
            # Remove newlines and extra whitespace first
            translated_clean = translated.replace('\n', ' ').replace('\r', ' ')
            
            # Try to parse as JSON if it looks like JSON
            if translated_clean.startswith('{') or translated_clean.startswith('['):
                try:
                    # First try to parse as JSON
                    parsed = json_module.loads(translated_clean)
                    # Extract the actual translation from various possible keys
                    if isinstance(parsed, dict):
                        translated = parsed.get('translation') or parsed.get('translated_text') or parsed.get('text') or str(parsed)
                    logger.info(f"Extracted from JSON: {translated[:100]}...")
                except Exception as e:
                    logger.warning(f"Failed to parse JSON: {e}, trying regex extraction")
                    # If JSON parsing fails, try regex to extract translation value
                    import re
                    match = re.search(r'"translation"\s*:\s*"([^"]+)"', translated_clean)
                    if not match:
                        match = re.search(r'"translated_text"\s*:\s*"([^"]+)"', translated_clean)
                    if match:
                        translated = match.group(1)
                        logger.info(f"Extracted via regex: {translated[:100]}...")
            
            # Remove quotes if the response is wrapped in quotes
            translated = translated.strip()
            if translated.startswith('"') and translated.endswith('"'):
                translated = translated[1:-1]
            
            # Remove any remaining extra spaces
            translated = ' '.join(translated.split())
            
            logger.info(f"Final translated text: {translated[:100]}...")
            return {
                "success": True,
                "translated_text": translated,
                "original_text": request.text,
                "using_dedicated_translator": translation_orchestrator is not None
            }
        
        error_msg = "No response from AI"
        logger.error(f"Failed to translate: {error_msg}")
        return {"success": False, "error": error_msg}
    except Exception as e:
        logger.exception(f"Exception in translate_text: {e}")
        return {"success": False, "error": str(e)}


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
