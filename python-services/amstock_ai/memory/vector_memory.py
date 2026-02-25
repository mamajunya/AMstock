"""Vector memory using Qdrant for AI decision history"""

import os
import logging
from typing import List, Dict, Any, Optional
from datetime import datetime
import hashlib

from qdrant_client import QdrantClient
from qdrant_client.models import Distance, VectorParams, PointStruct
from qdrant_client.http.exceptions import UnexpectedResponse

logger = logging.getLogger(__name__)


class VectorMemory:
    """Manages vector-based memory for AI agents using Qdrant"""
    
    def __init__(self, qdrant_url: str = "http://localhost:6333"):
        """Initialize vector memory
        
        Args:
            qdrant_url: URL of Qdrant server
        """
        self.client = QdrantClient(url=qdrant_url)
        self.collection_name = "ceo_decisions"
        self.vector_size = 384  # Using simple embedding size
        self._ensure_collection()
    
    def _ensure_collection(self):
        """Ensure collection exists"""
        try:
            collections = self.client.get_collections().collections
            exists = any(c.name == self.collection_name for c in collections)
            
            if not exists:
                self.client.create_collection(
                    collection_name=self.collection_name,
                    vectors_config=VectorParams(
                        size=self.vector_size,
                        distance=Distance.COSINE
                    )
                )
                logger.info(f"Created collection: {self.collection_name}")
            else:
                logger.info(f"Collection already exists: {self.collection_name}")
        except Exception as e:
            logger.error(f"Failed to ensure collection: {e}")
    
    def _simple_embedding(self, text: str) -> List[float]:
        """Create a simple embedding from text using hash-based approach
        
        This is a placeholder. In production, use proper embeddings from OpenAI or similar.
        """
        # Create a deterministic hash-based embedding
        hash_obj = hashlib.sha256(text.encode())
        hash_bytes = hash_obj.digest()
        
        # Convert to floats and normalize
        embedding = []
        for i in range(0, len(hash_bytes), 2):
            if i + 1 < len(hash_bytes):
                val = (hash_bytes[i] * 256 + hash_bytes[i + 1]) / 65535.0
                embedding.append(val * 2 - 1)  # Scale to [-1, 1]
        
        # Pad or truncate to vector_size
        while len(embedding) < self.vector_size:
            embedding.append(0.0)
        embedding = embedding[:self.vector_size]
        
        # Normalize
        magnitude = sum(x * x for x in embedding) ** 0.5
        if magnitude > 0:
            embedding = [x / magnitude for x in embedding]
        
        return embedding
    
    def store_decision(
        self,
        company_symbol: str,
        decision_type: str,
        decision_data: Dict[str, Any],
        outcome: Optional[Dict[str, Any]] = None
    ) -> str:
        """Store a CEO decision in memory
        
        Args:
            company_symbol: Stock symbol
            decision_type: Type of decision (buyback, dividend, etc.)
            decision_data: Decision details
            outcome: Optional outcome data
            
        Returns:
            Decision ID
        """
        try:
            # Create text representation for embedding
            text = f"{company_symbol} {decision_type} {decision_data.get('reasoning', '')}"
            embedding = self._simple_embedding(text)
            
            # Create unique ID
            decision_id = f"{company_symbol}_{int(datetime.now().timestamp())}"
            
            # Store in Qdrant
            point = PointStruct(
                id=decision_id,
                vector=embedding,
                payload={
                    "company_symbol": company_symbol,
                    "decision_type": decision_type,
                    "decision_data": decision_data,
                    "outcome": outcome or {},
                    "timestamp": datetime.now().isoformat(),
                }
            )
            
            self.client.upsert(
                collection_name=self.collection_name,
                points=[point]
            )
            
            logger.info(f"Stored decision: {decision_id}")
            return decision_id
            
        except Exception as e:
            logger.error(f"Failed to store decision: {e}")
            return ""
    
    def recall_similar_decisions(
        self,
        company_symbol: str,
        current_context: str,
        limit: int = 5
    ) -> List[Dict[str, Any]]:
        """Recall similar past decisions
        
        Args:
            company_symbol: Stock symbol
            current_context: Current situation description
            limit: Maximum number of results
            
        Returns:
            List of similar past decisions
        """
        try:
            # Create embedding for current context
            query_text = f"{company_symbol} {current_context}"
            query_vector = self._simple_embedding(query_text)
            
            # Search for similar decisions
            results = self.client.search(
                collection_name=self.collection_name,
                query_vector=query_vector,
                limit=limit,
                query_filter={
                    "must": [
                        {
                            "key": "company_symbol",
                            "match": {"value": company_symbol}
                        }
                    ]
                }
            )
            
            # Format results
            decisions = []
            for result in results:
                decisions.append({
                    "score": result.score,
                    "decision_type": result.payload.get("decision_type"),
                    "decision_data": result.payload.get("decision_data"),
                    "outcome": result.payload.get("outcome"),
                    "timestamp": result.payload.get("timestamp"),
                })
            
            logger.info(f"Recalled {len(decisions)} similar decisions for {company_symbol}")
            return decisions
            
        except Exception as e:
            logger.error(f"Failed to recall decisions: {e}")
            return []
    
    def get_decision_history(
        self,
        company_symbol: str,
        limit: int = 10
    ) -> List[Dict[str, Any]]:
        """Get recent decision history for a company
        
        Args:
            company_symbol: Stock symbol
            limit: Maximum number of results
            
        Returns:
            List of recent decisions
        """
        try:
            # Scroll through all points for this company
            results = self.client.scroll(
                collection_name=self.collection_name,
                scroll_filter={
                    "must": [
                        {
                            "key": "company_symbol",
                            "match": {"value": company_symbol}
                        }
                    ]
                },
                limit=limit,
                with_payload=True,
                with_vectors=False
            )
            
            decisions = []
            for point in results[0]:
                decisions.append({
                    "decision_type": point.payload.get("decision_type"),
                    "decision_data": point.payload.get("decision_data"),
                    "outcome": point.payload.get("outcome"),
                    "timestamp": point.payload.get("timestamp"),
                })
            
            # Sort by timestamp (newest first)
            decisions.sort(key=lambda x: x.get("timestamp", ""), reverse=True)
            
            return decisions
            
        except Exception as e:
            logger.error(f"Failed to get decision history: {e}")
            return []
