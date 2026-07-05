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
    assert chunks[0] == ("Small text", 0)


def test_chunk_text_large():
    # CHUNK_SIZE is 6000, CHUNK_OVERLAP is 500
    # Generate a string > 6000 characters to trigger chunking
    # We add a space at index 5990 to test the space-snapping logic
    part1 = "A" * 5990 + " "
    part2 = "B" * 1000
    text = part1 + part2

    chunks = chunk_text(text)

    # Should split into two chunks because total length is ~7000
    assert len(chunks) == 2

    # Chunk 1: Starts at 0, ends at the space (index 5990)
    assert chunks[0][0] == "A" * 5990
    assert chunks[0][1] == 0

    # Chunk 2:
    # end=5990. Overlap math: start = 5990 - 500 = 5490.
    # No space between 5490 and 5990, so it snaps to end (5990).
    # Then next iteration text[5990:] is " B...B".
    # Wait, text[5990] is ' '.
    # If start is 5990, text[5990: 5990+6000] starts with a space.
    assert chunks[1][1] == 5990


def test_chunk_text_edge_cases_and_offsets(mocker):
    # Mock the chunk sizes to very small values to easily test sliding window logic
    import app.services.preprocessing as pre

    mocker.patch.object(pre, "CHUNK_SIZE", 10)
    mocker.patch.object(pre, "CHUNK_OVERLAP", 3)

    edge_cases = [
        "1234567890",  # exactly chunk size
        "123456789012345",  # no spaces
        "123 567 901 345",  # evenly spaced
        "12 4567890123456 89",  # space outside the chunk size
        " 23456789012345 ",  # leading/trailing spaces
        "123       012   67",  # multiple consecutive spaces
        "word " * 10,  # multiple words
    ]

    for text in edge_cases:
        chunks = pre.chunk_text(text)

        covered = set()
        for chunk_str, global_offset in chunks:
            # 1. Exact mismatch verification: The slice from original string must perfectly match
            # This mathematically proves that global_offset is never corrupted!
            assert text[global_offset : global_offset + len(chunk_str)] == chunk_str

            # Record character coverage
            for i in range(global_offset, global_offset + len(chunk_str)):
                covered.add(i)

        # 2. Complete Coverage Verification
        # Every single character in the original string MUST be processed by at least one chunk
        assert len(covered) == len(text), f"Dropped characters in text: '{text}'"
