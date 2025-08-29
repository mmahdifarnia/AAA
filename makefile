.PHONY:run dev  deps format  lint dev-tools cert build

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

cert:
	@if [ ! -f .env ]; then \
		echo "Creating .env file with default values..."; \
		echo "CERT_PASSPHRASE=securepassphrase123" > .env; \
		echo "CERT_SERVER_CN=localhost" >> .env; \
		echo "CERT_CLIENT_CN=client.localhost" >> .env; \
		echo "CERT_VALID_DAYS=365" >> .env; \
		echo ".env file created. You can modify the values as needed."; \
	fi
	@if [ -f .env ]; then \
		export CERT_PASSPHRASE=$$(grep '^CERT_PASSPHRASE=' .env | cut -d'=' -f2) && \
		export CERT_SERVER_CN=$$(grep '^CERT_SERVER_CN=' .env | cut -d'=' -f2) && \
		export CERT_CLIENT_CN=$$(grep '^CERT_CLIENT_CN=' .env | cut -d'=' -f2) && \
		export CERT_VALID_DAYS=$$(grep '^CERT_VALID_DAYS=' .env | cut -d'=' -f2) && \
		cd grpc/security/x509 && ./create.sh; \
	else \
		echo "Running with default environment variables..."; \
		cd grpc/security/x509 && ./create.sh; \
	fi

build:
	go build -o main .