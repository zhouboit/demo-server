package grpc

import (
	"context"
	"encoding/json"
	"time"

	"github.com/bozhou/dome-server/pkg/domain"
	pb "github.com/bozhou/dome-server/pkg/proto/gen"
	"github.com/sirupsen/logrus"
)

// HeartbeatProcessor processes heartbeat records (used by gRPC handler).
type HeartbeatProcessor interface {
	ProcessHeartbeat(ctx context.Context, record *domain.HeartbeatRecord) error
	GetLatest(ctx context.Context, serviceID string) (*domain.HeartbeatRecord, error)
}

// NodeRegistrar registers or updates service nodes.
type NodeRegistrar interface {
	RegisterOrUpdateNode(ctx context.Context, node *domain.ServiceNode) error
	GetNode(ctx context.Context, serviceID string) (*domain.ServiceNode, error)
}

type heartbeatServiceServer struct {
	pb.UnimplementedHeartbeatServiceServer
	heartbeatProcessor HeartbeatProcessor
	nodeRegistrar       NodeRegistrar
	logger              *logrus.Logger
}

func newHeartbeatServiceHandler(hp HeartbeatProcessor, nr NodeRegistrar, logger *logrus.Logger) *heartbeatServiceServer {
	return &heartbeatServiceServer{
		heartbeatProcessor: hp,
		nodeRegistrar:      nr,
		logger:             logger,
	}
}

func (s *heartbeatServiceServer) SendHeartbeat(ctx context.Context, req *pb.HeartbeatRequest) (*pb.HeartbeatResponse, error) {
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
	if err := s.nodeRegistrar.RegisterOrUpdateNode(ctx, node); err != nil {
		s.logger.Warnf("Failed to register/update node: %v", err)
	}

	if err := s.heartbeatProcessor.ProcessHeartbeat(ctx, record); err != nil {
		return nil, err
	}

	return &pb.HeartbeatResponse{
		Success:    true,
		Message:    "Heartbeat received",
		ServerTime: time.Now().UnixMilli(),
	}, nil
}

func (s *heartbeatServiceServer) GetServiceStatus(ctx context.Context, req *pb.ServiceStatusRequest) (*pb.ServiceStatusResponse, error) {
	node, err := s.nodeRegistrar.GetNode(ctx, req.ServiceId)
	if err != nil {
		return nil, err
	}

	latest, err := s.heartbeatProcessor.GetLatest(ctx, req.ServiceId)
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

func (s *heartbeatServiceServer) StreamHeartbeat(stream pb.HeartbeatService_StreamHeartbeatServer) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			s.logger.Debugf("Stream ended: %v", err)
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

		if err := s.heartbeatProcessor.ProcessHeartbeat(stream.Context(), record); err != nil {
			s.logger.Errorf("Stream heartbeat error: %v", err)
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
