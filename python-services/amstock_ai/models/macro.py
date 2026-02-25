"""Macroeconomic state model"""

from datetime import datetime
from enum import Enum
from typing import List, Optional
from pydantic import BaseModel, Field
from uuid import UUID, uuid4


class EconomicCycle(str, Enum):
    """Economic cycle phases"""
    EXPANSION = "expansion"
    PEAK = "peak"
    CONTRACTION = "contraction"
    TROUGH = "trough"


class PolicyType(str, Enum):
    """Policy types"""
    MONETARY = "monetary"
    FISCAL = "fiscal"
    REGULATORY = "regulatory"


class Policy(BaseModel):
    """Economic policy"""
    id: UUID = Field(default_factory=uuid4)
    name: str
    description: str
    policy_type: PolicyType
    impact: dict  # sector -> multiplier
    duration_days: int
    enacted_at: datetime = Field(default_factory=datetime.utcnow)
    expires_at: Optional[datetime] = None
    
    def is_active(self) -> bool:
        """Check if policy is still active"""
        if self.expires_at is None:
            return True
        return datetime.utcnow() < self.expires_at


class MacroState(BaseModel):
    """Macroeconomic state"""
    # Interest rates
    interest_rate: float = 0.05  # 5%
    target_interest_rate: float = 0.05
    
    # Economic indicators
    gdp_growth: float = 0.02  # 2%
    inflation_rate: float = 0.02  # 2%
    unemployment_rate: float = 0.05  # 5%
    
    # Market sentiment
    market_sentiment: float = 0.0  # -1 to 1
    risk_appetite: float = 0.5  # 0 to 1
    
    # Economic cycle
    cycle: EconomicCycle = EconomicCycle.EXPANSION
    cycle_progress: float = 0.0  # 0 to 1
    
    # Active policies
    active_policies: List[Policy] = Field(default_factory=list)
    
    # Timestamps
    updated_at: datetime = Field(default_factory=datetime.utcnow)
    
    def apply_policy(self, policy: Policy):
        """Apply a new policy"""
        # Set expiration if not set
        if policy.expires_at is None and policy.duration_days > 0:
            from datetime import timedelta
            policy.expires_at = policy.enacted_at + timedelta(days=policy.duration_days)
        
        self.active_policies.append(policy)
        self.updated_at = datetime.utcnow()
    
    def remove_expired_policies(self):
        """Remove expired policies"""
        self.active_policies = [p for p in self.active_policies if p.is_active()]
    
    def get_sector_multiplier(self, sector: str) -> float:
        """Get effective multiplier for a sector from all active policies"""
        self.remove_expired_policies()
        
        multiplier = 1.0
        for policy in self.active_policies:
            if sector in policy.impact:
                multiplier *= policy.impact[sector]
        
        return multiplier
    
    def progress_cycle(self, amount: float):
        """Progress through economic cycle"""
        self.cycle_progress += amount
        
        if self.cycle_progress >= 1.0:
            self.cycle_progress = 0.0
            # Transition to next phase
            if self.cycle == EconomicCycle.EXPANSION:
                self.cycle = EconomicCycle.PEAK
            elif self.cycle == EconomicCycle.PEAK:
                self.cycle = EconomicCycle.CONTRACTION
            elif self.cycle == EconomicCycle.CONTRACTION:
                self.cycle = EconomicCycle.TROUGH
            elif self.cycle == EconomicCycle.TROUGH:
                self.cycle = EconomicCycle.EXPANSION
        
        self.updated_at = datetime.utcnow()
    
    def adjust_interest_rate(self, target: float, speed: float = 0.1):
        """Gradually adjust interest rate towards target"""
        self.target_interest_rate = target
        diff = target - self.interest_rate
        self.interest_rate += diff * speed
        self.updated_at = datetime.utcnow()
