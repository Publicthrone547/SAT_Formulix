VERSION := 3.2.0
APP     := Formulix
BUNDLE  := bin/$(APP).app
MACENV  := CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=14.0 CGO_CFLAGS=-mmacosx-version-min=14.0 CGO_LDFLAGS=-mmacosx-version-min=14.0
GOFILES := $(shell find . -name '*.go' -not -path './frontend/*' -not -path './bin/*')

.PHONY: help hooks deck tasks frontend dist-stub bindings assets build app install test lint check check-attribution clean

help: ## list the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  make %-18s %s\n", $$1, $$2}'

hooks: ## install the commit-msg hook that rejects attribution lines
	install -m 0755 scripts/commit-msg .git/hooks/commit-msg

deck: ## compile content/ into internal/deck/deck.json (the result is committed)
	cd frontend && (test -d node_modules || npm ci) && npm run deck

tasks: ## render the practice tasks from the local question bank into the data folder
	cd frontend && (test -d node_modules || npm ci) && npm run tasks

frontend: ## build the web UI into frontend/dist
	cd frontend && (test -d node_modules || npm ci) && npm run build

dist-stub:
	@mkdir -p frontend/dist && test -f frontend/dist/index.html || echo '<!doctype html>' > frontend/dist/index.html

bindings: dist-stub ## regenerate the TypeScript bindings after changing a Go service
	$(MACENV) wails3 generate bindings -ts -i -d frontend/bindings

assets: ## regenerate the app icon (the results are committed)
	go run ./tools/genicon build/appicon.png
	rm -rf bin/icons.iconset && mkdir -p bin/icons.iconset
	for s in 16 32 128 256 512; do \
		sips -z $$s $$s build/appicon.png --out bin/icons.iconset/icon_$${s}x$${s}.png >/dev/null; \
		d=$$((s*2)); sips -z $$d $$d build/appicon.png --out bin/icons.iconset/icon_$${s}x$${s}@2x.png >/dev/null; \
	done
	iconutil -c icns bin/icons.iconset -o build/icons.icns

build: frontend
	$(MACENV) go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -X main.version=$(VERSION)" -o bin/$(APP)-gui .

app: build ## build bin/Formulix.app
	VERSION=$(VERSION) scripts/bundle.sh

install: app ## replace /Applications/Formulix.app with this build and start it
	-pkill -x $(APP); sleep 1; pkill -9 -x $(APP) 2>/dev/null; true
	rm -rf /Applications/$(APP).app && cp -R $(BUNDLE) /Applications/
	open /Applications/$(APP).app

test: dist-stub ## Go and frontend tests
	$(MACENV) go vet ./...
	$(MACENV) go test ./...
	cd frontend && (test -d node_modules || npm ci) && npm run typecheck && npm test

lint:
	@test -z "$$(gofmt -l $(GOFILES))" || (echo "gofmt needed:"; gofmt -l $(GOFILES); exit 1)

check: lint test ## everything that must pass before install

check-attribution: ## no commit names an AI assistant as author or co-author
	@sh scripts/check-attribution.sh

clean:
	rm -rf bin frontend/dist coverage.out
