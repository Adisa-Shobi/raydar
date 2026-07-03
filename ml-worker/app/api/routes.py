from fastapi import APIRouter, Depends, HTTPException

from app.core.config import THRESHOLD
from app.core.security import verify_token
from app.models.schemas import Entity, ParseRequest, RedactRequest, RedactResponse
from app.services.extractor import gliner_service
from app.services.preprocessing import clean_text_for_inference, chunk_text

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

    for chunk in chunks:
        try:
            result = gliner_service.extract_entities(
                text=chunk,
                schema_entities=schema_entities,
                threshold=THRESHOLD,
            )
        except Exception as e:
            raise HTTPException(status_code=500, detail=f"Inference failed: {str(e)}")

        for type_key, spans in result.get("entities", {}).items():
            original_label = str(label_map.get(type_key) or type_key.upper())
            for span in spans:
                if isinstance(span, dict):
                    # We just return the exact string matched by GLiNER
                    entity_text = span.get("text", "").strip()
                    if not entity_text:
                        continue

                    # Deduplicate identical strings
                    if entity_text not in unique_entities:
                        unique_entities[entity_text] = Entity(
                            label=original_label,
                            text=entity_text,
                            start=0,  # We no longer track global start/end
                            end=0,
                            score=round(span.get("confidence", 0.0), 4),
                        )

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
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Inference failed: {str(e)}")

    return result.get("Transaction", {}) if result else {}
