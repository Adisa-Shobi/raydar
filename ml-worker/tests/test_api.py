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


def test_extract_structured_success(client, auth_headers):
    payload = {
        "text": "Tim Cook sent 500.",
        "schema": {"name": {"type": "str", "description": "The sender's name"}},
    }
    response = client.post("/v1/extract_structured", headers=auth_headers, json=payload)
    assert response.status_code == 200

    data = response.json()
    assert "name" in data
    assert data["name"] == "Tim Cook"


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
