"""AI Orchestrator - Manages LLM calls and rate limiting"""

import asyncio
from datetime import datetime, timedelta
from typing import Dict, List, Optional, Any
from pydantic import BaseModel
import json
import ssl
import certifi

from langchain_openai import ChatOpenAI
from langchain.schema import HumanMessage, SystemMessage


class AIRequest(BaseModel):
    """AI request"""
    agent_id: str
    prompt: str
    context: dict
    priority: int = 5  # 1-10, higher is more important
    timestamp: datetime = datetime.utcnow()


class AIResponse(BaseModel):
    """AI response"""
    agent_id: str
    content: str
    parsed_output: Optional[dict] = None
    timestamp: datetime = datetime.utcnow()
    tokens_used: int = 0


class AIRateController:
    """Controls AI call rate and prioritization"""
    
    def __init__(self, max_calls_per_minute: int = 10):
        self.max_calls_per_minute = max_calls_per_minute
        self.call_history: List[datetime] = []
        self.cache: Dict[str, AIResponse] = {}
        self.cache_ttl = timedelta(minutes=5)
    
    def can_make_call(self) -> bool:
        """Check if we can make an AI call"""
        # Remove old calls from history
        cutoff = datetime.utcnow() - timedelta(minutes=1)
        self.call_history = [t for t in self.call_history if t > cutoff]
        
        return len(self.call_history) < self.max_calls_per_minute
    
    def record_call(self):
        """Record an AI call"""
        self.call_history.append(datetime.utcnow())
    
    def get_cached_response(self, cache_key: str) -> Optional[AIResponse]:
        """Get cached response if available and fresh"""
        if cache_key in self.cache:
            response = self.cache[cache_key]
            age = datetime.utcnow() - response.timestamp
            if age < self.cache_ttl:
                return response
            else:
                del self.cache[cache_key]
        return None
    
    def cache_response(self, cache_key: str, response: AIResponse):
        """Cache a response"""
        self.cache[cache_key] = response
    
    def calculate_priority(self, request: AIRequest) -> float:
        """Calculate effective priority considering age"""
        age_minutes = (datetime.utcnow() - request.timestamp).total_seconds() / 60
        # Increase priority over time
        age_bonus = min(age_minutes * 0.1, 5.0)
        return request.priority + age_bonus


class AIOrchestrator:
    """Orchestrates AI agent calls with rate limiting"""
    
    def __init__(
        self,
        api_key: str,
        api_base: str = "https://api.openai.com/v1",
        model: str = "gpt-3.5-turbo",
        max_calls_per_minute: int = 10,
        skip_ssl_verify: bool = False
    ):
        """
        Initialize AI Orchestrator with OpenAI-compatible API
        
        Args:
            api_key: API key for the service
            api_base: Base URL for the API (default: OpenAI official)
            model: Model name to use
            max_calls_per_minute: Rate limit
            skip_ssl_verify: Skip SSL verification (for some proxy services)
        """
        llm_kwargs = {
            "api_key": api_key,
            "base_url": api_base,
            "model": model,
            "temperature": 0.7,
            "timeout": 30,
            "max_retries": 2,
        }
        
        # Configure SSL verification
        if skip_ssl_verify:
            import httpx
            llm_kwargs["http_client"] = httpx.Client(verify=False)
            llm_kwargs["http_async_client"] = httpx.AsyncClient(verify=False)
        
        self.llm = ChatOpenAI(**llm_kwargs)
        self.rate_controller = AIRateController(max_calls_per_minute)
        self.request_queue: List[AIRequest] = []
        
        print(f"AI Orchestrator initialized:")
        print(f"  - Base URL: {api_base}")
        print(f"  - Model: {model}")
        print(f"  - Rate limit: {max_calls_per_minute} calls/min")
        print(f"  - SSL verify: {not skip_ssl_verify}")
    
    async def submit_request(self, request: AIRequest) -> Optional[AIResponse]:
        """Submit an AI request"""
        # Check cache first
        cache_key = f"{request.agent_id}:{hash(request.prompt)}"
        cached = self.rate_controller.get_cached_response(cache_key)
        if cached:
            return cached
        
        # Check rate limit
        if not self.rate_controller.can_make_call():
            # Add to queue
            self.request_queue.append(request)
            return None
        
        # Make the call
        response = await self._make_llm_call(request)
        
        # Cache and record
        self.rate_controller.cache_response(cache_key, response)
        self.rate_controller.record_call()
        
        return response
    
    async def _make_llm_call(self, request: AIRequest) -> AIResponse:
        """Make an LLM call"""
        import logging
        logger = logging.getLogger("uvicorn")
        
        try:
            # Build messages
            system_prompt = self._build_system_prompt(request.agent_id)
            user_prompt = self._build_user_prompt(request.prompt, request.context)
            
            logger.info(f"Making LLM call for agent: {request.agent_id}")
            logger.debug(f"System prompt: {system_prompt[:100]}...")
            logger.debug(f"User prompt: {user_prompt[:100]}...")
            
            messages = [
                SystemMessage(content=system_prompt),
                HumanMessage(content=user_prompt),
            ]
            
            # Call LLM
            result = await self.llm.ainvoke(messages)
            logger.info(f"LLM response received: {result.content[:200]}...")
            
            # Parse output
            parsed = self._parse_output(result.content, request.agent_id)
            if not parsed:
                logger.warning(f"Failed to parse LLM output: {result.content[:500]}")
            
            return AIResponse(
                agent_id=request.agent_id,
                content=result.content,
                parsed_output=parsed,
                tokens_used=result.response_metadata.get("token_usage", {}).get("total_tokens", 0),
            )
        except Exception as e:
            logger.exception(f"Error in LLM call for {request.agent_id}: {e}")
            # Return error response
            return AIResponse(
                agent_id=request.agent_id,
                content=f"Error: {str(e)}",
                parsed_output=None,
            )
    
    def _build_system_prompt(self, agent_id: str) -> str:
        """Build system prompt for agent"""
        prompts = {
            "news": """You are a Financial News Agency AI. Generate realistic, impactful market news.
Be creative but plausible. Consider market conditions and sector dynamics.
Always respond with valid JSON.""",
            
            "central_bank": """You are the Central Bank Governor AI. Your mandate is price stability and economic growth.
Make data-driven monetary policy decisions. Consider inflation, unemployment, and GDP growth.
Always respond with valid JSON.""",
            
            "government": """You are the Government Policy AI. Implement fiscal policies to support the economy.
Balance growth, employment, and fiscal sustainability. Consider sector-specific interventions.
Always respond with valid JSON.""",
            
            "social": """You are a Social Media Sentiment Analyzer AI. Track and predict market sentiment.
Analyze hype, fear, and trending topics. Consider news and market movements.
Always respond with valid JSON.""",
            
            "analyst": """You are a Market Analyst AI. Provide professional market analysis and predictions.
Assess market phases, crash risks, and sector rotation opportunities.
Always respond with valid JSON.""",
            
            "fund": """You are a Fund Manager AI. Make investment decisions to maximize risk-adjusted returns.
Consider company fundamentals, market conditions, and your strategy profile.
Always respond with valid JSON.""",
            
            "ceo": """You are a CEO AI. Make strategic decisions for your company.
Balance shareholder value, growth, and financial health. Consider market conditions.
Always respond with valid JSON.""",
        }
        
        return prompts.get(agent_id, "You are an AI agent in a financial simulation. Always respond with valid JSON.")
    
    def _build_user_prompt(self, prompt: str, context: dict) -> str:
        """Build user prompt with context"""
        context_str = json.dumps(context, indent=2)
        return f"{prompt}\n\nContext:\n{context_str}"
    
    def _parse_output(self, content: str, agent_id: str) -> Optional[dict]:
        """Parse LLM output"""
        try:
            # Try to extract JSON from content
            start = content.find("{")
            end = content.rfind("}") + 1
            if start >= 0 and end > start:
                json_str = content[start:end]
                return json.loads(json_str)
        except Exception:
            pass
        return None
    
    async def process_queue(self):
        """Process queued requests"""
        if not self.request_queue:
            return
        
        # Sort by priority
        self.request_queue.sort(
            key=lambda r: self.rate_controller.calculate_priority(r),
            reverse=True
        )
        
        # Process as many as rate limit allows
        processed = []
        for request in self.request_queue:
            if not self.rate_controller.can_make_call():
                break
            
            response = await self._make_llm_call(request)
            cache_key = f"{request.agent_id}:{hash(request.prompt)}"
            self.rate_controller.cache_response(cache_key, response)
            self.rate_controller.record_call()
            
            processed.append(request)
        
        # Remove processed requests
        for request in processed:
            self.request_queue.remove(request)
