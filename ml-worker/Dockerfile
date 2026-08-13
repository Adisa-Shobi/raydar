# Use Python 3.12 slim for a minimal base image
FROM python:3.12-slim

# Set environment variables
ENV PYTHONUNBUFFERED=1
ENV PYTHONDONTWRITEBYTECODE=1
# Force HuggingFace cache into the app directory so it isn't lost
ENV HF_HOME=/app/.cache/huggingface
# Define the model to bake in
ENV GLINER_MODEL=fastino/gliner2-base-v1

WORKDIR /app

# Install uv (Astral's fast Python package manager)
RUN pip install --no-cache-dir uv

# Create non-root user and prepare directories
RUN useradd -m -u 1001 appuser && \
    mkdir -p /app/.cache/huggingface && \
    chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Copy dependency files first to leverage Docker layer caching
# Numeric uid:gid, not appuser:appuser -- Modal's builder doesn't resolve named users.
COPY --chown=1001:1001 pyproject.toml uv.lock ./

# Install dependencies using uv sync --frozen and clear cache
RUN uv sync --frozen --no-dev --no-cache

# Copy application source code
COPY --chown=1001:1001 app/ ./app/
COPY --chown=1001:1001 scripts/ ./scripts/
COPY --chown=1001:1001 logging_config.json ./

# Activate the venv directly instead of via `uv run`, which re-syncs (and
# re-checks the network) on every invocation -- including every cold start.
ENV PATH="/app/.venv/bin:$PATH"
ENV PYTHONPATH=/app

# Bake the model into the image so cold starts don't hit HuggingFace.
RUN python scripts/download_model.py

# Expose the port matching the spike tests
EXPOSE 8763

# Run the FastAPI application using uvicorn
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8763", "--log-config", "logging_config.json"]
