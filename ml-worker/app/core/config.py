import os

PROJECT_DESC = "ML microservice for parsing transactions and redacting PII"
MODEL_NAME = os.environ.get("GLINER_MODEL", "fastino/gliner2-base-v1")
THRESHOLD = float(os.environ.get("GLINER_THRESHOLD", "0.5"))
INTERNAL_TOKEN = os.environ["ML_WORKER_SECRET_TOKEN"]

CHUNK_SIZE = int(os.environ.get("ML_CHUNK_SIZE", "6000"))
CHUNK_OVERLAP = int(os.environ.get("ML_CHUNK_OVERLAP", "500"))
