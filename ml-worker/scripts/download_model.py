import os
import sys

# Ensure GLiNER2 uses HuggingFace caching properly and disable TTY progress bars that hang Docker
os.environ["HF_XET_HIGH_PERFORMANCE"] = "1"
os.environ["HF_HUB_DISABLE_PROGRESS_BARS"] = "1"

try:
    from gliner2 import GLiNER2

    model_name = os.environ.get("GLINER_MODEL", "fastino/gliner2-base-v1")
    print(f"Downloading and caching {model_name}...")
    GLiNER2.from_pretrained(model_name, trust_remote_code=False)
    print("Download complete.")
except Exception as e:
    print(f"Failed to download model: {e}")
    sys.exit(1)
