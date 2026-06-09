package service

import (
	"context"
	"time"

	"github.com/bozhou/dome-server/pkg/domain"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type HeartbeatService struct {
	repo     domain.HeartbeatRepository
	nodeRepo domain.ServiceNodeRepository
	logger   *logrus.Logger
}

func NewHeartbeatService(repo domain.HeartbeatRepository, nodeRepo domain.ServiceNodeRepository, logger *logrus.Logger) *HeartbeatService {
	return &HeartbeatService{repo: repo, nodeRepo: nodeRepo, logger: logger}
}

func (s *HeartbeatService) ProcessHeartbeat(ctx context.Context, record *domain.HeartbeatRecord) error {
	if record.ID == "" {
		record.ID = uuid.New().String()
	}
	if record.Timestamp.IsZero() {
		record.Timestamp = time.Now()
	}
	if record.Metadata == nil {
		record.Metadata = make(domain.JSON)
	}

	if err := s.repo.CreateHeartbeat(ctx, record); err != nil {
		s.logger.Errorf("Failed to create heartbeat record: %v", err)
		return err
	}

	if err := s.nodeRepo.UpdateLastHeartbeat(ctx, record.ServiceID); err != nil {
		s.logger.Warnf("Failed to update last heartbeat for service %s: %v", record.ServiceID, err)
	}

	s.logger.Debugf("Heartbeat processed: service=%s node=%s status=%s", record.ServiceID, record.NodeID, record.Status)
	return nil
}

func (s *HeartbeatService) GetHistory(ctx context.Context, serviceID string, limit int) ([]domain.HeartbeatRecord, error) {
	return s.repo.GetHeartbeatHistory(ctx, serviceID, limit)
}

func (s *HeartbeatService) GetLatest(ctx context.Context, serviceID string) (*domain.HeartbeatRecord, error) {
	return s.repo.GetLatestHeartbeat(ctx, serviceID)
}
