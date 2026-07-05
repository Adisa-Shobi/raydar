import re
import unicodedata

from app.core.config import CHUNK_OVERLAP, CHUNK_SIZE


def _normalize_unicode(text: str) -> str:
    """
    Folds stylized fonts (NFKC) and strips invisible control characters
    and zero-width spaces that cause BPE tokenization divergence.
    """
    text = unicodedata.normalize("NFKC", text)
    return re.sub(r"[\x00-\x08\x0b\x0c\x0e-\x1f\x7f-\x9f\u200b-\u200f\ufeff]", "", text)


def _collapse_whitespace(text: str) -> str:
    """Condenses multiple spaces and newlines to keep token count tight."""
    return re.sub(r"\s+", " ", text).strip()


def clean_text_for_inference(raw_text: str) -> str:
    """
    Minimal clean-up before GLiNER inference.
    Assumes HTML has ALREADY been stripped by the Go caller.
    """
    if not raw_text:
        return ""

    text = _normalize_unicode(raw_text)
    text = _collapse_whitespace(text)
    return text


def chunk_text(text: str) -> list[tuple[str, int]]:
    """
    Splits long text into overlapping chunks to bypass GLiNER's token limit.
    Ensures that splitting snaps to word boundaries without corrupting character offsets.
    Returns a list of (chunk_string, global_start_index).
    """
    if len(text) <= CHUNK_SIZE:
        return [(text, 0)]

    chunks = []
    start = 0
    text_len = len(text)

    while start < text_len:
        end = min(start + CHUNK_SIZE, text_len)

        if end < text_len:
            # Snap backward to the nearest space
            space_idx = text.rfind(" ", start, end)
            if space_idx != -1 and space_idx > start:
                end = space_idx

        chunks.append((text[start:end], start))

        if end == text_len:
            break

        # Calculate overlap for the next chunk
        start = end - CHUNK_OVERLAP
        if start < 0:
            start = 0

        # Snap forward to the nearest space to start cleanly
        space_idx = text.find(" ", start, end)
        if space_idx != -1:
            start = space_idx + 1
        else:
            start = end

    return chunks
