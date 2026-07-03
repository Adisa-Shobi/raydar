from fastapi import HTTPException, Security
from fastapi.security import APIKeyHeader
from app.core.config import INTERNAL_TOKEN
import secrets

api_key_header = APIKeyHeader(name="X-Internal-Token", auto_error=True)


def verify_token(api_key: str = Security(api_key_header)) -> str:
    """Validates the Zero-Trust internal token using constant-time comparison to prevent timing attacks."""
    if not secrets.compare_digest(api_key, INTERNAL_TOKEN):
        raise HTTPException(status_code=403, detail="Forbidden")
    return api_key
