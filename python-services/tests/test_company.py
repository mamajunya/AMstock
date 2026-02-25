"""Tests for company model"""

import pytest
from datetime import datetime, timedelta

from amstock_ai.models.company import Company, FinancialHealth, Modifier


def test_company_creation():
    """Test company creation"""
    company = Company(
        symbol="AAPL",
        name="Apple Inc.",
        sector="Technology",
        intrinsic_value=150.0,
        fair_price=150.0,
        display_price=150.0,
        opening_price=150.0,
        revenue=100000000.0,
        profit=20000000.0,
        debt=10000000.0,
        cash=50000000.0,
        assets=150000000.0,
    )
    
    assert company.symbol == "AAPL"
    assert company.financial_health == FinancialHealth.GOOD
    assert not company.is_bankrupt


def test_financial_health_calculation():
    """Test financial health calculation"""
    # Excellent health
    company = Company(
        symbol="TEST",
        name="Test Co",
        sector="Tech",
        intrinsic_value=100.0,
        fair_price=100.0,
        display_price=100.0,
        opening_price=100.0,
        revenue=1000000.0,
        profit=200000.0,  # 20% margin
        debt=1000000.0,   # Low debt ratio
        cash=2000000.0,   # High cash ratio
        assets=10000000.0,
    )
    
    health = company.calculate_financial_health()
    assert health in [FinancialHealth.EXCELLENT, FinancialHealth.GOOD]
    
    # Poor health
    company.debt = 8000000.0  # High debt
    company.profit = -100000.0  # Negative profit
    company.cash = 100000.0  # Low cash
    
    health = company.calculate_financial_health()
    assert health in [FinancialHealth.POOR, FinancialHealth.CRITICAL]


def test_modifier_application():
    """Test modifier application"""
    company = Company(
        symbol="TEST",
        name="Test Co",
        sector="Tech",
        intrinsic_value=100.0,
        fair_price=100.0,
        display_price=100.0,
        opening_price=100.0,
        revenue=1000000.0,
        profit=100000.0,
        debt=1000000.0,
        cash=1000000.0,
        assets=5000000.0,
    )
    
    modifier = Modifier(
        name="Product Launch",
        description="Successful product launch",
        multiplier=1.2,
        expires_at=datetime.utcnow() + timedelta(days=7),
        source="event",
    )
    
    company.apply_modifier(modifier)
    assert len(company.modifiers) == 1
    
    multiplier = company.get_effective_multiplier("intrinsic_value")
    assert multiplier == 1.2


def test_modifier_expiration():
    """Test modifier expiration"""
    company = Company(
        symbol="TEST",
        name="Test Co",
        sector="Tech",
        intrinsic_value=100.0,
        fair_price=100.0,
        display_price=100.0,
        opening_price=100.0,
        revenue=1000000.0,
        profit=100000.0,
        debt=1000000.0,
        cash=1000000.0,
        assets=5000000.0,
    )
    
    # Add expired modifier
    expired_modifier = Modifier(
        name="Expired Event",
        description="This should be removed",
        multiplier=1.5,
        expires_at=datetime.utcnow() - timedelta(days=1),
        source="event",
    )
    
    # Add active modifier
    active_modifier = Modifier(
        name="Active Event",
        description="This should remain",
        multiplier=1.2,
        expires_at=datetime.utcnow() + timedelta(days=7),
        source="event",
    )
    
    company.apply_modifier(expired_modifier)
    company.apply_modifier(active_modifier)
    
    assert len(company.modifiers) == 2
    
    company.remove_expired_modifiers()
    
    assert len(company.modifiers) == 1
    assert company.modifiers[0].name == "Active Event"


def test_bankruptcy_progression():
    """Test bankruptcy progression"""
    company = Company(
        symbol="TEST",
        name="Test Co",
        sector="Tech",
        intrinsic_value=100.0,
        fair_price=100.0,
        display_price=100.0,
        opening_price=100.0,
        revenue=1000000.0,
        profit=100000.0,
        debt=1000000.0,
        cash=1000000.0,
        assets=5000000.0,
    )
    
    assert company.bankruptcy_progress == 0.0
    assert not company.is_bankrupt
    
    # Progress towards bankruptcy
    company.progress_bankruptcy(0.5)
    assert company.bankruptcy_progress == 0.5
    assert not company.is_bankrupt
    
    # Complete bankruptcy
    company.progress_bankruptcy(0.6)
    assert company.bankruptcy_progress == 1.0
    assert company.is_bankrupt
    assert company.financial_health == FinancialHealth.BANKRUPT


def test_intrinsic_value_update():
    """Test intrinsic value update with modifiers"""
    company = Company(
        symbol="TEST",
        name="Test Co",
        sector="Tech",
        intrinsic_value=100.0,
        fair_price=100.0,
        display_price=100.0,
        opening_price=100.0,
        revenue=1000000.0,
        profit=100000.0,
        debt=1000000.0,
        cash=1000000.0,
        assets=5000000.0,
    )
    
    # Add modifier
    modifier = Modifier(
        name="Growth Event",
        description="Strong growth",
        multiplier=1.5,
        expires_at=datetime.utcnow() + timedelta(days=7),
        source="event",
    )
    company.apply_modifier(modifier)
    
    # Update intrinsic value
    initial_value = company.intrinsic_value
    company.update_intrinsic_value(0.1)  # 10% base change
    
    # With 1.5x multiplier, effective change is 15%
    expected_value = initial_value * (1.0 + 0.1 * 1.5)
    assert abs(company.intrinsic_value - expected_value) < 0.01
