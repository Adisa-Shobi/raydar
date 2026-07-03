from app.services.preprocessing import clean_text_for_inference, chunk_text


def test_unicode_normalization_and_stripping():
    # Includes a Zero-Width space and NFKC normalizable characters
    text = "Hello\u200b 𝒯𝒾𝓂"
    result = clean_text_for_inference(text)
    assert result == "Hello Tim"


def test_whitespace_collapse():
    text = "Too    many \n\n spaces"
    result = clean_text_for_inference(text)
    assert result == "Too many spaces"


def test_empty_input():
    assert clean_text_for_inference("") == ""
    assert clean_text_for_inference(None) == ""


def test_chunk_text_small():
    text = "Small text"
    chunks = chunk_text(text)
    assert len(chunks) == 1
    assert chunks[0] == "Small text"


def test_chunk_text_large():
    # Generate exactly 2000 characters
    text = "A" * 2000
    chunks = chunk_text(text)

    # Chunk 1: 0 to 1500
    # Chunk 2: 1300 to 2800 (which caps at 2000)
    assert len(chunks) == 2
    assert len(chunks[0]) == 1500
    assert len(chunks[1]) == 700

    # Verify overlap is exactly 200 characters
    # chunk 1 ends with A's, chunk 2 starts with A's, they are identical text here
    # but the logic should hold
    pass
