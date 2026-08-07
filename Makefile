BINARY := sshmux
PREFIX ?= /usr/local

.PHONY: build install uninstall test clean

## build: compile the binary into ./sshmux
build:
	go build -o $(BINARY) .

## install: build and copy to $(PREFIX)/bin (may need sudo)
install: build
	install -d $(PREFIX)/bin
	install -m 0755 $(BINARY) $(PREFIX)/bin/$(BINARY)
	@echo "installed → $(PREFIX)/bin/$(BINARY)  (run: sshmux help)"

## uninstall: remove the installed binary
uninstall:
	rm -f $(PREFIX)/bin/$(BINARY)

## test: run the test suite
test:
	go test ./...

## clean: remove build artifacts
clean:
	rm -f $(BINARY)
