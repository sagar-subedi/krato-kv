# Course-local Makefile. Run targets with `make -C course <target>` from the repo root,
# or `make <target>` from inside course/. Kept separate so the root Makefile is untouched.

# Where the learner's working copy lives. Defaults to the repo root, which is the finished
# "golden" solution — handy for validating the test specs themselves.
KRATO_ATTEMPT ?= ..
DASHBOARD_PORT ?= 7777

.PHONY: help dashboard dashboard-ui dashboard-dev test test-all verify lint-definition

help:
	@echo "Targets:"
	@echo "  make -C course dashboard               # build UI (if needed) + serve on :$(DASHBOARD_PORT)"
	@echo "  make -C course dashboard-ui            # (re)build just the React UI bundle"
	@echo "  make -C course dashboard-dev           # run Vite dev server (hot reload) — also run dashboard"
	@echo "  make -C course test STAGE=b1-boot-server   # run one stage's tester"
	@echo "  make -C course verify                  # run the implemented testers against the golden repo"
	@echo "  make -C course lint-definition         # validate course-definition.yaml"

# Build the React UI bundle into dashboard/web/dist (only if missing; use dashboard-ui to force).
dashboard/web/dist/index.html:
	cd dashboard/web && npm install && npm run build

dashboard-ui:
	cd dashboard/web && npm install && npm run build

# Build the UI if needed, then launch the progress dashboard server.
dashboard: dashboard/web/dist/index.html
	cd dashboard && KRATO_ATTEMPT=$(KRATO_ATTEMPT) DASHBOARD_PORT=$(DASHBOARD_PORT) go run .

# Vite dev server with hot reload (proxies /api to the dashboard server on :$(DASHBOARD_PORT),
# so run `make dashboard` in another terminal too).
dashboard-dev:
	cd dashboard/web && npm install && npm run dev

# Run a single stage's tester. Usage: make -C course test STAGE=<slug>
test:
	@test -n "$(STAGE)" || (echo "usage: make test STAGE=<slug>"; exit 1)
	cd tester && KRATO_ATTEMPT=$(KRATO_ATTEMPT) go run . --stage $(STAGE) --json=false

# Run every implemented tester against the golden repo (used by verification).
verify:
	cd tester && KRATO_ATTEMPT=$(KRATO_ATTEMPT) go run . --all

# Validate the manifest (valid YAML, unique slugs, extension slugs resolve).
lint-definition:
	cd tester && go run . --lint-definition ../course-definition.yaml
