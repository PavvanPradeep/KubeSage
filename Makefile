BINARY   := kubesage
INSTALL  := /usr/local/bin/$(BINARY)
MODULE   := ./cmd/cli

.PHONY: build install uninstall test vet lint clean

build:
	go build -o $(BINARY) $(MODULE)

install: build
	install -m 0755 $(BINARY) $(INSTALL)
	@echo "Installed to $(INSTALL)"

uninstall:
	rm -f $(INSTALL)
	@echo "Removed $(INSTALL)"

test:
	go test ./... -count=1 -timeout 120s

vet:
	go vet ./...

lint:
	golangci-lint run

clean:
	rm -f $(BINARY)
