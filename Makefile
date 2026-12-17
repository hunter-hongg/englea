.PHONY: dev build build-web build-server run test test-server test-web clean

BIN := bin/englea

dev:
	./scripts/dev.sh

build: build-web build-server

build-web:
	pnpm --dir web build
	find server/internal/webui/dist -mindepth 1 ! -name '.gitkeep' -delete
	cp -R web/dist/. server/internal/webui/dist/

build-server:
	mkdir -p bin
	cd server && go build -o ../$(BIN) ./cmd/englea

run: build
	./$(BIN)

test: test-server test-web

test-server:
	cd server && go test ./...

test-web:
	pnpm --dir web test

clean:
	rm -rf bin web/dist
	find server/internal/webui/dist -mindepth 1 ! -name '.gitkeep' -delete
