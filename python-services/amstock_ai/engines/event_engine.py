"""Event Engine - Generates and manages events"""

import random
from datetime import datetime, timedelta
from typing import List, Optional
from uuid import UUID, uuid4

from pydantic import BaseModel, Field

from amstock_ai.models.company import Modifier


class EventType(str):
    """Event types"""
    COMPANY = "company"
    SECTOR = "sector"
    MARKET = "market"
    GEOPOLITICAL = "geopolitical"


class Event(BaseModel):
    """Game event"""
    id: UUID = Field(default_factory=uuid4)
    event_type: str
    title: str
    description: str
    affected_symbols: List[str] = Field(default_factory=list)
    affected_sectors: List[str] = Field(default_factory=list)
    severity: float = 0.5  # 0 to 1
    timestamp: datetime = Field(default_factory=datetime.utcnow)


class EventEngine:
    """Manages event generation and application"""
    
    def __init__(self):
        self.events: List[Event] = []
        self.event_templates = self._load_event_templates()
    
    def _load_event_templates(self) -> dict:
        """Load event templates"""
        return {
            "company_positive": [
                "New product launch exceeds expectations",
                "Major contract signed with key client",
                "Breakthrough in R&D announced",
                "Strong quarterly earnings reported",
            ],
            "company_negative": [
                "Product recall announced",
                "CEO resignation amid scandal",
                "Major lawsuit filed",
                "Earnings miss expectations",
            ],
            "sector_positive": [
                "Government announces sector stimulus",
                "New technology breakthrough in sector",
                "Favorable regulatory changes",
                "Strong sector growth forecast",
            ],
            "sector_negative": [
                "New regulations increase costs",
                "Supply chain disruption hits sector",
                "Sector faces increased competition",
                "Demand slowdown in sector",
            ],
            "market_positive": [
                "Central bank cuts interest rates",
                "Strong economic data released",
                "Trade deal announced",
                "Market confidence surges",
            ],
            "market_negative": [
                "Geopolitical tensions escalate",
                "Economic recession fears grow",
                "Market volatility spikes",
                "Credit crisis concerns emerge",
            ],
        }
    
    def generate_random_event(
        self,
        event_type: str,
        symbols: List[str],
        sectors: List[str]
    ) -> Event:
        """Generate a random event"""
        # Determine if positive or negative
        is_positive = random.random() > 0.5
        
        # Select template
        if event_type == EventType.COMPANY:
            template_key = "company_positive" if is_positive else "company_negative"
            affected_symbols = [random.choice(symbols)] if symbols else []
            affected_sectors = []
        elif event_type == EventType.SECTOR:
            template_key = "sector_positive" if is_positive else "sector_negative"
            affected_symbols = []
            affected_sectors = [random.choice(sectors)] if sectors else []
        else:
            template_key = "market_positive" if is_positive else "market_negative"
            affected_symbols = []
            affected_sectors = []
        
        title = random.choice(self.event_templates[template_key])
        
        # Generate severity
        severity = random.uniform(0.3, 0.8)
        
        event = Event(
            event_type=event_type,
            title=title,
            description=f"{title} - Impact severity: {severity:.1%}",
            affected_symbols=affected_symbols,
            affected_sectors=affected_sectors,
            severity=severity,
        )
        
        self.events.append(event)
        return event
    
    def create_modifier_from_event(
        self,
        event: Event,
        duration_hours: int = 24
    ) -> Modifier:
        """Create a modifier from an event"""
        # Determine multiplier based on event type and severity
        is_positive = "positive" in event.title.lower() or any(
            word in event.title.lower() 
            for word in ["exceeds", "strong", "breakthrough", "favorable", "surge"]
        )
        
        base_multiplier = 1.0
        if is_positive:
            base_multiplier = 1.0 + (event.severity * 0.2)  # Up to +20%
        else:
            base_multiplier = 1.0 - (event.severity * 0.2)  # Up to -20%
        
        expires_at = datetime.utcnow() + timedelta(hours=duration_hours)
        
        return Modifier(
            name=event.title,
            description=event.description,
            multiplier=base_multiplier,
            expires_at=expires_at,
            source="event",
        )
    
    def get_recent_events(self, hours: int = 24) -> List[Event]:
        """Get recent events"""
        cutoff = datetime.utcnow() - timedelta(hours=hours)
        return [e for e in self.events if e.timestamp > cutoff]
    
    def get_events_for_symbol(self, symbol: str) -> List[Event]:
        """Get events affecting a specific symbol"""
        return [e for e in self.events if symbol in e.affected_symbols]
    
    def get_events_for_sector(self, sector: str) -> List[Event]:
        """Get events affecting a specific sector"""
        return [e for e in self.events if sector in e.affected_sectors]
