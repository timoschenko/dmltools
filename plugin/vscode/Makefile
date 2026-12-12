NPM ?= npm
VERSION ?=
BIN_DIR ?=
OUT_DIR ?= $(CURDIR)/dist

install:
	@if [ -f package-lock.json ]; then $(NPM) ci; else $(NPM) install; fi

build:
	./scripts/build.sh --release

debug:
	./scripts/build.sh --debug

test:
	@if [ ! -d node_modules ]; then $(MAKE) install; fi
	$(NPM) test

check:
	@if [ ! -d node_modules ]; then $(MAKE) install; fi
	$(NPM) run typecheck
	$(NPM) test
	$(NPM) run build

package:
	@set -- --out-dir "$(OUT_DIR)"; \
	if [ -n "$(VERSION)" ]; then set -- --version "$(VERSION)" "$$@"; fi; \
	if [ -n "$(BIN_DIR)" ]; then set -- --bin-dir "$(BIN_DIR)" "$$@"; fi; \
	./scripts/package.sh "$$@"

clean:
	rm -rf dist dist-test bin node_modules

.PHONY: install build debug test check package clean
