# Diana monorepo: backend/ (Go game server) and frontend/ (Cozynet web UI and API).
# Each half also works on its own: make -C backend ..., cd frontend && pnpm ...

.PHONY: all install build build-backend build-frontend test check check-backend check-frontend \
	deploy deploy-backend deploy-frontend rollback-backend rollback-frontend status setup-ci clean

all: build

install:
	cd frontend && pnpm install --frozen-lockfile

build: build-backend build-frontend

build-backend:
	$(MAKE) -C backend build

build-frontend:
	cd frontend && pnpm run build

# Set DIANA_TEST_PG to a test database to run the backend's DB tests (see backend/Makefile).
test:
	$(MAKE) -C backend test

check: check-backend check-frontend

check-backend:
	cd backend && test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	$(MAKE) -C backend vet test

# The SQL check needs DATABASE_URL pointing at a database migrated with backend's schema.
check-frontend:
	cd frontend && pnpm run typecheck
	@if [ -n "$$DATABASE_URL" ]; then cd frontend && pnpm run check:sql; \
	else echo "DATABASE_URL not set; skipping the SQL check"; fi

# Backend first: it runs the migrations the frontend's queries may need.
deploy:
	backend/deploy/deploy.sh
	frontend/deploy/deploy.sh

deploy-backend:
	backend/deploy/deploy.sh

deploy-frontend:
	frontend/deploy/deploy.sh

rollback-backend:
	backend/deploy/deploy.sh --rollback

rollback-frontend:
	frontend/deploy/deploy.sh --rollback

status:
	backend/deploy/deploy.sh --status

setup-ci:
	scripts/setup-ci.sh

clean:
	$(MAKE) -C backend clean
	rm -rf frontend/build frontend/dist
