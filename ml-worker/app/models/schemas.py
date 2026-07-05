from typing import Any
from pydantic import BaseModel, Field, field_validator


class RedactRequest(BaseModel):
    text: str = Field(
        max_length=50000,
        description="The raw email text, strictly limited to 50KB to prevent ReDoS/OOM.",
    )
    labels: dict[str, str]
    threshold: float | None = Field(
        default=None,
        ge=0.0,
        le=1.0,
        description="Override the default extraction threshold.",
    )


class Entity(BaseModel):
    label: str
    text: str
    start: int
    end: int
    score: float


class RedactResponse(BaseModel):
    entities: list[Entity]


class SchemaField(BaseModel):
    type: str
    description: str


class ParseRequest(BaseModel):
    text: str = Field(
        max_length=50000,
        description="The raw email text, strictly limited to 50KB to prevent ReDoS/OOM.",
    )
    extraction_schema: dict[str, SchemaField] = Field(alias="schema")
    classifications: dict[str, list[str]] | None = None
    threshold: float | None = Field(
        default=None,
        ge=0.0,
        le=1.0,
        description="Override the default extraction threshold. Defaults to 0.0 for structured data.",
    )

    @field_validator("classifications")
    def validate_classifications(
        cls, v: dict[str, list[str]] | None
    ) -> dict[str, list[str]] | None:
        if v is None:
            return v
        if len(v) > 8:
            raise ValueError("Too many classification tasks (maximum is 8)")
        for task, labels in v.items():
            if not task.strip():
                raise ValueError("Task name cannot be empty")
            if len(task) > 128:
                raise ValueError("Task name too long (maximum 128 chars)")
            if len(labels) < 2 or len(labels) > 64:
                raise ValueError(f"Task '{task}' must have between 2 and 64 labels")
            for label in labels:
                if not label.strip():
                    raise ValueError(f"Label in task '{task}' cannot be empty")
                if len(label) > 128:
                    raise ValueError(
                        f"Label '{label}' in task '{task}' too long (maximum 128 chars)"
                    )
        return v


class ClassificationResult(BaseModel):
    label: str
    confidence: float


class StructuredResponse(BaseModel):
    fields: dict[str, Any]
    confidences: dict[str, float]
    classifications: dict[str, ClassificationResult]
