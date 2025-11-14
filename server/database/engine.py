"""
Database Engine and Connection Management
"""

import structlog
from sqlalchemy import create_engine
from sqlalchemy.ext.asyncio import create_async_engine, AsyncSession
from sqlalchemy.orm import sessionmaker, declarative_base

logger = structlog.get_logger()

Base = declarative_base()
engine = None
SessionLocal = None


async def init_db(config: dict):
    """Initialize database connection pool."""
    global engine, SessionLocal
    
    db_config = config
    database_url = (
        f"postgresql+asyncpg://{db_config['user']}:{db_config['password']}"
        f"@{db_config['host']}:{db_config['port']}/{db_config['name']}"
    )
    
    engine = create_async_engine(
        database_url,
        pool_size=db_config.get('pool_size', 20),
        max_overflow=db_config.get('max_overflow', 10),
        echo=False
    )
    
    SessionLocal = sessionmaker(
        engine,
        class_=AsyncSession,
        expire_on_commit=False
    )
    
    logger.info("Database connection initialized")


async def close_db():
    """Close database connection pool."""
    global engine
    
    if engine:
        await engine.dispose()
        logger.info("Database connection closed")


async def get_db():
    """Get database session."""
    async with SessionLocal() as session:
        try:
            yield session
            await session.commit()
        except Exception:
            await session.rollback()
            raise
        finally:
            await session.close()
