package domain

import (
	"context"
	"time"
)

type HeartbeatRepository interface {
	CreateHeartbeat(ctx context.Context, record *HeartbeatRecord) error
	GetLatestHeartbeat(ctx context.Context, serviceID string) (*HeartbeatRecord, error)
	GetHeartbeatHistory(ctx context.Context, serviceID string, limit int) ([]HeartbeatRecord, error)
}

type ServiceNodeRepository interface {
	UpsertNode(ctx context.Context, node *ServiceNode) error
	GetNode(ctx context.Context, serviceID string) (*ServiceNode, error)
	ListNodes(ctx context.Context) ([]ServiceNode, error)
	UpdateLastHeartbeat(ctx context.Context, serviceID string) error
	MarkInactiveNodes(ctx context.Context, threshold time.Time) (int64, error)
}
