package storage

import (
	"errors"
	"sync"
	"time"

	pb "grpc-task-service/pkg/pb"

	"github.com/google/uuid"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrEmptyTitle   = errors.New("task title cannot be empty")
)

type MemoryStorage struct {
	mu            sync.RWMutex
	tasks         map[string]*pb.Task
	subscribers   []chan *pb.WatchTasksResponse
	subscribersMu sync.RWMutex
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		tasks:       make(map[string]*pb.Task),
		subscribers: make([]chan *pb.WatchTasksResponse, 0),
	}
}

func (s *MemoryStorage) Create(title, description string, tags []string) (*pb.Task, error) {
	if title == "" {
		return nil, ErrEmptyTitle
	}

	id := uuid.New().String()

	now := time.Now().Unix()

	task := &pb.Task{
		Id:          id,
		Title:       title,
		Description: description,
		Status:      pb.TaskStatus_TASK_STATUS_PENDING, // По умолчанию PENDING
		CreatedAt:   now,
		UpdatedAt:   now,
		Tags:        tags,
	}

	s.mu.Lock()
	s.tasks[id] = task
	s.mu.Unlock()

	s.notifySubscribers(&pb.WatchTasksResponse{
		EventType: pb.WatchTasksResponse_EVENT_TYPE_CREATED,
		Task:      task,
		Timestamp: now,
	})

	return task, nil
}

func (s *MemoryStorage) Get(id string) (*pb.Task, error) {
	s.mu.RLock()
	task, exists := s.tasks[id]
	s.mu.RUnlock()

	if !exists {
		return nil, ErrTaskNotFound
	}

	return task, nil
}

func (s *MemoryStorage) Update(id, title, description string, status pb.TaskStatus, tags []string) (*pb.Task, error) {
	if title == "" {
		return nil, ErrEmptyTitle
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, ErrTaskNotFound
	}

	task.Title = title
	task.Description = description
	task.Status = status
	task.Tags = tags
	task.UpdatedAt = time.Now().Unix()

	s.notifySubscribers(&pb.WatchTasksResponse{
		EventType: pb.WatchTasksResponse_EVENT_TYPE_UPDATED,
		Task:      task,
		Timestamp: task.UpdatedAt,
	})

	return task, nil
}

func (s *MemoryStorage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return ErrTaskNotFound
	}

	delete(s.tasks, id)

	s.notifySubscribers(&pb.WatchTasksResponse{
		EventType: pb.WatchTasksResponse_EVENT_TYPE_DELETED,
		Task:      task,
		Timestamp: time.Now().Unix(),
	})

	return nil
}

func (s *MemoryStorage) List(status pb.TaskStatus, limit int32) ([]*pb.Task, int32) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*pb.Task, 0)

	for _, task := range s.tasks {
		if status != pb.TaskStatus_TASK_STATUS_UNSPECIFIED && task.Status != status {
			continue
		}

		result = append(result, task)

		if limit > 0 && int32(len(result)) >= limit {
			break
		}
	}

	total := int32(len(s.tasks))
	return result, total
}

func (s *MemoryStorage) Subscribe() chan *pb.WatchTasksResponse {
	s.subscribersMu.Lock()
	defer s.subscribersMu.Unlock()

	ch := make(chan *pb.WatchTasksResponse, 10)
	s.subscribers = append(s.subscribers, ch)

	return ch
}

func (s *MemoryStorage) Unsubscribe(ch chan *pb.WatchTasksResponse) {
	s.subscribersMu.Lock()
	defer s.subscribersMu.Unlock()

	for i, subscriber := range s.subscribers {
		if subscriber == ch {
			close(ch)

			s.subscribers = append(s.subscribers[:i], s.subscribers[i+1:]...)
		}
	}
}

func (s *MemoryStorage) notifySubscribers(event *pb.WatchTasksResponse) {
	s.subscribersMu.RLock()
	defer s.subscribersMu.RUnlock()

	for _, ch := range s.subscribers {
		select {
		case ch <- event:

		default:
		}
	}
}
