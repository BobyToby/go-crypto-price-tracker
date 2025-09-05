build:
	go build -o bin/go-price-tracker

run: build
		./bin/exchange

test:
	go test -v -work -cover ./...
