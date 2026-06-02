.PHONY: build test bench run lint dev backup migrate loadtest pin-check

build:
	go build -o bin/server ./cmd/server

test:
	@go list ./... | grep -v '/web/node_modules/' | xargs go test -race -count=1 -v

bench:
	go test ./internal/... -bench=. -benchmem -benchtime=5s

run:
	go run ./cmd/server

lint:
	@go list ./... | grep -v '/web/node_modules/' | xargs go vet

dev:
	@echo "Starting backend and frontend..."
	@go run ./cmd/server &
	@cd web && npm run dev

backup:
	go run ./cmd/admin backup --db $${DB_PATH:-data/cache-engine.db} --out $${BACKUP_OUT:-backups/cache-engine.sqlite3}

migrate:
	go run ./cmd/admin migrate --db $${DB_PATH:-data/cache-engine.db}

loadtest:
	go run ./cmd/loadtest $${LOADTEST_ARGS}

DEPLOY_DIR ?= ../deploy

DEPLOY_DIR ?= ../deploy

# A "real" tag is a semantic version (vX.Y.Z or vX.Y.Z-prerelease+build)
# or a 7-40 char hex commit SHA. Anything else (REPLACE_*, latest, local)
# is treated as a placeholder and fails the check.
pin-check:
	@echo "Checking image references in $(DEPLOY_DIR) (excludes overlays/)..."
	@fail=0; \
	grep -rn 'image:' $(DEPLOY_DIR) --include='*.yaml' --exclude-dir=overlays 2>/dev/null > /tmp/pin-check-hits.txt || true; \
	while IFS= read -r raw; do \
	  line=$${raw%%#*}; \
	  case "$$line" in \
	    *image:*@sha256:*) ;; \
	    *image:*:v[0-9]*.[0-9]*.[0-9]*) ;; \
	    *image:*:[0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]*) ;; \
	    *image:* ) echo "  unpinned: $$raw"; fail=1 ;; \
	    *image:*:*) echo "  unpinned: $$raw"; fail=1 ;; \
	  esac; \
	done < /tmp/pin-check-hits.txt; \
	rm -f /tmp/pin-check-hits.txt; \
	if [ $$fail -eq 0 ]; then \
	  echo "All image references in $(DEPLOY_DIR) (excluding overlays) are digest or version pinned."; \
	else \
	  echo "ERROR: unpinned image references found. Production deployments must pin by digest or version."; \
	  echo "Hint: use DEPLOY_DIR=/path/to/deploy to override the search root."; \
	  exit 1; \
	fi
