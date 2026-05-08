package main

import (
	"context"
	"log"
	"time"

	pb "github.com/manavgawas/syncora-flow/pkg/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 1. Connect to the Engine (No TLS for local development)
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Did not connect: %v", err)
	}
	defer conn.Close()

	// 2. Create the gRPC Client
	client := pb.NewOrchestratorClient(conn)
	workerID := "worker-node-alpha" // In production, this would be a unique UUID or hostname

	log.Printf("Syncora Worker [%s] booted up. Connecting to Engine...", workerID)

	// 3. The Continuous Polling Loop
	for {
		pollForTasks(client, workerID)

		// Wait 2 seconds before asking again to prevent overloading the network
		time.Sleep(2 * time.Second)
	}
}

func pollForTasks(client pb.OrchestratorClient, workerID string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	// Ask the engine for a job
	req := &pb.PollRequest{
		WorkerId: workerID,
		TaskType: "charge_card",
	}

	res, err := client.PollTask(ctx, req)
	if err != nil {
		log.Printf("Error polling for task: %v", err)
		return
	}

	if !res.HasTask {
		// No tasks available right now
		return
	}

	log.Printf("Received Task [%s]. Payload: %s", res.TaskId, res.Payload)

	// --- BUSINESS LOGIC HERE ---
	// Simulate doing some hard work (e.g., calling Stripe API)
	log.Println("Processing task...")
	time.Sleep(1 * time.Second)
	success := true // Pretend the payment succeeded

	// Report the result back to the Engine
	if success {
		_, err = client.CompleteTask(ctx, &pb.TaskResult{
			TaskId:   res.TaskId,
			WorkerId: workerID,
		})
		if err == nil {
			log.Printf("Successfully completed Task [%s]", res.TaskId)
		}
	} else {
		_, err = client.FailTask(ctx, &pb.TaskResult{
			TaskId:       res.TaskId,
			WorkerId:     workerID,
			ErrorMessage: "Insufficient funds",
		})
		log.Printf("Failed Task [%s]", res.TaskId)
	}

	log.Println("--------------------------------------------------")
}
