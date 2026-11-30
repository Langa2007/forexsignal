.PHONY: dev start setup backend frontend python python-setup test build clean

# Start the entire development environment
dev:
	@bash scripts/dev.sh

start: dev

# Install project dependencies
setup:
	go mod download
	cd web && npm install

# Start only the Go backend (loads .env automatically)
backend:
	@if [ -f .env ]; then export $$(grep -v '^\s*#' .env | grep -v '^\s*$$' | xargs) 2>/dev/null; fi; go run ./cmd/server

# Start only the frontend
frontend:
	cd web && npm run dev -- --host 0.0.0.0 --port 3000 --strictPort

# Start the Python service (set PYTHON_ENTRY to its entry point)
python:
	@if [ -z "$(PYTHON_ENTRY)" ]; then \
		echo "Specify the Python entry point, e.g. make python PYTHON_ENTRY=app.py"; \
		exit 1; \
	fi
	cd python && .venv/bin/python $(PYTHON_ENTRY)

# Set up Python environment
python-setup:
	cd python && python3 -m venv .venv
	cd python && .venv/bin/pip install --upgrade pip
	@if [ -f python/requirements.txt ]; then \
		cd python && .venv/bin/pip install -r requirements.txt; \
	fi

# Run Go tests
test:
	go test ./...

# Build Go backend and frontend
build:
	go build ./...
	cd web && npm run build

# Remove generated dependencies and build files
clean:
	rm -rf web/node_modules
	rm -rf web/dist
	rm -rf python/.venv