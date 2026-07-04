def test_health_check(client):
    response = client.get("/health")
    assert response.status_code == 200
    assert response.json() == "ok"


def test_missing_auth_token(client):
    response = client.post(
        "/v1/extract_entities", json={"text": "Hello", "labels": {"person": "Human"}}
    )
    assert response.status_code == 401
    assert response.json()["detail"] == "Not authenticated"


def test_invalid_auth_token(client):
    response = client.post(
        "/v1/extract_entities",
        headers={"X-Internal-Token": "wrong"},
        json={"text": "Hello", "labels": {"person": "Human"}},
    )
    assert response.status_code == 403
    assert response.json()["detail"] == "Forbidden"


def test_extract_entities_success(client, auth_headers):
    payload = {
        "text": "Tim Cook works at Apple.",
        "labels": {"person": "A human being"},
    }
    response = client.post("/v1/extract_entities", headers=auth_headers, json=payload)
    assert response.status_code == 200

    data = response.json()
    assert "entities" in data
    assert len(data["entities"]) == 1

    entity = data["entities"][0]
    assert entity["text"] == "Tim Cook"
    # Notice the label case-matching logic in the API maps "person" back to "person"
    assert entity["label"] == "person"
    assert entity["score"] == 0.99


def test_extract_structured_legacy_success(client, auth_headers):
    payload = {
        "text": "Tim Cook sent 500.",
        "schema": {"name": {"type": "str", "description": "The sender's name"}},
    }
    response = client.post("/v1/extract_structured", headers=auth_headers, json=payload)
    assert response.status_code == 200

    data = response.json()
    assert "name" in data
    assert data["name"] == "Tim Cook"


def test_extract_structured_with_classifications(client, auth_headers):
    payload = {
        "text": "Tim Cook sent 500.",
        "schema": {"name": {"type": "str", "description": "The sender's name"}},
        "classifications": {"transaction_type": ["debit", "credit"]},
    }
    response = client.post("/v1/extract_structured", headers=auth_headers, json=payload)
    assert response.status_code == 200

    data = response.json()
    assert "fields" in data
    assert data["fields"]["name"] == "Tim Cook"
    assert "confidences" in data
    assert data["confidences"]["name"] == 0.99
    assert "classifications" in data
    assert data["classifications"]["transaction_type"]["label"] == "debit"
    assert data["classifications"]["transaction_type"]["confidence"] == 0.95


def test_extract_structured_missing_field_and_unresolved_task(
    client, auth_headers, mocker
):
    from app.services.extractor import gliner_service

    mocker.patch.object(
        gliner_service._model,
        "extract",
        return_value={
            "record": [
                {
                    "name": {"text": "Tim Cook", "confidence": 0.99},
                    "description": None,
                }
            ],
            "transaction_type": {"label": "debit", "confidence": 0.95},
        },
    )

    payload = {
        "text": "Tim Cook sent 500.",
        "schema": {
            "name": {"type": "str", "description": "The sender's name"},
            "description": {"type": "str", "description": "A note"},
        },
        "classifications": {
            "transaction_type": ["debit", "credit"],
            "category": ["food", "travel"],
        },
    }
    response = client.post("/v1/extract_structured", headers=auth_headers, json=payload)
    assert response.status_code == 200

    data = response.json()
    # A field the model didn't find stays in fields but must not carry confidence.
    assert data["fields"]["description"] is None
    assert "description" not in data["confidences"]
    # A requested task the model didn't resolve is omitted entirely.
    assert "category" not in data["classifications"]


def test_extract_structured_merges_across_chunks(client, auth_headers, mocker):
    from app.services.extractor import gliner_service

    results = [
        {
            "record": [
                {
                    "name": {"text": "Tim Cook", "confidence": 0.9},
                    "amount": None,
                }
            ],
            "transaction_type": {"label": "credit", "confidence": 0.4},
        },
        {
            "record": [
                {
                    "name": {"text": "T. Cook", "confidence": 0.3},
                    "amount": {"text": "500", "confidence": 0.95},
                }
            ],
            "transaction_type": {"label": "debit", "confidence": 0.9},
        },
    ]
    mocker.patch.object(gliner_service._model, "extract", side_effect=results)

    payload = {
        "text": "A" * 2000,  # two chunks
        "schema": {
            "name": {"type": "str", "description": "The sender's name"},
            "amount": {"type": "str", "description": "The amount"},
        },
        "classifications": {"transaction_type": ["debit", "credit"]},
    }
    response = client.post("/v1/extract_structured", headers=auth_headers, json=payload)
    assert response.status_code == 200

    data = response.json()
    # Highest-confidence chunk wins per field.
    assert data["fields"]["name"] == "Tim Cook"
    assert data["confidences"]["name"] == 0.9
    # A field only found past the first chunk is no longer lost.
    assert data["fields"]["amount"] == "500"
    assert data["confidences"]["amount"] == 0.95
    assert data["classifications"]["transaction_type"]["label"] == "debit"


def test_extract_structured_validation_errors(client, auth_headers):
    # Too many tasks
    payload = {
        "text": "Tim Cook",
        "schema": {},
        "classifications": {f"task_{i}": ["a", "b"] for i in range(10)},
    }
    res = client.post("/v1/extract_structured", headers=auth_headers, json=payload)
    assert res.status_code == 422

    # Too few labels
    payload["classifications"] = {"task": ["a"]}
    res = client.post("/v1/extract_structured", headers=auth_headers, json=payload)
    assert res.status_code == 422

    # Label too long
    payload["classifications"] = {"task": ["a", "b" * 200]}
    res = client.post("/v1/extract_structured", headers=auth_headers, json=payload)
    assert res.status_code == 422


def test_validation_error_missing_fields(client, auth_headers):
    payload = {"text": "Missing labels"}
    response = client.post("/v1/extract_entities", headers=auth_headers, json=payload)
    assert response.status_code == 422


def test_global_offsets_across_chunks(client, auth_headers, mocker):
    from app.services.extractor import gliner_service

    call_count = 0

    def side_effect(text, schema_entities, threshold):
        nonlocal call_count
        call_count += 1
        if call_count == 1:
            return {
                "entities": {
                    "person": [
                        {"text": "Alice", "start": 10, "end": 15, "confidence": 0.9}
                    ]
                }
            }
        elif call_count == 2:
            return {
                "entities": {
                    "person": [{"text": "Bob", "start": 5, "end": 8, "confidence": 0.8}]
                }
            }
        return {"entities": {}}

    mocker.patch.object(gliner_service, "extract_entities", side_effect=side_effect)

    payload = {"text": "A" * 2000, "labels": {"person": "A human"}}

    response = client.post("/v1/extract_entities", headers=auth_headers, json=payload)
    assert response.status_code == 200

    entities = response.json()["entities"]
    assert len(entities) == 2

    alice = next(e for e in entities if e["text"] == "Alice")
    assert alice["start"] == 10
    assert alice["end"] == 15

    bob = next(e for e in entities if e["text"] == "Bob")
    # global_offset for chunk 2 = CHUNK_SIZE (1500) - CHUNK_OVERLAP (200) = 1300
    # 1300 + 5 = 1305
    assert bob["start"] == 1305
    assert bob["end"] == 1308


def test_global_offsets_deduplication(client, auth_headers, mocker):
    from app.services.extractor import gliner_service

    call_count = 0

    def side_effect(text, schema_entities, threshold):
        nonlocal call_count
        call_count += 1
        if call_count == 1:
            return {
                "entities": {
                    "person": [
                        {"text": "Charlie", "start": 10, "end": 17, "confidence": 0.9}
                    ]
                }
            }
        elif call_count == 2:
            return {
                "entities": {
                    "person": [
                        {"text": "Charlie", "start": 5, "end": 12, "confidence": 0.8}
                    ]
                }
            }
        return {"entities": {}}

    mocker.patch.object(gliner_service, "extract_entities", side_effect=side_effect)

    payload = {"text": "A" * 2000, "labels": {"person": "A human"}}

    response = client.post("/v1/extract_entities", headers=auth_headers, json=payload)
    assert response.status_code == 200

    entities = response.json()["entities"]
    assert len(entities) == 1

    charlie = entities[0]
    assert charlie["text"] == "Charlie"
    assert charlie["start"] == 10
    assert charlie["end"] == 17
