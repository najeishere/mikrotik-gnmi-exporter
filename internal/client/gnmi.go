package client

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"github.com/openconfig/gnmi/proto/gnmi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

type GNMIClient struct {
	client gnmi.GNMIClient
	conn   *grpc.ClientConn
	ctx    context.Context
	cancel context.CancelFunc
}

func New(target string, port int, user, pass string, insecure bool) (*GNMIClient, error) {
	addr := fmt.Sprintf("%s:%d", target, port)

	creds := credentials.NewTLS(&tls.Config{InsecureSkipVerify: insecure})

	conn, err := grpc.Dial(addr,
		grpc.WithTransportCredentials(creds),
		grpc.WithBlock(),
		grpc.WithTimeout(10*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", addr, err)
	}

	ctx := metadata.AppendToOutgoingContext(context.Background(),
		"username", user,
		"password", pass,
	)
	ctx, cancel := context.WithCancel(ctx)

	return &GNMIClient{
		client: gnmi.NewGNMIClient(conn),
		conn:   conn,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

func (c *GNMIClient) Subscribe(req *gnmi.SubscribeRequest) (gnmi.GNMI_SubscribeClient, error) {
	stream, err := c.client.Subscribe(c.ctx)
	if err != nil {
		return nil, fmt.Errorf("subscribe stream error: %w", err)
	}
	if err := stream.Send(req); err != nil {
		return nil, fmt.Errorf("subscribe send error: %w", err)
	}
	return stream, nil
}

func (c *GNMIClient) Get(req *gnmi.GetRequest) (*gnmi.GetResponse, error) {
	return c.client.Get(c.ctx, req)
}

func (c *GNMIClient) Close() {
	c.cancel()
	c.conn.Close()
}