import pytest
from app.services.extractor import GLiNERService, gliner_service


@pytest.fixture
def extractor():
    return gliner_service


# ==========================================
# 1. NMS PII Deduplication (Critical)
# ==========================================


def test_nms_exact_overlap(mocker, extractor):
    # Two chunks return the same exact span globally, but with different confidences.
    mocker.patch.object(
        extractor,
        "extract_entities",
        side_effect=[
            {
                "entities": {
                    "person": [
                        {"text": "John Doe", "start": 0, "end": 8, "confidence": 0.5}
                    ]
                }
            },
            {
                "entities": {
                    "person": [
                        {"text": "John Doe", "start": 0, "end": 8, "confidence": 0.9}
                    ]
                }
            },
        ],
    )

    # Use identical global offsets for simplicity: 10
    chunks = [("chunk1 text", 10), ("chunk2 text", 10)]
    merged = extractor.extract_entities_from_chunks(
        chunks, {}, {"person": "A person"}, 0.1
    )

    assert len(merged) == 1
    # Higher confidence should win
    assert merged[0].score == 0.9
    assert merged[0].start == 10
    assert merged[0].end == 18


def test_nms_partial_overlap(mocker, extractor):
    # Span 1: 10-20 (conf 0.6). Span 2: 15-25 (conf 0.8).
    mocker.patch.object(
        extractor,
        "extract_entities",
        side_effect=[
            {
                "entities": {
                    "org": [
                        {"text": "Apple Corp", "start": 0, "end": 10, "confidence": 0.6}
                    ]
                }
            },
            {
                "entities": {
                    "org": [
                        {"text": "Corp Inc", "start": 5, "end": 15, "confidence": 0.8}
                    ]
                }
            },
        ],
    )

    chunks = [("chunk1 text", 10), ("chunk2 text", 10)]
    merged = extractor.extract_entities_from_chunks(chunks, {}, {"org": "An org"}, 0.1)

    assert len(merged) == 1
    assert merged[0].score == 0.8
    assert merged[0].start == 15
    assert merged[0].end == 25


def test_nms_enclosed_overlap(mocker, extractor):
    # Span 1: 10-20. Span 2: 12-18 (enclosed).
    mocker.patch.object(
        extractor,
        "extract_entities",
        side_effect=[
            {
                "entities": {
                    "org": [
                        {"text": "Apple Corp", "start": 0, "end": 10, "confidence": 0.9}
                    ]
                }
            },
            {
                "entities": {
                    "org": [
                        {"text": "pple Cor", "start": 2, "end": 8, "confidence": 0.6}
                    ]
                }
            },
        ],
    )

    chunks = [("chunk1 text", 10), ("chunk2 text", 10)]
    merged = extractor.extract_entities_from_chunks(chunks, {}, {"org": "An org"}, 0.1)

    assert len(merged) == 1
    assert merged[0].score == 0.9
    assert merged[0].start == 10
    assert merged[0].end == 20


def test_nms_no_overlap_same_text(mocker, extractor):
    # Two identical texts but at completely different coordinates. Both must survive!
    mocker.patch.object(
        extractor,
        "extract_entities",
        side_effect=[
            {
                "entities": {
                    "person": [
                        {"text": "John", "start": 0, "end": 4, "confidence": 0.9}
                    ]
                }
            },
            {
                "entities": {
                    "person": [
                        {"text": "John", "start": 0, "end": 4, "confidence": 0.9}
                    ]
                }
            },
        ],
    )

    chunks = [("chunk1 text", 10), ("chunk2 text", 500)]
    merged = extractor.extract_entities_from_chunks(
        chunks, {}, {"person": "A person"}, 0.1
    )

    assert len(merged) == 2
    assert merged[0].start == 10
    assert merged[1].start == 500


# ==========================================
# 2. Structured Extraction Merging (High)
# ==========================================


def test_merge_higher_confidence_overwrite():
    fields = {"amount": "5.00", "date": "2024-01-01"}
    confs = {"amount": 0.6, "date": 0.9}

    c_fields = {"amount": "500.00", "date": "2024-01-02"}
    c_confs = {"amount": 0.9, "date": 0.5}  # Higher amount, lower date

    GLiNERService._merge_chunk_results(fields, confs, {}, c_fields, c_confs, {})

    # Amount should be overwritten
    assert fields["amount"] == "500.00"
    assert confs["amount"] == 0.9
    # Date should be preserved
    assert fields["date"] == "2024-01-01"
    assert confs["date"] == 0.9


def test_merge_null_initialization():
    fields = {"amount": None}
    confs = {}

    c_fields = {"amount": "500.00"}
    c_confs = {"amount": 0.9}

    GLiNERService._merge_chunk_results(fields, confs, {}, c_fields, c_confs, {})

    assert fields["amount"] == "500.00"
    assert confs["amount"] == 0.9


def test_merge_list_normalization():
    fields = {"items": ["Apple", "Banana"]}
    confs = {"items": 0.8}

    c_fields = {"items": ["apple ", "APPLE", "Orange", None]}
    c_confs = {"items": 0.9}

    GLiNERService._merge_chunk_results(fields, confs, {}, c_fields, c_confs, {})

    # "apple ", "APPLE", and None should be deduplicated/dropped
    assert fields["items"] == ["Apple", "Banana", "Orange"]
    assert confs["items"] == 0.9


def test_merge_empty_chunks(mocker, extractor):
    # Mock extract to return entirely empty chunks
    mocker.patch.object(extractor._model, "extract", return_value={})

    chunks = [("chunk1 text", 0), ("chunk2 text", 10)]
    classifications = {"task1": ["a", "b"]}

    class MockField:
        def __init__(self, type_):
            self.type = type_
            self.description = "test"

    fields = {"amount": MockField("str")}

    result = extractor.extract(chunks, fields, classifications, 0.5)

    # Should safely return initialized but empty responses
    assert result["fields"] == {}
    assert result["confidences"] == {}
    assert result["classifications"] == {}
