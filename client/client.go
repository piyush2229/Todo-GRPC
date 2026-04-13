package main

import (
	"context"
	pb "grpc-todo/proto"
	"log"
	"time"

	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewTodoServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res, _ := client.AddTask(ctx, &pb.TaskRequest{Title: "Learn grpc in Go"})
	log.Println("Added:", res)

	res1, _ := client.AddTask(ctx, &pb.TaskRequest{Title: "Make project on the grpc"})
	log.Println("Added:", res1)

	res3, _ := client.ListTasks(ctx, &pb.Empty{})
	log.Println("Tasks:", res3)

	res2, _ := client.CompleteTask(ctx, &pb.TaskId{Id: 2})
	log.Println("Completed:", res2)

	res4, _ := client.ListTasks(ctx, &pb.Empty{})
	log.Println("Tasks:", res4)

}
