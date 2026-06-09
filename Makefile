.PHONY: proto build run test clean

proto:
	cd pkg/proto && protoc --go_out=../proto/gen --go_opt=paths=source_relative \
	      --go-grpc_out=../proto/gen --go-grpc_opt=paths=source_relative \
	      heartbeat.proto

build:
	go build -o bin/dome-server ./cmd/main

run: build
	./bin/dome-server

test:
	go test -v ./...

clean:
	rm -rf bin/ data/*.db data/*.db-wal data/*.db-shm
