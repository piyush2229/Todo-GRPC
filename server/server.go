package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"

	pb "grpc-todo/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type taskStore struct {
	mu    sync.Mutex
	tasks []*pb.TaskResponse
	id    int32
}

func (s *taskStore) addTask(title string) *pb.TaskResponse {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.id++
	task := &pb.TaskResponse{
		Id:        s.id,
		Title:     title,
		Completed: false,
	}
	s.tasks = append(s.tasks, task)
	return cloneTask(task)
}

func (s *taskStore) listTasks() []*pb.TaskResponse {
	s.mu.Lock()
	defer s.mu.Unlock()

	tasks := make([]*pb.TaskResponse, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, cloneTask(task))
	}
	return tasks
}

func (s *taskStore) completeTask(id int32) (*pb.TaskResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, task := range s.tasks {
		if task.Id == id {
			task.Completed = true
			return cloneTask(task), nil
		}
	}

	return nil, errors.New("task not found")
}

func cloneTask(task *pb.TaskResponse) *pb.TaskResponse {
	if task == nil {
		return nil
	}

	return &pb.TaskResponse{
		Id:        task.Id,
		Title:     task.Title,
		Completed: task.Completed,
	}
}

type grpcServer struct {
	pb.UnimplementedTodoServiceServer
	store *taskStore
}

func (s *grpcServer) AddTask(ctx context.Context, req *pb.TaskRequest) (*pb.TaskResponse, error) {
	return s.store.addTask(req.Title), nil
}

func (s *grpcServer) ListTasks(ctx context.Context, _ *pb.Empty) (*pb.TaskList, error) {
	return &pb.TaskList{Tasks: s.store.listTasks()}, nil
}

func (s *grpcServer) CompleteTask(ctx context.Context, req *pb.TaskId) (*pb.TaskResponse, error) {
	task, err := s.store.completeTask(req.Id)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return task, nil
}

type httpServer struct {
	store *taskStore
}

type createTaskRequest struct {
	Title string `json:"title"`
}

func (s *httpServer) registerRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", s.handleTasks)
	mux.HandleFunc("/tasks/", s.handleTaskAction)
	return withCORS(mux)
}

func (s *httpServer) handleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.store.listTasks())
	case http.MethodPost:
		var req createTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		title := strings.TrimSpace(req.Title)
		if title == "" {
			writeError(w, http.StatusBadRequest, "title is required")
			return
		}

		writeJSON(w, http.StatusCreated, s.store.addTask(title))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *httpServer) handleTaskAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if !strings.HasSuffix(path, "/complete") {
		http.NotFound(w, r)
		return
	}

	idPart := strings.TrimSuffix(path, "/complete")
	idPart = strings.TrimSuffix(idPart, "/")

	id, err := strconv.Atoi(idPart)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	task, err := s.store.completeTask(int32(id))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println("write json:", err)
	}
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]string{"error": message})
}

func main() {
	store := &taskStore{}

	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatal(err)
		}

		s := grpc.NewServer()
		pb.RegisterTodoServiceServer(s, &grpcServer{store: store})
		log.Println("gRPC server running on port 50051")
		if err := s.Serve(lis); err != nil {
			log.Fatal(err)
		}
	}()

	api := &httpServer{store: store}
	log.Println("HTTP server running on port 8080")
	if err := http.ListenAndServe(":8080", api.registerRoutes()); err != nil {
		log.Fatal(err)
	}
}
