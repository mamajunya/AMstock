"""Company economic model"""

from datetime import datetime, timedelta
from enum import Enum
from typing import Dict, List, Optional
from pydantic import BaseModel, Field
from uuid import UUID, uuid4


class FinancialHealth(str, Enum):
    """Financial health status"""
    EXCELLENT = "excellent"
    GOOD = "good"
    FAIR = "fair"
    POOR = "poor"
    CRITICAL = "critical"
    BANKRUPT = "bankrupt"


class Modifier(BaseModel):
    """Temporary modifier affecting company metrics"""
    id: UUID = Field(default_factory=uuid4)
    name: str
    description: str
    multiplier: float = 1.0
    additive: float = 0.0
    expires_at: datetime
    source: str  # e.g., "event", "policy", "ai_decision"


class Company(BaseModel):
    """Company economic model"""
    symbol: str
    name: str
    sector: str
    
    # Financial metrics
    intrinsic_value: float
    fair_price: float
    display_price: float
    opening_price: float
    
    # Economic indicators
    revenue: float
    profit: float
    debt: float
    cash: float
    assets: float
    
    # Market metrics
    volatility: float = 0.02
    sentiment: float = 0.0  # -1 to 1
    
    # Status
    financial_health: FinancialHealth = FinancialHealth.GOOD
    is_bankrupt: bool = False
    bankruptcy_progress: float = 0.0  # 0 to 1
    
    # Modifiers
    modifiers: List[Modifier] = Field(default_factory=list)
    
    # Timestamps
    created_at: datetime = Field(default_factory=datetime.utcnow)
    updated_at: datetime = Field(default_factory=datetime.utcnow)
    
    def calculate_financial_health(self) -> FinancialHealth:
        """Calculate financial health based on metrics"""
        if self.is_bankrupt:
            return FinancialHealth.BANKRUPT
        
        # Calculate debt ratio
        debt_ratio = self.debt / self.assets if self.assets > 0 else 1.0
        
        # Calculate profit margin
        profit_margin = self.profit / self.revenue if self.revenue > 0 else -1.0
        
        # Calculate cash ratio
        cash_ratio = self.cash / self.debt if self.debt > 0 else 2.0
        
        # Scoring system
        score = 0
        
        # Debt ratio scoring (lower is better)
        if debt_ratio < 0.3:
            score += 3
        elif debt_ratio < 0.5:
            score += 2
        elif debt_ratio < 0.7:
            score += 1
        
        # Profit margin scoring
        if profit_margin > 0.15:
            score += 3
        elif profit_margin > 0.05:
            score += 2
        elif profit_margin > 0:
            score += 1
        
        # Cash ratio scoring
        if cash_ratio > 1.5:
            score += 3
        elif cash_ratio > 1.0:
            score += 2
        elif cash_ratio > 0.5:
            score += 1
        
        # Determine health
        if score >= 8:
            return FinancialHealth.EXCELLENT
        elif score >= 6:
            return FinancialHealth.GOOD
        elif score >= 4:
            return FinancialHealth.FAIR
        elif score >= 2:
            return FinancialHealth.POOR
        else:
            return FinancialHealth.CRITICAL
    
    def apply_modifier(self, modifier: Modifier):
        """Apply a modifier to the company"""
        self.modifiers.append(modifier)
        self.updated_at = datetime.utcnow()
    
    def remove_expired_modifiers(self):
        """Remove expired modifiers"""
        now = datetime.utcnow()
        self.modifiers = [m for m in self.modifiers if m.expires_at > now]
    
    def get_effective_multiplier(self, metric: str) -> float:
        """Get effective multiplier for a metric considering all active modifiers"""
        self.remove_expired_modifiers()
        
        multiplier = 1.0
        additive = 0.0
        
        for modifier in self.modifiers:
            multiplier *= modifier.multiplier
            additive += modifier.additive
        
        return multiplier + additive
    
    def update_intrinsic_value(self, base_change: float):
        """Update intrinsic value with modifiers applied"""
        multiplier = self.get_effective_multiplier("intrinsic_value")
        self.intrinsic_value *= (1.0 + base_change * multiplier)
        self.updated_at = datetime.utcnow()
    
    def progress_bankruptcy(self, amount: float):
        """Progress towards bankruptcy"""
        self.bankruptcy_progress = min(1.0, self.bankruptcy_progress + amount)
        
        if self.bankruptcy_progress >= 1.0:
            self.is_bankrupt = True
            self.financial_health = FinancialHealth.BANKRUPT
        
        self.updated_at = datetime.utcnow()
    
    def recover_from_bankruptcy_risk(self, amount: float):
        """Recover from bankruptcy risk"""
        self.bankruptcy_progress = max(0.0, self.bankruptcy_progress - amount)
        self.updated_at = datetime.utcnow()


class CompanySnapshot(BaseModel):
    """Snapshot of company state for historical tracking"""
    symbol: str
    timestamp: datetime
    intrinsic_value: float
    fair_price: float
    display_price: float
    financial_health: FinancialHealth
    revenue: float
    profit: float
    debt: float
    cash: float
