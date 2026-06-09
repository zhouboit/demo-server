package grpc

import (
	"context"
	"time"

	pb "github.com/bozhou/dome-server/pkg/proto/gen"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func NewGRPCServer(hp HeartbeatProcessor, nr NodeRegistrar, logger *logrus.Logger) *grpc.Server {
	hbHandler := newHeartbeatServiceHandler(hp, nr, logger)

	server := grpc.NewServer(
		grpc.UnaryInterceptor(loggingUnaryInterceptor(logger)),
		grpc.StreamInterceptor(loggingStreamInterceptor(logger)),
	)

	pb.RegisterHeartbeatServiceServer(server, hbHandler)
	reflection.Register(server)

	return server
}

func loggingUnaryInterceptor(logger *logrus.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		logger.Infof("gRPC unary method=%s duration=%v error=%v", info.FullMethod, time.Since(start), err)
		return resp, err
	}
}

func loggingStreamInterceptor(logger *logrus.Logger) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		err := handler(srv, ss)
		logger.Infof("gRPC stream method=%s duration=%v error=%v", info.FullMethod, time.Since(start), err)
		return err
	}
}

// HeartbeatClient provides a gRPC client that sends periodic heartbeats.
type HeartbeatClient struct {
	conn      *grpc.ClientConn
	client    pb.HeartbeatServiceClient
	serviceID string
	nodeID    string
	interval  time.Duration
	logger    *logrus.Logger
}

func NewHeartbeatClient(addr, serviceID, nodeID string, interval time.Duration, logger *logrus.Logger) *HeartbeatClient {
	return &HeartbeatClient{
		serviceID: serviceID,
		nodeID:    nodeID,
		interval:  interval,
		logger:    logger,
	}
}

func (c *HeartbeatClient) Start(ctx context.Context, addr string) error {
	var err error
	c.conn, err = grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	c.client = pb.NewHeartbeatServiceClient(c.conn)
	c.logger.Infof("gRPC client connected to %s, sending heartbeats every %v", addr, c.interval)

	go c.sendLoop(ctx)
	return nil
}

func (c *HeartbeatClient) sendLoop(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			req := &pb.HeartbeatRequest{
				ServiceId: c.serviceID,
				NodeId:    c.nodeID,
				Status:    "healthy",
				Message:   "periodic heartbeat",
				Timestamp: time.Now().UnixMilli(),
			}
			resp, err := c.client.SendHeartbeat(ctx, req)
			if err != nil {
				c.logger.Errorf("Failed to send heartbeat: %v", err)
			} else {
				c.logger.Debugf("Heartbeat sent: success=%v", resp.Success)
			}
		}
	}
}

func (c *HeartbeatClient) Stop() {
	if c.conn != nil {
		c.conn.Close()
		c.logger.Info("gRPC client disconnected")
	}
}
