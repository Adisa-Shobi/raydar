.PHONY: lint format check run download test

# Run all formatting and linting
lint: format check

# Format code using Ruff
format:
	uv run ruff format .

# Check code using Ruff and fix auto-fixable issues
check:
	uv run ruff check . --fix

# Run the test suite with coverage
test:
	uv run pytest --cov=app tests/

# Download the GLiNER model weights locally
download:
	uv run python scripts/download_model.py

# Run the local development server with hot-reload
run:
	uv run uvicorn app.main:app --reload --port 8763
