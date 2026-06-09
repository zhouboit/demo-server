package service

import (
	"context"
	"time"

	"github.com/bozhou/dome-server/pkg/domain"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Services struct {
	Heartbeat *HeartbeatService
	Node      *NodeService
}

func NewServices(db *gorm.DB, logger *logrus.Logger) *Services {
	var heartbeatRepo domain.HeartbeatRepository = NewHeartbeatRepository(db)
	var nodeRepo domain.ServiceNodeRepository = NewServiceNodeRepository(db)

	return &Services{
		Heartbeat: NewHeartbeatService(heartbeatRepo, nodeRepo, logger),
		Node:      NewNodeService(nodeRepo, logger),
	}
}

func (s *Services) StartCleanup(ctx context.Context) {
	go s.Node.StartCleanupRoutine(ctx, 60*time.Second)
}
