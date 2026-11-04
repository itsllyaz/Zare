# Zare build and installation.
#
#   make            build the frontend and the Go binary
#   make test       run Go tests and the frontend type check
#   sudo make install
#   sudo make uninstall

PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
DATADIR ?= $(PREFIX)/share
APPDIR ?= $(DATADIR)/applications
ICONDIR ?= $(DATADIR)/icons/hicolor/scalable/apps
ICONPNG ?= $(DATADIR)/icons/hicolor/256x256/apps
BUILD_DIR ?= build
GO ?= go
NPM ?= npm
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS ?= -s -w -X main.version=$(VERSION)

.PHONY: all build backend frontend test vet check install uninstall clean run dev

all: build

frontend:
	cd frontend && $(NPM) ci && $(NPM) run build

backend:
	mkdir -p $(BUILD_DIR)
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/zare ./cmd/zare

build: frontend backend
	cp frontend/dist/index.html $(BUILD_DIR)/index.html

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

check: vet test
	cd frontend && $(NPM) run typecheck

install: build
	install -Dm755 $(BUILD_DIR)/zare $(DESTDIR)$(BINDIR)/zare
	install -Dm644 $(BUILD_DIR)/index.html $(DESTDIR)$(DATADIR)/zare/index.html
	install -Dm644 contrib/zare.desktop $(DESTDIR)$(APPDIR)/zare.desktop
	install -Dm644 assets/zare.svg $(DESTDIR)$(ICONDIR)/zare.svg
	install -Dm644 assets/zare-256.png $(DESTDIR)$(ICONPNG)/zare.png
	@echo "Installed Zare. Add the Waybar module from contrib/waybar/."

uninstall:
	rm -f $(DESTDIR)$(BINDIR)/zare
	rm -f $(DESTDIR)$(DATADIR)/zare/index.html
	rmdir --ignore-fail-on-non-empty $(DESTDIR)$(DATADIR)/zare
	rm -f $(DESTDIR)$(APPDIR)/zare.desktop
	rm -f $(DESTDIR)$(ICONDIR)/zare.svg
	rm -f $(DESTDIR)$(ICONPNG)/zare.png

run: build
	$(BUILD_DIR)/zare date

dev:
	@echo "Run these in two terminals:"
	@echo "  cd frontend && npm run dev"
	@echo "  ZARE_FRONTEND=http://localhost:5173 $(BUILD_DIR)/zare gui"

clean:
	rm -rf $(BUILD_DIR) frontend/dist
