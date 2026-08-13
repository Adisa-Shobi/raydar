import os

PROJECT_DESC = "ML microservice for parsing transactions and redacting PII"
LOG_LEVEL = os.environ.get("LOG_LEVEL", "INFO").upper()
MODEL_NAME = os.environ.get("GLINER_MODEL", "fastino/gliner2-base-v1")
THRESHOLD = float(os.environ.get("GLINER_THRESHOLD", "0.5"))
STRUCTURED_THRESHOLD = float(os.environ.get("GLINER_STRUCTURED_THRESHOLD", "0.45"))
INTERNAL_TOKEN = os.environ["ML_WORKER_SECRET_TOKEN"]

CHUNK_SIZE = int(os.environ.get("ML_CHUNK_SIZE", "6000"))
CHUNK_OVERLAP = int(os.environ.get("ML_CHUNK_OVERLAP", "500"))

# 0 = auto-detect from the container's actual CPU quota (see main.py). Set explicitly
# if the host's core count is ever wrong under a different container runtime.
TORCH_NUM_THREADS = int(os.environ.get("TORCH_NUM_THREADS", "0"))

QUANTIZE_MODEL = os.environ.get("QUANTIZE_MODEL", "false").lower() == "true"
