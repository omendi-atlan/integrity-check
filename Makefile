.PHONY: build test install clean release

BINARY := integrity-check
CMD    := ./cmd/integrity-check

build:
	go build -ldflags="-s -w" -o $(BINARY) $(CMD)

test:
	go test ./...

test-verbose:
	go test -v ./...

install: build
	install -m 755 $(BINARY) /usr/local/bin/$(BINARY)

clean:
	rm -f $(BINARY)
	go clean

# Multi-arch release example (requires goreleaser or manual)
release: clean
	GOOS=linux   GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(BINARY)-linux-amd64   $(CMD)
	GOOS=linux   GOARCH=arm64 go build -ldflags="-s -w" -o dist/$(BINARY)-linux-arm64   $(CMD)
	GOOS=darwin  GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(BINARY)-darwin-amd64  $(CMD)
	GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w" -o dist/$(BINARY)-darwin-arm64  $(CMD)
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(BINARY)-windows-amd64.exe $(CMD)
	@echo "Binaries in dist/"
