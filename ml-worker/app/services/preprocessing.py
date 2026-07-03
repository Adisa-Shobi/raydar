import re
import unicodedata

# ponytail: Sliding window chunking to handle texts of ANY length
_CHUNK_SIZE = 1500
_CHUNK_OVERLAP = 200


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


def chunk_text(text: str) -> list[str]:
    """
    Splits long text into overlapping chunks to bypass GLiNER's 512-token limit.
    """
    if len(text) <= _CHUNK_SIZE:
        return [text]

    chunks = []
    start = 0
    while start < len(text):
        chunks.append(text[start : start + _CHUNK_SIZE])
        start += _CHUNK_SIZE - _CHUNK_OVERLAP
    return chunks
