.DEFAULT_GOAL := build
.PHONY: fmt vet run build test check-offline

export GOPROXY := off
export GOTOOLCHAIN := local
export GOWORK := off

fmt:
	go fmt ./...

vet:
	go vet ./...

run: check-offline vet
	go run ./cmd/aegis

build: check-offline vet
	CGO_ENABLED=0 go build -trimpath -o ./build/bin/aegis.exe ./cmd/aegis

test: check-offline
	go test ./...

# Check the transitive imports of the program and its tests before running them.
check-offline:
	@deps="$$(go list -deps -test -f '{{if and (not .Standard) (not .Module.Main)}}external:{{end}}{{.ImportPath}}' ./...)" || exit 1; \
	if printf '%s\n' "$$deps" | grep -E '^(external:|net($$|/)|crypto/tls$$)'; then \
		echo 'Unexpected network or third-party dependency' >&2; exit 1; \
	fi
