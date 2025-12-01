package server

import (
	"context"
	"grpc-task-service/internal/storage"
	pb "grpc-task-service/pkg/pb"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TaskServer struct {
	pb.UnimplementedTaskServiceServer
	storage *storage.MemoryStorage
}

func NewTaskServer(storage *storage.MemoryStorage) *TaskServer {
	return &TaskServer{
		storage: storage,
	}
}

func (s *TaskServer) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.CreateTaskResponse, error) {
	log.Printf("CreateTask called: title=%s", req.Title)

	if req.Title == "" {
		return nil, status.Errorf(codes.InvalidArgument, "title is required")
	}

	task, err := s.storage.Create(req.Title, req.Description, req.Tags)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create task: %v", err)
	}

	return &pb.CreateTaskResponse{
		Task: task,
	}, nil
}

func (s *TaskServer) GetTask(ctx context.Context, req *pb.GetTaskRequest) (*pb.GetTaskResponse, error) {
	log.Printf("GetTask called: id=%s", req.Id)

	if req.Id == "" {
		return nil, status.Errorf(codes.InvalidArgument, "id is required")
	}

	task, err := s.storage.Get(req.Id)
	if err != nil {

		if err == storage.ErrTaskNotFound {
			return nil, status.Errorf(codes.NotFound, "task not found: %s", req.Id)
		}

		return nil, status.Errorf(codes.Internal, "failed to get task: %v", err)
	}

	return &pb.GetTaskResponse{
		Task: task,
	}, nil
}

func (s *TaskServer) UpdateTask(ctx context.Context, req *pb.UpdateTaskRequest) (*pb.UpdateTaskResponse, error) {
	log.Printf("UpdateTask called: id=%s, title=%s, status=%s", req.Id, req.Title, req.Status)

	if req.Id == "" {
		return nil, status.Errorf(codes.InvalidArgument, "id is required")
	}
	if req.Title == "" {
		return nil, status.Errorf(codes.InvalidArgument, "title is required")
	}

	task, err := s.storage.Update(req.Id, req.Title, req.Description, req.Status, req.Tags)
	if err != nil {
		if err == storage.ErrTaskNotFound {
			return nil, status.Errorf(codes.NotFound, "task not found: %s", req.Id)
		}
		return nil, status.Errorf(codes.Internal, "failed to update task: %v", err)
	}

	return &pb.UpdateTaskResponse{
		Task: task,
	}, nil
}

func (s *TaskServer) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.DeleteTaskResponse, error) {
	log.Printf("DeleteTask called: id=%s", req.Id)

	if req.Id == "" {
		return nil, status.Errorf(codes.InvalidArgument, "id is required")
	}

	err := s.storage.Delete(req.Id)
	if err != nil {
		if err == storage.ErrTaskNotFound {
			return nil, status.Errorf(codes.NotFound, "task not found: %s", req.Id)
		}
		return nil, status.Errorf(codes.Internal, "failed to delete task: %v", err)
	}

	return &pb.DeleteTaskResponse{
		Success: true,
	}, nil
}

func (s *TaskServer) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksResponse, error) {
	log.Printf("ListTasks called: status=%s, limit=%d", req.Status, req.Limit)

	tasks, total := s.storage.List(req.Status, req.Limit)

	return &pb.ListTasksResponse{
		Tasks: tasks,
		Total: total,
	}, nil
}
