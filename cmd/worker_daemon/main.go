package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	worker "github.com/katistix/logscale/internal/worker_daemon"
	"github.com/katistix/logscale/logscale/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	port := flag.Int("port", 60000, "The server port")
	flag.Parse()

	address := fmt.Sprintf(":%d", *port)
	lis, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	// Register our implementation with the generated Protobuf code
	api.RegisterLogScaleNodeServer(grpcServer, &worker.WorkerServer{})

	// ENABLE REFLECTION (Crucial for Postman)
	reflection.Register(grpcServer)

	log.Printf("LogScale Worker Daemon listening at %v", lis.Addr())

	// This blocks forever, listening for incoming TCP connections
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

}
