"""Modal deployment for ml-worker.

    uv run modal serve modal_app.py::stub    # hot-reload dev loop
    uv run modal deploy modal_app.py::stub   # persistent deployment

The Modal secret ("raydar-ml-worker") is kept in sync by CI, not created by
hand -- see .github/workflows/deploy-ml-worker.yml.
"""

from pathlib import Path

import modal

# NOT `app` -- collides with the local `app/` package that gets imported below.
stub = modal.App("raydar-ml-worker")

# from_dockerfile resolves both the Dockerfile and its build context relative
# to context_dir, not to CWD -- pin it so `modal deploy` works regardless of
# which directory it's invoked from.
HERE = Path(__file__).parent
image = modal.Image.from_dockerfile(HERE / "Dockerfile", context_dir=HERE)


@stub.cls(
    image=image,
    cpu=2,
    # Measured locally: idle ~1.6GB, worst-case multi-chunk extraction ~1.9GB.
    # main.tf's 4096 was never measured -- this halves it with headroom.
    memory=2048,
    secrets=[modal.Secret.from_name("raydar-ml-worker")],
    enable_memory_snapshot=True,
    scaledown_window=300,  # idle 5 min before teardown; absorbs bursts of asynq jobs
    max_containers=10,
)
@modal.concurrent(max_inputs=1)  # extractor.py serializes on one lock anyway
class MLWorker:
    @modal.enter(snap=True)
    def load(self):
        from app.services.extractor import gliner_service

        gliner_service.load_model()

    @modal.asgi_app()
    def serve(self):
        from app.main import app as fastapi_app

        return fastapi_app
