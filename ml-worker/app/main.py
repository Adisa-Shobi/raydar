import logging
import threading
from contextlib import asynccontextmanager
import torch
from fastapi import FastAPI
from app.core.config import LOG_LEVEL, TORCH_NUM_THREADS
from app.core.cpu import detect_cpu_quota
from app.api.routes import router
from app.services.extractor import gliner_service

logging.basicConfig(
    level=LOG_LEVEL,
    format="%(asctime)s %(levelname)s %(name)s %(message)s",
)
logger = logging.getLogger(__name__)


@asynccontextmanager
async def lifespan(app: FastAPI):
    logger.info("log level set to %s (set LOG_LEVEL env var to change)", LOG_LEVEL)
    num_threads = TORCH_NUM_THREADS or detect_cpu_quota()
    torch.set_num_threads(num_threads)
    logger.info(
        "torch threads pinned to %d (set TORCH_NUM_THREADS to override)", num_threads
    )
    threading.Thread(target=gliner_service.load_model, daemon=True).start()
    yield
    gliner_service.unload_model()


app = FastAPI(lifespan=lifespan)
app.include_router(router)
