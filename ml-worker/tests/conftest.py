import pytest
from fastapi.testclient import TestClient
from app.main import app
from app.services.extractor import gliner_service


@pytest.fixture
def client():
    """Provides a FastAPI TestClient."""
    with TestClient(app) as c:
        yield c


@pytest.fixture
def auth_headers():
    """Provides valid internal auth headers."""
    from app.core.config import INTERNAL_TOKEN

    return {"X-Internal-Token": INTERNAL_TOKEN}


@pytest.fixture(autouse=True)
def mock_gliner_service(mocker):
    """
    Automatically mocks the GLiNER inference for ALL tests.
    This prevents the 500MB PyTorch model from loading during the test suite,
    ensuring tests run in <100ms.
    """
    mocker.patch.object(gliner_service, "is_loaded", return_value=True)
    mocker.patch.object(gliner_service, "load_model", return_value=None)
    mocker.patch.object(gliner_service, "unload_model", return_value=None)

    # Mock extract_entities to return a dummy response
    mocker.patch.object(
        gliner_service,
        "extract_entities",
        return_value={
            "entities": {
                "person": [
                    {"text": "Tim Cook", "start": 0, "end": 8, "confidence": 0.99}
                ]
            }
        },
    )

    # Mock extract_json to return a dummy response
    mocker.patch.object(
        gliner_service,
        "extract_json",
        return_value={"Transaction": {"name": "Tim Cook"}},
    )
