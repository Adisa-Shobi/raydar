from fastapi import APIRouter, Depends, HTTPException

from app.core.config import CHUNK_OVERLAP, CHUNK_SIZE, THRESHOLD
from app.core.security import verify_token
from app.models.schemas import Entity, ParseRequest, RedactRequest, RedactResponse
from app.services.extractor import gliner_service
from app.services.preprocessing import chunk_text, clean_text_for_inference
import logging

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

    clean_text = clean_text_for_inference(req.text)
    chunks = chunk_text(clean_text)

    schema_entities = {
        label.lower(): description for label, description in req.labels.items()
    }
    label_map = {label.lower(): label for label in req.labels.keys()}

    unique_entities: dict[str, Entity] = {}

    global_offset = 0

    for chunk in chunks:
        try:
            result = gliner_service.extract_entities(
                text=chunk,
                schema_entities=schema_entities,
                threshold=THRESHOLD,
            )
        except Exception:
            logger.exception("Inference failed during entity extraction")
            raise HTTPException(
                status_code=500, detail="Inference service encountered an error"
            )

        for type_key, spans in result.get("entities", {}).items():
            original_label = str(label_map.get(type_key) or type_key.upper())
            for span in spans:
                if isinstance(span, dict):
                    entity_text = span.get("text", "").strip()
                    if not entity_text:
                        continue

                    # Calculate global start/end by adding the chunk offset
                    local_start = span.get("start", 0)
                    local_end = span.get("end", 0)

                    # Only register the first occurrence to preserve the earliest valid bounds
                    if entity_text not in unique_entities:
                        unique_entities[entity_text] = Entity(
                            label=original_label,
                            text=entity_text,
                            start=global_offset + local_start,
                            end=global_offset + local_end,
                            score=round(span.get("confidence", 0.0), 4),
                        )

        global_offset += CHUNK_SIZE - CHUNK_OVERLAP

    return RedactResponse(entities=list(unique_entities.values()))


@router.post("/v1/extract_structured", dependencies=[Depends(verify_token)])
def extract_structured(req: ParseRequest) -> dict:
    if not gliner_service.is_loaded():
        raise HTTPException(status_code=503, detail="Model not loaded")

    clean_text = clean_text_for_inference(req.text)
    # We only process the first chunk for structured extraction to keep it simple,
    # assuming structured bank receipts fit within 1500 chars once HTML is stripped.
    chunks = chunk_text(clean_text)
    chunk = chunks[0] if chunks else ""

    compiled_fields = []
    for field_name, field_data in req.extraction_schema.items():
        compiled_fields.append(
            f"{field_name}::{field_data.type}::{field_data.description}"
        )
    gliner_schema = {"Transaction": compiled_fields}

    try:
        result = gliner_service.extract_json(
            text=chunk,
            gliner_schema=gliner_schema,
        )
    except Exception:
        logger.exception("Inference failed during structured extraction")
        raise HTTPException(
            status_code=500, detail="Inference service encountered an error"
        )

    return result.get("Transaction", {}) if result else {}
