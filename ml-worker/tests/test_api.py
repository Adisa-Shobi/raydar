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
