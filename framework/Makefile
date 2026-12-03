BIN := bin/harnessd
GO  := go
PNPM := pnpm
FRONTEND := frontend

.PHONY: build run clean test vet frontend-install frontend-typecheck frontend-build

frontend-install:
	$(PNPM) --dir $(FRONTEND) install --ignore-scripts

frontend-typecheck:
	$(PNPM) --dir $(FRONTEND) typecheck

frontend-build:
	$(PNPM) --dir $(FRONTEND) build

build: frontend-build
	$(GO) build -o $(BIN) ./glue/assembly

run: build
	./$(BIN)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

clean:
	rm -rf bin infra/web/public/build/assets
