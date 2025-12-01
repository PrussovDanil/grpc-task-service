.PHONY: proto clean build run-server run-client

# Генерация Go кода из .proto файлов
proto:
	@echo "🔨 Generating protobuf code..."
	protoc \
		--go_out=. \
		--go_opt=module=grpc-task-service \
		--go-grpc_out=. \
		--go-grpc_opt=module=grpc-task-service \
		proto/task/task.proto
	@echo "✅ Done! Check pkg/pb/ folder"

# Очистка сгенерированного кода
clean:
	@echo "🧹 Cleaning generated files..."
	rm -f pkg/pb/*.pb.go
	@echo "✅ Cleaned"

# Сборка сервера и клиента
build:
	@echo "🏗️  Building server and client..."
	go build -o bin/server cmd/server/main.go
	go build -o bin/client cmd/client/main.go
	@echo "✅ Binaries in bin/"

# Запуск сервера
run-server:
	@echo "🚀 Starting gRPC server on :50051..."
	go run cmd/server/main.go

# Запуск клиента
run-client:
	@echo "📞 Running gRPC client..."
	go run cmd/client/main.go