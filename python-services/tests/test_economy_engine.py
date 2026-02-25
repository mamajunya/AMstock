"""Tests for economy engine"""

import pytest
from datetime import datetime, timedelta

from amstock_ai.engines.economy_engine import EconomyEngine
from amstock_ai.models.company import Company, FinancialHealth, Modifier


def test_economy_engine_creation():
    """Test economy engine creation"""
    engine = EconomyEngine()
    assert len(engine.companies) == 0


def test_add_company():
    """Test adding a company"""
    engine = EconomyEngine()
    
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
    
    engine.add_company(company)
    assert len(engine.companies) == 1
    assert engine.get_company("AAPL") == company


def test_day_cycle():
    """Test daily cycle operations"""
    engine = EconomyEngine()
    
    company = Company(
        symbol="TEST",
        name="Test Co",
        sector="Tech",
        intrinsic_value=100.0,
        fair_price=100.0,
        display_price=100.0,
        opening_price=100.0,
        revenue=365000.0,  # 1000 per day
        profit=73000.0,    # 200 per day
        debt=10000.0,
        cash=50000.0,
        assets=100000.0,
    )
    
    engine.add_company(company)
    
    initial_cash = company.cash
    initial_value = company.intrinsic_value
    
    # Run day cycle
    engine.on_day_cycle()
    
    # Cash should change (revenue - expenses - interest)
    assert company.cash != initial_cash
    
    # Intrinsic value should change slightly
    assert company.intrinsic_value != initial_value
    
    # Financial health should be updated
    assert company.financial_health != FinancialHealth.BANKRUPT


def test_week_cycle():
    """Test weekly cycle operations"""
    engine = EconomyEngine()
    
    company = Company(
        symbol="TEST",
        name="Test Co",
        sector="Tech",
        intrinsic_value=100.0,
        fair_price=100.0,
        display_price=100.0,
        opening_price=100.0,
        revenue=1000000.0,
        profit=200000.0,
        debt=100000.0,
        cash=500000.0,
        assets=2000000.0,
    )
    
    engine.add_company(company)
    
    initial_revenue = company.revenue
    
    # Run week cycle
    engine.on_week_cycle()
    
    # Revenue should change
    assert company.revenue != initial_revenue
    
    # Profit should be recalculated
    assert company.profit < company.revenue


def test_bankruptcy_handling():
    """Test bankruptcy handling"""
    engine = EconomyEngine()
    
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
    
    engine.add_company(company)
    
    assert not company.is_bankrupt
    
    # Handle bankruptcy
    engine.handle_bankruptcy("TEST")
    
    assert company.is_bankrupt
    assert company.financial_health == FinancialHealth.BANKRUPT
    assert company.bankruptcy_progress == 1.0
    assert company.intrinsic_value < 100.0  # Should be reduced


def test_event_modifier_application():
    """Test applying event modifiers"""
    engine = EconomyEngine()
    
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
    
    engine.add_company(company)
    
    modifier = Modifier(
        name="Product Launch",
        description="Successful product launch",
        multiplier=1.2,
        expires_at=datetime.utcnow() + timedelta(days=7),
        source="event",
    )
    
    engine.apply_event_modifier("TEST", modifier)
    
    assert len(company.modifiers) == 1


def test_get_snapshot():
    """Test getting company snapshot"""
    engine = EconomyEngine()
    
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
    
    engine.add_company(company)
    
    snapshot = engine.get_snapshot("TEST")
    
    assert snapshot is not None
    assert snapshot.symbol == "TEST"
    assert snapshot.intrinsic_value == 100.0


def test_get_sector_companies():
    """Test getting companies by sector"""
    engine = EconomyEngine()
    
    company1 = Company(
        symbol="AAPL",
        name="Apple",
        sector="Technology",
        intrinsic_value=150.0,
        fair_price=150.0,
        display_price=150.0,
        opening_price=150.0,
        revenue=1000000.0,
        profit=100000.0,
        debt=1000000.0,
        cash=1000000.0,
        assets=5000000.0,
    )
    
    company2 = Company(
        symbol="GOOGL",
        name="Google",
        sector="Technology",
        intrinsic_value=120.0,
        fair_price=120.0,
        display_price=120.0,
        opening_price=120.0,
        revenue=1000000.0,
        profit=100000.0,
        debt=1000000.0,
        cash=1000000.0,
        assets=5000000.0,
    )
    
    company3 = Company(
        symbol="JPM",
        name="JPMorgan",
        sector="Finance",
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
    
    engine.add_company(company1)
    engine.add_company(company2)
    engine.add_company(company3)
    
    tech_companies = engine.get_sector_companies("Technology")
    assert len(tech_companies) == 2
    
    finance_companies = engine.get_sector_companies("Finance")
    assert len(finance_companies) == 1
