package grpcclient

import (
	"context"
	"log/slog"
	"time"

	pb "github.com/mbnaysinger/tallo-planning-api/pkg/grpc/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type NayzAuthClient struct {
	conn         *grpc.ClientConn
	personClient pb.PersonServiceClient
}

func NewNayzAuthClient(serverAddr string) (*NayzAuthClient, error) {
	// Usando insecure temporariamente para o ambiente local
	conn, err := grpc.Dial(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("Failed to connect to nayz-auth gRPC server", "error", err)
		return nil, err
	}

	client := pb.NewPersonServiceClient(conn)

	return &NayzAuthClient{
		conn:         conn,
		personClient: client,
	}, nil
}

func (c *NayzAuthClient) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}

func (c *NayzAuthClient) GetPersonDetails(ctx context.Context, personID string) (*pb.GetPersonResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	req := &pb.GetPersonRequest{
		PersonId: personID,
	}

	return c.personClient.GetPerson(ctx, req)
}
