package main

import (
	"context"
	"log"
	"time"

	pb "grpc-task-service/pkg/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// ────────────────────────────────────────────────────────────────
	// 1. Устанавливаем соединение с gRPC сервером
	// ────────────────────────────────────────────────────────────────
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()), // Без TLS (пока)
	)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	log.Println("✅ Connected to gRPC server")

	// ────────────────────────────────────────────────────────────────
	// 2. Создаём gRPC клиента
	// ────────────────────────────────────────────────────────────────
	client := pb.NewTaskServiceClient(conn)

	// ────────────────────────────────────────────────────────────────
	// 3. Контекст с timeout (10 секунд на все операции)
	// ────────────────────────────────────────────────────────────────
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// ════════════════════════════════════════════════════════════════
	// DEMO: CRUD операции
	// ════════════════════════════════════════════════════════════════

	// ────────────────────────────────────────────────────────────────
	// CREATE: Создаём 3 задачи
	// ────────────────────────────────────────────────────────────────
	log.Println("\n📝 Creating tasks...")

	task1, err := client.CreateTask(ctx, &pb.CreateTaskRequest{
		Title:       "Implement gRPC server",
		Description: "Create task management service with gRPC",
		Tags:        []string{"backend", "grpc"},
	})
	if err != nil {
		log.Fatalf("CreateTask failed: %v", err)
	}
	log.Printf("✅ Created task 1: %s (ID: %s)", task1.Task.Title, task1.Task.Id)

	task2, err := client.CreateTask(ctx, &pb.CreateTaskRequest{
		Title:       "Write tests",
		Description: "Unit tests and integration tests",
		Tags:        []string{"testing"},
	})
	if err != nil {
		log.Fatalf("CreateTask failed: %v", err)
	}
	log.Printf("✅ Created task 2: %s (ID: %s)", task2.Task.Title, task2.Task.Id)

	task3, err := client.CreateTask(ctx, &pb.CreateTaskRequest{
		Title:       "Deploy to production",
		Description: "Deploy service to Kubernetes",
		Tags:        []string{"devops", "deployment"},
	})
	if err != nil {
		log.Fatalf("CreateTask failed: %v", err)
	}
	log.Printf("✅ Created task 3: %s (ID: %s)", task3.Task.Title, task3.Task.Id)

	// ────────────────────────────────────────────────────────────────
	// GET: Получаем задачу по ID
	// ────────────────────────────────────────────────────────────────
	log.Println("\n🔍 Getting task by ID...")

	getResp, err := client.GetTask(ctx, &pb.GetTaskRequest{
		Id: task1.Task.Id,
	})
	if err != nil {
		log.Fatalf("GetTask failed: %v", err)
	}
	log.Printf("✅ Retrieved task: %s - %s (Status: %s)",
		getResp.Task.Title,
		getResp.Task.Description,
		getResp.Task.Status)

	// ────────────────────────────────────────────────────────────────
	// UPDATE: Обновляем статус задачи
	// ────────────────────────────────────────────────────────────────
	log.Println("\n🔄 Updating task status...")

	updateResp, err := client.UpdateTask(ctx, &pb.UpdateTaskRequest{
		Id:          task1.Task.Id,
		Title:       task1.Task.Title,
		Description: task1.Task.Description,
		Status:      pb.TaskStatus_TASK_STATUS_IN_PROGRESS, // PENDING → IN_PROGRESS
		Tags:        task1.Task.Tags,
	})
	if err != nil {
		log.Fatalf("UpdateTask failed: %v", err)
	}
	log.Printf("✅ Updated task status: %s → %s",
		pb.TaskStatus_TASK_STATUS_PENDING,
		updateResp.Task.Status)

	// ────────────────────────────────────────────────────────────────
	// LIST: Получаем список всех задач
	// ────────────────────────────────────────────────────────────────
	log.Println("\n📋 Listing all tasks...")

	listResp, err := client.ListTasks(ctx, &pb.ListTasksRequest{
		Status: pb.TaskStatus_TASK_STATUS_UNSPECIFIED, // Все статусы
		Limit:  10,
	})
	if err != nil {
		log.Fatalf("ListTasks failed: %v", err)
	}
	log.Printf("✅ Found %d tasks (total: %d)", len(listResp.Tasks), listResp.Total)
	for i, task := range listResp.Tasks {
		log.Printf("   %d. [%s] %s", i+1, task.Status, task.Title)
	}

	// ────────────────────────────────────────────────────────────────
	// LIST with filter: Получаем только PENDING задачи
	// ────────────────────────────────────────────────────────────────
	log.Println("\n📋 Listing PENDING tasks...")

	listPendingResp, err := client.ListTasks(ctx, &pb.ListTasksRequest{
		Status: pb.TaskStatus_TASK_STATUS_PENDING,
		Limit:  10,
	})
	if err != nil {
		log.Fatalf("ListTasks failed: %v", err)
	}
	log.Printf("✅ Found %d PENDING tasks", len(listPendingResp.Tasks))
	for i, task := range listPendingResp.Tasks {
		log.Printf("   %d. %s", i+1, task.Title)
	}

	// ────────────────────────────────────────────────────────────────
	// DELETE: Удаляем задачу
	// ────────────────────────────────────────────────────────────────
	log.Println("\n🗑️  Deleting task...")

	deleteResp, err := client.DeleteTask(ctx, &pb.DeleteTaskRequest{
		Id: task3.Task.Id,
	})
	if err != nil {
		log.Fatalf("DeleteTask failed: %v", err)
	}
	log.Printf("✅ Deleted task: %v", deleteResp.Success)

	// ────────────────────────────────────────────────────────────────
	// Финальный список (после удаления)
	// ────────────────────────────────────────────────────────────────
	log.Println("\n📋 Final task list:")

	finalListResp, err := client.ListTasks(ctx, &pb.ListTasksRequest{
		Status: pb.TaskStatus_TASK_STATUS_UNSPECIFIED,
		Limit:  10,
	})
	if err != nil {
		log.Fatalf("ListTasks failed: %v", err)
	}
	log.Printf("✅ Remaining tasks: %d", len(finalListResp.Tasks))
	for i, task := range finalListResp.Tasks {
		log.Printf("   %d. [%s] %s", i+1, task.Status, task.Title)
	}

	log.Println("\n🎉 All operations completed successfully!")
}
