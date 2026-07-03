import threading
from contextlib import asynccontextmanager
from fastapi import FastAPI
from app.api.routes import router
from app.services.extractor import gliner_service


@asynccontextmanager
async def lifespan(app: FastAPI):
    threading.Thread(target=gliner_service.load_model, daemon=True).start()
    yield
    gliner_service.unload_model()


app = FastAPI(lifespan=lifespan)
app.include_router(router)
