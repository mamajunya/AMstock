"""Economy Engine - Manages company economic updates"""

from datetime import datetime, timedelta
from typing import Dict, List
import random

from amstock_ai.models.company import Company, CompanySnapshot, FinancialHealth, Modifier


class EconomyEngine:
    """Manages company economic state and updates"""
    
    def __init__(self):
        self.companies: Dict[str, Company] = {}
    
    def add_company(self, company: Company):
        """Add a company to the engine"""
        self.companies[company.symbol] = company
    
    def get_company(self, symbol: str) -> Company:
        """Get a company by symbol"""
        return self.companies.get(symbol)
    
    def on_day_cycle(self):
        """Execute daily operations for all companies"""
        for company in self.companies.values():
            if company.is_bankrupt:
                continue
            
            # Update financial health
            company.financial_health = company.calculate_financial_health()
            
            # Remove expired modifiers
            company.remove_expired_modifiers()
            
            # Daily revenue and expenses
            daily_revenue = company.revenue / 365
            daily_expenses = daily_revenue * 0.8  # 80% expense ratio
            daily_profit = daily_revenue - daily_expenses
            
            # Update cash
            company.cash += daily_profit
            
            # Interest on debt
            daily_interest = company.debt * 0.05 / 365  # 5% annual interest
            company.cash -= daily_interest
            
            # Check for bankruptcy risk
            if company.financial_health == FinancialHealth.CRITICAL:
                company.progress_bankruptcy(0.01)  # 1% per day
            elif company.financial_health == FinancialHealth.POOR:
                company.progress_bankruptcy(0.005)  # 0.5% per day
            else:
                company.recover_from_bankruptcy_risk(0.02)  # Recover 2% per day
            
            # Small random intrinsic value change
            base_change = random.gauss(0.0, 0.001)  # 0.1% daily volatility
            company.update_intrinsic_value(base_change)
    
    def on_week_cycle(self):
        """Execute weekly operations for all companies"""
        for company in self.companies.values():
            if company.is_bankrupt:
                continue
            
            # Weekly financial updates
            weekly_revenue_change = random.gauss(0.0, 0.02)  # 2% weekly volatility
            company.revenue *= (1.0 + weekly_revenue_change)
            
            # Update profit based on revenue
            expense_ratio = 0.8 + random.gauss(0.0, 0.05)
            company.profit = company.revenue * (1.0 - expense_ratio)
            
            # Update assets
            company.assets = company.cash + company.revenue * 2  # Simplified
            
            # Recalculate financial health
            company.financial_health = company.calculate_financial_health()
    
    def handle_bankruptcy(self, symbol: str):
        """Handle company bankruptcy"""
        company = self.companies.get(symbol)
        if not company:
            return
        
        # Mark as bankrupt
        company.is_bankrupt = True
        company.financial_health = FinancialHealth.BANKRUPT
        company.bankruptcy_progress = 1.0
        
        # Set intrinsic value to near zero
        company.intrinsic_value *= 0.1
        company.fair_price *= 0.1
        
        # Clear modifiers
        company.modifiers = []
    
    def apply_event_modifier(self, symbol: str, modifier: Modifier):
        """Apply an event modifier to a company"""
        company = self.companies.get(symbol)
        if company and not company.is_bankrupt:
            company.apply_modifier(modifier)
    
    def get_snapshot(self, symbol: str) -> CompanySnapshot:
        """Get a snapshot of company state"""
        company = self.companies.get(symbol)
        if not company:
            return None
        
        return CompanySnapshot(
            symbol=company.symbol,
            timestamp=datetime.utcnow(),
            intrinsic_value=company.intrinsic_value,
            fair_price=company.fair_price,
            display_price=company.display_price,
            financial_health=company.financial_health,
            revenue=company.revenue,
            profit=company.profit,
            debt=company.debt,
            cash=company.cash,
        )
    
    def get_all_companies(self) -> List[Company]:
        """Get all companies"""
        return list(self.companies.values())
    
    def get_sector_companies(self, sector: str) -> List[Company]:
        """Get all companies in a sector"""
        return [c for c in self.companies.values() if c.sector == sector]
