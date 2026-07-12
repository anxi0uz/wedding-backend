BINARY := wedding-backend

.PHONY: build run generate lint smoke clean

build:
	CGO_ENABLED=0 go build -o $(BINARY) ./cmd/

run:
	go run ./cmd/

generate:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 \
		--config configs/oapi-codegen.yaml internal/api/api.swagger.yaml

lint:
	golangci-lint run ./...

smoke:
	bash scripts/smoke.sh

clean:
	rm -f $(BINARY)
