package worker

import (
	"log"
	"time"

	"github.com/katistix/logscale/internal/engine"
	"github.com/katistix/logscale/logscale/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// WorkerServer implements the LogScaleNode gRPC service defined in the proto file.
type WorkerServer struct {
	api.UnimplementedLogScaleNodeServer
}

func (s *WorkerServer) Search(req *api.SearchRequest, stream api.LogScaleNode_SearchServer) error {
	log.Printf("Received search request: file=%s, term=%s, workers=%d", req.GetFilePath(), req.GetSearchTerm(), req.GetNumWorkers())

	// validate inputs
	if req.GetSearchTerm() == "" || req.GetFilePath() == "" || req.GetNumWorkers() <= 0 {
		return status.Error(codes.InvalidArgument, "missing required fields or invalid worker count")
	}

	// call the engine to perform the search
	matchStream, err := engine.SearchFile(req.GetFilePath(), []byte(req.GetSearchTerm()), int(req.GetNumWorkers()))
	if err != nil {
		log.Fatalf("Engine failed to start: %v", err)
	}

	var matchesSent int64 = 0

	startTime := time.Now()

	// will run until the engine closes the `matchStream` channel
	for match := range matchStream {
		resp := &api.SearchResponse{
			WorkerId:  int32(match.WorkerID),
			Offset:    match.Offset,
			MatchLine: string(match.Line),
		}

		// push the single match over the TCP connection immediately
		if err := stream.Send(resp); err != nil {
			log.Printf("Client disconnected or network error: %v", err)
			return err // Stop searching if the client hangs up
		}

		matchesSent++
	}

	log.Printf("Search complete! Found %d matches.", matchesSent)
	log.Printf("Search duration: %v", time.Since(startTime))

	return nil
}
