.PHONY:run dev  deps format  lint dev-tools 

run:
	go run .

dev:
	$(shell go env GOPATH)/bin/air -c .air.toml || $(MAKE) dev-tools

# Run air directly through go run, using it as a module dependency
dev-tools:
	go run -mod=mod github.com/air-verse/air@latest -c .air.toml

deps:
	go mod tidy

format:
	golangci-lint fmt

lint:
	golangci-lint run --fix
