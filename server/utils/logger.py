"""
Structured Logging Configuration
"""

import logging
import structlog
from pathlib import Path


def setup_logging(config: dict):
    """Configure structured logging."""
    
    log_level = config.get("level", "INFO")
    log_path = Path(config.get("path", "./logs"))
    log_path.mkdir(parents=True, exist_ok=True)
    
    logging.basicConfig(
        format="%(message)s",
        level=getattr(logging, log_level),
        handlers=[
            logging.FileHandler(log_path / "server.log"),
            logging.StreamHandler()
        ]
    )
    
    structlog.configure(
        processors=[
            structlog.stdlib.filter_by_level,
            structlog.stdlib.add_logger_name,
            structlog.stdlib.add_log_level,
            structlog.stdlib.PositionalArgumentsFormatter(),
            structlog.processors.TimeStamper(fmt="iso"),
            structlog.processors.StackInfoRenderer(),
            structlog.processors.format_exc_info,
            structlog.processors.UnicodeDecoder(),
            structlog.processors.JSONRenderer()
        ],
        context_class=dict,
        logger_factory=structlog.stdlib.LoggerFactory(),
        cache_logger_on_first_use=True,
    )
