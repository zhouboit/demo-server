package grpc

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/bozhou/dome-server/pkg/domain"
	pb "github.com/bozhou/dome-server/pkg/proto/gen"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type HeartbeatProcessor interface {
	ProcessHeartbeat(ctx context.Context, record *domain.HeartbeatRecord) error
	GetLatest(ctx context.Context, serviceID string) (*domain.HeartbeatRecord, error)
}

type NodeRegistrar interface {
	RegisterOrUpdateNode(ctx context.Context, node *domain.ServiceNode) error
	GetNode(ctx context.Context, serviceID string) (*domain.ServiceNode, error)
}

type Server struct {
	server   *grpc.Server
	listener net.Listener
	logger   *logrus.Logger
}

func NewServer(port int, hp HeartbeatProcessor, nr NodeRegistrar, logger *logrus.Logger) (*Server, error) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	handler := &heartbeatServiceHandler{
		heartbeatProcessor: hp,
		nodeRegistrar:      nr,
		logger:             logger,
	}

	srv := grpc.NewServer(
		grpc.UnaryInterceptor(loggingUnaryInterceptor(logger)),
		grpc.StreamInterceptor(loggingStreamInterceptor(logger)),
	)

	pb.RegisterHeartbeatServiceServer(srv, handler)
	reflection.Register(srv)

	return &Server{
		server:   srv,
		listener: lis,
		logger:   logger,
	}, nil
}

func (s *Server) Start() {
	s.logger.Infof("gRPC server listening on %s", s.listener.Addr().String())
	if err := s.server.Serve(s.listener); err != nil {
		s.logger.Errorf("gRPC server error: %v", err)
	}
}

func (s *Server) GracefulStop() {
	s.server.GracefulStop()
}

type heartbeatServiceHandler struct {
	pb.UnimplementedHeartbeatServiceServer
	heartbeatProcessor HeartbeatProcessor
	nodeRegistrar       NodeRegistrar
	logger              *logrus.Logger
}

func (h *heartbeatServiceHandler) SendHeartbeat(ctx context.Context, req *pb.HeartbeatRequest) (*pb.HeartbeatResponse, error) {
	record := &domain.HeartbeatRecord{
		ServiceID: req.ServiceId,
		NodeID:    req.NodeId,
		Status:    req.Status,
		Message:   req.Message,
		Timestamp: time.UnixMilli(req.Timestamp),
	}
	if req.Metadata != "" {
		meta := make(domain.JSON)
		if err := json.Unmarshal([]byte(req.Metadata), &meta); err == nil {
			record.Metadata = meta
		}
	}

	node := &domain.ServiceNode{
		ID:   req.ServiceId,
		Name: req.ServiceId,
	}
	if err := h.nodeRegistrar.RegisterOrUpdateNode(ctx, node); err != nil {
		h.logger.Warnf("Failed to register/update node: %v", err)
	}

	if err := h.heartbeatProcessor.ProcessHeartbeat(ctx, record); err != nil {
		return nil, err
	}

	return &pb.HeartbeatResponse{
		Success:    true,
		Message:    "Heartbeat received",
		ServerTime: time.Now().UnixMilli(),
	}, nil
}

func (h *heartbeatServiceHandler) GetServiceStatus(ctx context.Context, req *pb.ServiceStatusRequest) (*pb.ServiceStatusResponse, error) {
	node, err := h.nodeRegistrar.GetNode(ctx, req.ServiceId)
	if err != nil {
		return nil, err
	}

	latest, err := h.heartbeatProcessor.GetLatest(ctx, req.ServiceId)
	var message string
	if err == nil && latest != nil {
		message = latest.Message
	}

	return &pb.ServiceStatusResponse{
		ServiceId:     node.ID,
		Status:        node.Status,
		Endpoint:      node.Endpoint,
		Version:       node.Version,
		LastHeartbeat: node.LastHeartbeat.UnixMilli(),
		Message:       message,
	}, nil
}

func (h *heartbeatServiceHandler) StreamHeartbeat(stream pb.HeartbeatService_StreamHeartbeatServer) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			h.logger.Debugf("Stream ended: %v", err)
			return nil
		}

		record := &domain.HeartbeatRecord{
			ServiceID: req.ServiceId,
			NodeID:    req.NodeId,
			Status:    req.Status,
			Message:   req.Message,
			Timestamp: time.UnixMilli(req.Timestamp),
		}
		if req.Metadata != "" {
			meta := make(domain.JSON)
			if err := json.Unmarshal([]byte(req.Metadata), &meta); err == nil {
				record.Metadata = meta
			}
		}

		if err := h.heartbeatProcessor.ProcessHeartbeat(stream.Context(), record); err != nil {
			h.logger.Errorf("Stream heartbeat error: %v", err)
		}

		if err := stream.Send(&pb.HeartbeatResponse{
			Success:    true,
			Message:    "Heartbeat acked",
			ServerTime: time.Now().UnixMilli(),
		}); err != nil {
			return err
		}
	}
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
