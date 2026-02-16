APP=bark-cli
PKG=./cmd/bark-cli
DIST=dist
LD_FLAGS=-s -w

.PHONY: all build clean windows linux darwin build-all package checksums

all: build

build:
	@mkdir -p $(DIST)
	@echo "Building $(APP) for current OS/ARCH..."
	go build -trimpath -ldflags "$(LD_FLAGS)" -o $(DIST)/$(APP) $(PKG)

windows:
	@mkdir -p $(DIST)
	@echo "Building Windows amd64..."
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LD_FLAGS)" -o $(DIST)/$(APP).exe $(PKG)

linux:
	@mkdir -p $(DIST)
	@echo "Building Linux amd64 (static)..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LD_FLAGS)" -o $(DIST)/$(APP)-linux-amd64 $(PKG)

darwin:
	@mkdir -p $(DIST)
	@echo "Building macOS arm64..."
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LD_FLAGS)" -o $(DIST)/$(APP)-darwin-arm64 $(PKG)
	@echo "Building macOS amd64..."
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LD_FLAGS)" -o $(DIST)/$(APP)-darwin-amd64 $(PKG)

build-all: windows linux darwin checksums

checksums:
	@echo "Generating SHA-256 checksums..."
	@cd $(DIST) && for f in *; do shasum -a 256 "$$f" > "$$f".sha256; done

package: build-all
	@echo "Packaging release zips..."
	@mkdir -p $(DIST)/release
	@zip -j $(DIST)/release/$(APP)-windows-amd64.zip $(DIST)/$(APP).exe README.md docs/params.md scripts/example_windows.ps1
	@zip -j $(DIST)/release/$(APP)-linux-amd64.zip $(DIST)/$(APP)-linux-amd64 README.md docs/params.md scripts/example_linux.sh
	@zip -j $(DIST)/release/$(APP)-darwin-arm64.zip $(DIST)/$(APP)-darwin-arm64 README.md docs/params.md scripts/example_macos.sh
	@zip -j $(DIST)/release/$(APP)-darwin-amd64.zip $(DIST)/$(APP)-darwin-amd64 README.md docs/params.md scripts/example_macos.sh

clean:
	@rm -rf $(DIST)
