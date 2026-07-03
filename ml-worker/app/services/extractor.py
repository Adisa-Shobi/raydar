import threading
from gliner2 import GLiNER2
from app.core.config import MODEL_NAME


class GLiNERService:
    """
    Encapsulates the GLiNER ML Model and manages the PyTorch threading lock
    to prevent CPU thrashing during concurrent API requests.
    """

    def __init__(self):
        self._model = None
        self._lock = threading.Lock()

    def load_model(self):
        if not self._model:
            with self._lock:
                # Double-check inside the lock to prevent a race condition
                if not self._model:
                    print(f"Loading {MODEL_NAME}...", flush=True)
                    self._model = GLiNER2.from_pretrained(
                        MODEL_NAME, trust_remote_code=False
                    )
                    print("Model loaded and ready.", flush=True)

    def unload_model(self):
        self._model = None

    def is_loaded(self) -> bool:
        return self._model is not None

    def extract_entities(
        self, text: str, schema_entities: dict, threshold: float
    ) -> dict:
        with self._lock:
            return self._model.extract_entities(
                text,
                schema_entities,
                include_spans=True,
                include_confidence=True,
                threshold=threshold,
            )

    def extract_json(self, text: str, gliner_schema: dict) -> dict:
        with self._lock:
            return self._model.extract_json(
                text,
                gliner_schema,
                include_confidence=True,
            )


# Singleton instance
gliner_service = GLiNERService()
