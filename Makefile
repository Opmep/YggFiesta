.PHONY: all build-yggmail deps clean run

all: build-yggmail build

build-yggmail:
	@echo "Building yggmail from source..."
	@if [ ! -d "yggmail-src" ]; then \
		git clone --depth 1 https://github.com/neilalexander/yggmail.git yggmail-src; \
	fi
	cd yggmail-src && go build -o ../assets/yggmail ./cmd/yggmail
	@echo "yggmail binary built"

build:
	go build -o yggfiesta ./cmd

deps:
	go mod download

clean:
	rm -rf assets/yggmail
	rm -rf yggmail-src
	rm -f yggfiesta
	rm -f config.yaml
	rm -f *.db

run: build
	./yggfiesta

install-deps:
	@echo "Installing build dependencies..."
	apt-get update && apt-get install -y build-essential git
