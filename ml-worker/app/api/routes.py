import logging
import time
from fastapi import APIRouter, Depends, HTTPException

from app.core.config import THRESHOLD, STRUCTURED_THRESHOLD
from app.core.security import verify_token
from app.models.schemas import (
    ParseRequest,
    RedactRequest,
    RedactResponse,
    StructuredResponse,
)
from app.services.extractor import gliner_service
from app.services.preprocessing import chunk_text, clean_text_for_inference

logger = logging.getLogger(__name__)

router = APIRouter()


@router.get("/health")
def health() -> str:
    if not gliner_service.is_loaded():
        raise HTTPException(status_code=503, detail="model loading")
    return "ok"


@router.post(
    "/v1/extract_entities",
    response_model=RedactResponse,
    dependencies=[Depends(verify_token)],
)
def extract_entities(req: RedactRequest) -> RedactResponse:
    if not gliner_service.is_loaded():
        raise HTTPException(status_code=503, detail="Model not loaded")

    start = time.monotonic()
    clean_text = clean_text_for_inference(req.text)
    chunks = chunk_text(clean_text)
    logger.debug(
        "extract_entities: %d chars -> %d chunk(s)", len(req.text), len(chunks)
    )

    schema_entities = {
        label.lower(): description for label, description in req.labels.items()
    }
    label_map = {label.lower(): label for label in req.labels.keys()}

    try:
        entities = gliner_service.extract_entities_from_chunks(
            chunks=chunks,
            label_map=label_map,
            schema_entities=schema_entities,
            threshold=req.threshold if req.threshold is not None else THRESHOLD,
        )
    except Exception:
        logger.exception("Inference failed during entity extraction")
        raise HTTPException(
            status_code=500, detail="Inference service encountered an error"
        )

    logger.debug(
        "extract_entities: done in %.1fms, %d entities",
        (time.monotonic() - start) * 1000,
        len(entities),
    )
    return RedactResponse(entities=entities)


@router.post("/v1/extract_structured", dependencies=[Depends(verify_token)])
def extract_structured(req: ParseRequest) -> dict:
    if not gliner_service.is_loaded():
        raise HTTPException(status_code=503, detail="Model not loaded")

    start = time.monotonic()
    clean_text = clean_text_for_inference(req.text)
    # Full sliding window: long receipts can carry the amount/table at the bottom,
    # so every chunk is processed and results merge by highest confidence.
    chunks = chunk_text(clean_text)
    logger.debug(
        "extract_structured: %d chars -> %d chunk(s)", len(req.text), len(chunks)
    )

    try:
        result = gliner_service.extract(
            chunks=chunks,
            fields=req.extraction_schema,
            classifications=req.classifications or {},
            threshold=req.threshold
            if req.threshold is not None
            else STRUCTURED_THRESHOLD,
        )
    except Exception:
        logger.exception("Inference failed during structured extraction")
        raise HTTPException(
            status_code=500, detail="Inference service encountered an error"
        )

    logger.debug(
        "extract_structured: done in %.1fms", (time.monotonic() - start) * 1000
    )
    if req.classifications:
        return StructuredResponse(**result).model_dump()
    return result
