BINARY := tonkeeper-seed

.PHONY: build test vet fmt clean

build:
	go build -o bin/$(BINARY) .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l .

clean:
	rm -rf bin
