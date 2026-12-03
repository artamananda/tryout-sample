# Build a single native binary (no runtime needed on the server).
VERSION ?= 1.0.0
LDFLAGS = -s -w -X main.version=$(VERSION)

.PHONY: build linux-amd64 linux-arm64 test
build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o dist/cpns-sync .

# Home server on a regular PC / mini PC (Intel or AMD)
linux-amd64:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/cpns-sync-linux-amd64 .

# Home server on a Raspberry Pi 4/5 or other ARM64 board
linux-arm64:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/cpns-sync-linux-arm64 .

test:
	go test ./...
