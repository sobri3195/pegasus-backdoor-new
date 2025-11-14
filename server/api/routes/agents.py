"""
Agents API Routes
Manage connected agents and remote operations.
"""

import structlog
from fastapi import APIRouter, HTTPException, status
from pydantic import BaseModel

router = APIRouter()
logger = structlog.get_logger()


class ConnectRequest(BaseModel):
    reason: str
    duration: int


class Agent(BaseModel):
    id: str
    name: str
    status: str
    os: str
    last_seen: str
    consent_granted: bool


@router.get("/")
async def list_agents():
    """List all agents with user consent."""
    logger.info("Listing agents")
    
    agents = [
        Agent(
            id="agent-001",
            name="Office-PC-01",
            status="online",
            os="Windows 11",
            last_seen="2024-01-15T10:30:00Z",
            consent_granted=True
        )
    ]
    
    return {"agents": agents, "total": len(agents)}


@router.get("/{agent_id}")
async def get_agent(agent_id: str):
    """Get details of a specific agent."""
    logger.info("Getting agent details", agent_id=agent_id)
    
    return {
        "id": agent_id,
        "name": "Office-PC-01",
        "status": "online",
        "os": "Windows 11",
        "consent_granted": True,
        "metrics": {
            "cpu": 45.2,
            "memory": 62.1,
            "disk": 75.8
        }
    }


@router.post("/{agent_id}/connect")
async def connect_to_agent(agent_id: str, request: ConnectRequest):
    """
    Request connection to an agent.
    Requires user approval via notification.
    """
    logger.info(
        "Connection requested",
        agent_id=agent_id,
        reason=request.reason,
        duration=request.duration
    )
    
    return {
        "message": "Connection request sent",
        "status": "pending_approval",
        "request_id": "req-123"
    }


@router.post("/{agent_id}/disconnect")
async def disconnect_from_agent(agent_id: str):
    """Disconnect from an agent."""
    logger.info("Disconnect requested", agent_id=agent_id)
    
    return {"message": "Disconnected successfully"}
