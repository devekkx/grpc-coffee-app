PROTO_DIR := .
OUT_DIR   := coffeeapp_protos

.PHONY: proto build run-server run-client

proto:
	protoc --go_out=$(OUT_DIR) --go_opt=paths=source_relative \
	       --go-grpc_out=$(OUT_DIR) --go-grpc_opt=paths=source_relative \
	       $(PROTO_DIR)/coffee_app.proto

build:
	go build ./...

run-server:
	go run ./cmd/server

run-client:
	go run ./cmd/client

.PHONY: k8s-apply k8s-delete docker-build

k8s-apply:
	kubectl apply -f k8s/

k8s-delete:
	kubectl delete -f k8s/

docker-build:
	docker build -t coffee-server:latest .
