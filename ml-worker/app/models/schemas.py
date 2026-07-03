from pydantic import BaseModel, Field


class RedactRequest(BaseModel):
    text: str = Field(
        max_length=50000,
        description="The raw email text, strictly limited to 50KB to prevent ReDoS/OOM.",
    )
    labels: dict[str, str]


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
