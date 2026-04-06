.PHONY: build run clean test proto

BINARY := bin/intent-compiler
GOFLAGS := -v

build:
	@echo "▸ Building intent compiler..."
	@mkdir -p bin
	go build $(GOFLAGS) -o $(BINARY) ./cmd/intent-compiler/
	@echo "✓ Built $(BINARY)"

run: build
	@echo ""
	@cd $(CURDIR) && ./$(BINARY) examples/vpc-intent.yaml examples/security-policy-intent.yaml

clean:
	rm -rf bin/

test:
	go test ./pkg/...

# Proto compilation (requires protoc + protoc-gen-go + protoc-gen-go-grpc)
proto:
	@echo "▸ Compiling protobuf schemas..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/common/types.proto \
		proto/ir/ir.proto \
		proto/intent/intents.proto \
		proto/capability/capability.proto
	@echo "✓ Proto compilation complete"
