package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool" // <-- Added this import
	"github.com/manavgawas/syncora-flow/internal/models"
	pb "github.com/manavgawas/syncora-flow/pkg/proto"
	"google.golang.org/grpc"
)

// server implements our Protobuf OrchestratorServer interface
type server struct {
	pb.UnimplementedOrchestratorServer
	db *pgxpool.Pool // <-- Fixed the type here
}

// PollTask handles workers asking for jobs
// ... (keep your imports, struct, and main function the same)

// PollTask fetches a pending task and locks it for this specific worker
func (s *server) PollTask(ctx context.Context, req *pb.PollRequest) (*pb.TaskResponse, error) {
	log.Printf("Worker [%s] polling for: %s", req.WorkerId, req.TaskType)

	// The Magic SQL: Find 1 pending task, lock it, update it to processing, and return it.
	// SKIP LOCKED ensures other workers instantly skip this row if it's currently being locked.
	query := `
		UPDATE tasks 
		SET status = 'processing', worker_id = $1, locked_until = NOW() + INTERVAL '5 minutes', updated_at = NOW()
		WHERE id = (
			SELECT id FROM tasks 
			WHERE status = 'pending' AND task_type = $2 
			AND (locked_until IS NULL OR locked_until < NOW())
			LIMIT 1 
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, payload;
	`

	var taskID string
	var payload []byte

	err := s.db.QueryRow(ctx, query, req.WorkerId, req.TaskType).Scan(&taskID, &payload)

	if err != nil {
		// pgx returns 'no rows' if there are no pending tasks. This is normal.
		if err.Error() == "no rows in result set" {
			return &pb.TaskResponse{HasTask: false}, nil
		}
		log.Printf("Database error polling task: %v", err)
		return nil, err
	}

	return &pb.TaskResponse{
		TaskId:  taskID,
		Payload: string(payload),
		HasTask: true,
	}, nil
}

// CompleteTask marks the task as successful in the database
func (s *server) CompleteTask(ctx context.Context, req *pb.TaskResult) (*pb.Ack, error) {
	query := `UPDATE tasks SET status = 'completed', updated_at = NOW() WHERE id = $1 AND worker_id = $2`

	tag, err := s.db.Exec(ctx, query, req.TaskId, req.WorkerId)
	if err != nil || tag.RowsAffected() == 0 {
		log.Printf("Failed to complete task %s: %v", req.TaskId, err)
		return &pb.Ack{Success: false}, err
	}

	log.Printf("Worker [%s] successfully completed task: %s", req.WorkerId, req.TaskId)
	return &pb.Ack{Success: true}, nil
}

// FailTask increments retries or marks the task as permanently failed
func (s *server) FailTask(ctx context.Context, req *pb.TaskResult) (*pb.Ack, error) {
	query := `
		UPDATE tasks 
		SET status = CASE 
				WHEN retry_count < max_retries THEN 'pending'::text 
				ELSE 'failed'::text 
			END,
			retry_count = retry_count + 1,
			last_error = $1,
			locked_until = NULL, -- Unlock it so it can be retried immediately
			updated_at = NOW()
		WHERE id = $2 AND worker_id = $3
		RETURNING status;
	`

	var newStatus string
	err := s.db.QueryRow(ctx, query, req.ErrorMessage, req.TaskId, req.WorkerId).Scan(&newStatus)
	if err != nil {
		log.Printf("Failed to update failed task %s: %v", req.TaskId, err)
		return &pb.Ack{Success: false}, err
	}

	log.Printf("Worker [%s] FAILED task: %s. New Status: %s. Error: %s", req.WorkerId, req.TaskId, newStatus, req.ErrorMessage)
	return &pb.Ack{Success: true}, nil
}

func main() {
	// 1. Setup Database
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbPool, err := models.NewDBPool(ctx)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbPool.Close()
	log.Println("Database connected.")

	// 2. Setup gRPC Listener on port 50051
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	// <-- Passed the dbPool into the server so it can use the database later
	pb.RegisterOrchestratorServer(grpcServer, &server{db: dbPool})

	// 3. Start Server in a goroutine
	go func() {
		log.Println("Syncora Engine gRPC Server listening on port 50051...")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// 4. Wait for interrupt signal to cleanly shutdown
	<-ctx.Done()
	log.Println("Shutting down Engine gracefully...")
	grpcServer.GracefulStop()
}
