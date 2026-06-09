package service

import (
	"context"
	"time"

	"github.com/bozhou/dome-server/pkg/domain"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type NodeService struct {
	repo   domain.ServiceNodeRepository
	logger *logrus.Logger
}

func NewNodeService(repo domain.ServiceNodeRepository, logger *logrus.Logger) *NodeService {
	return &NodeService{repo: repo, logger: logger}
}

func (s *NodeService) RegisterOrUpdateNode(ctx context.Context, node *domain.ServiceNode) error {
	if node.ID == "" {
		node.ID = uuid.New().String()
	}
	if node.RegisteredAt.IsZero() {
		node.RegisteredAt = time.Now()
	}
	node.LastHeartbeat = time.Now()
	if node.Status == "" {
		node.Status = "active"
	}
	if node.Metadata == nil {
		node.Metadata = make(domain.JSON)
	}

	return s.repo.UpsertNode(ctx, node)
}

func (s *NodeService) UpdateHeartbeat(ctx context.Context, serviceID string) error {
	return s.repo.UpdateLastHeartbeat(ctx, serviceID)
}

func (s *NodeService) GetNode(ctx context.Context, serviceID string) (*domain.ServiceNode, error) {
	return s.repo.GetNode(ctx, serviceID)
}

func (s *NodeService) ListNodes(ctx context.Context) ([]domain.ServiceNode, error) {
	return s.repo.ListNodes(ctx)
}

func (s *NodeService) CleanupInactiveNodes(ctx context.Context) (int64, error) {
	threshold := time.Now().Add(-5 * time.Minute)
	count, err := s.repo.MarkInactiveNodes(ctx, threshold)
	if err != nil {
		return 0, err
	}
	if count > 0 {
		s.logger.Infof("Marked %d nodes as inactive (no heartbeat for 5 minutes)", count)
	}
	return count, nil
}

func (s *NodeService) StartCleanupRoutine(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Cleanup routine stopped")
			return
		case <-ticker.C:
			if _, err := s.CleanupInactiveNodes(ctx); err != nil {
				s.logger.Errorf("Cleanup routine error: %v", err)
			}
		}
	}
}
