"""Macro Engine - Manages macroeconomic state"""

import random
from datetime import datetime, timedelta

from amstock_ai.models.macro import MacroState, EconomicCycle, Policy, PolicyType


class MacroEngine:
    """Manages macroeconomic state and policies"""
    
    def __init__(self):
        self.state = MacroState()
    
    def get_state(self) -> MacroState:
        """Get current macro state"""
        return self.state
    
    def update_state(self, **kwargs):
        """Update macro state"""
        for key, value in kwargs.items():
            if hasattr(self.state, key):
                setattr(self.state, key, value)
        self.state.updated_at = datetime.utcnow()
    
    def apply_policy(self, policy: Policy):
        """Apply a new policy"""
        self.state.apply_policy(policy)
    
    def on_macro_tick(self):
        """Execute macro updates (every 2 minutes game time = 1 hour)"""
        # Remove expired policies
        self.state.remove_expired_policies()
        
        # Adjust interest rate towards target
        self.state.adjust_interest_rate(self.state.target_interest_rate, speed=0.05)
        
        # Update market sentiment based on cycle
        if self.state.cycle == EconomicCycle.EXPANSION:
            self.state.market_sentiment += random.gauss(0.01, 0.005)
        elif self.state.cycle == EconomicCycle.CONTRACTION:
            self.state.market_sentiment -= random.gauss(0.01, 0.005)
        
        # Clamp sentiment
        self.state.market_sentiment = max(-1.0, min(1.0, self.state.market_sentiment))
        
        # Update risk appetite
        self.state.risk_appetite = 0.5 + self.state.market_sentiment * 0.3
        self.state.risk_appetite = max(0.0, min(1.0, self.state.risk_appetite))
    
    def on_cycle_tick(self):
        """Execute cycle progression (every 6 minutes game time = 1 hour)"""
        # Progress through economic cycle
        progress_amount = 0.01  # 1% per tick
        
        # Adjust progress based on policies
        for policy in self.state.active_policies:
            if policy.policy_type == PolicyType.MONETARY:
                # Monetary policy affects cycle speed
                if self.state.cycle in [EconomicCycle.CONTRACTION, EconomicCycle.TROUGH]:
                    progress_amount *= 1.2  # Speed up recovery
        
        self.state.progress_cycle(progress_amount)
        
        # Update economic indicators based on cycle
        if self.state.cycle == EconomicCycle.EXPANSION:
            self.state.gdp_growth = 0.03 + random.gauss(0.0, 0.005)
            self.state.unemployment_rate = max(0.03, self.state.unemployment_rate - 0.001)
            self.state.inflation_rate += random.gauss(0.0005, 0.0002)
        elif self.state.cycle == EconomicCycle.PEAK:
            self.state.gdp_growth = 0.02 + random.gauss(0.0, 0.005)
            self.state.inflation_rate += random.gauss(0.001, 0.0002)
        elif self.state.cycle == EconomicCycle.CONTRACTION:
            self.state.gdp_growth = -0.01 + random.gauss(0.0, 0.005)
            self.state.unemployment_rate = min(0.10, self.state.unemployment_rate + 0.001)
            self.state.inflation_rate -= random.gauss(0.0005, 0.0002)
        elif self.state.cycle == EconomicCycle.TROUGH:
            self.state.gdp_growth = -0.005 + random.gauss(0.0, 0.005)
            self.state.inflation_rate = max(0.0, self.state.inflation_rate - 0.0005)
        
        # Clamp values
        self.state.inflation_rate = max(0.0, min(0.10, self.state.inflation_rate))
        self.state.unemployment_rate = max(0.02, min(0.15, self.state.unemployment_rate))
    
    def create_monetary_policy(
        self,
        name: str,
        description: str,
        interest_rate_target: float,
        sector_impacts: dict,
        duration_days: int = 30
    ) -> Policy:
        """Create a monetary policy"""
        policy = Policy(
            name=name,
            description=description,
            policy_type=PolicyType.MONETARY,
            impact=sector_impacts,
            duration_days=duration_days,
        )
        
        # Set interest rate target
        self.state.target_interest_rate = interest_rate_target
        
        return policy
    
    def create_fiscal_policy(
        self,
        name: str,
        description: str,
        sector_impacts: dict,
        duration_days: int = 90
    ) -> Policy:
        """Create a fiscal policy"""
        return Policy(
            name=name,
            description=description,
            policy_type=PolicyType.FISCAL,
            impact=sector_impacts,
            duration_days=duration_days,
        )
    
    def create_regulatory_policy(
        self,
        name: str,
        description: str,
        sector_impacts: dict,
        duration_days: int = 180
    ) -> Policy:
        """Create a regulatory policy"""
        return Policy(
            name=name,
            description=description,
            policy_type=PolicyType.REGULATORY,
            impact=sector_impacts,
            duration_days=duration_days,
        )
