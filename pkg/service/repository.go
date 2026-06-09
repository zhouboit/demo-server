package service

import (
	"context"
	"time"

	"github.com/bozhou/dome-server/pkg/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type gormHeartbeatRepository struct {
	db *gorm.DB
}

func NewHeartbeatRepository(db *gorm.DB) domain.HeartbeatRepository {
	return &gormHeartbeatRepository{db: db}
}

func (r *gormHeartbeatRepository) CreateHeartbeat(ctx context.Context, record *domain.HeartbeatRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *gormHeartbeatRepository) GetLatestHeartbeat(ctx context.Context, serviceID string) (*domain.HeartbeatRecord, error) {
	var record domain.HeartbeatRecord
	err := r.db.WithContext(ctx).
		Where("service_id = ?", serviceID).
		Order("timestamp DESC").
		First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *gormHeartbeatRepository) GetHeartbeatHistory(ctx context.Context, serviceID string, limit int) ([]domain.HeartbeatRecord, error) {
	var records []domain.HeartbeatRecord
	if limit <= 0 {
		limit = 100
	}
	err := r.db.WithContext(ctx).
		Where("service_id = ?", serviceID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

type gormServiceNodeRepository struct {
	db *gorm.DB
}

func NewServiceNodeRepository(db *gorm.DB) domain.ServiceNodeRepository {
	return &gormServiceNodeRepository{db: db}
}

func (r *gormServiceNodeRepository) UpsertNode(ctx context.Context, node *domain.ServiceNode) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "name"}},
			DoUpdates: clause.AssignmentColumns([]string{"endpoint", "status", "last_heartbeat", "version", "metadata"}),
		}).
		Create(node).Error
}

func (r *gormServiceNodeRepository) GetNode(ctx context.Context, serviceID string) (*domain.ServiceNode, error) {
	var node domain.ServiceNode
	err := r.db.WithContext(ctx).Where("id = ?", serviceID).First(&node).Error
	if err != nil {
		return nil, err
	}
	return &node, nil
}

func (r *gormServiceNodeRepository) ListNodes(ctx context.Context) ([]domain.ServiceNode, error) {
	var nodes []domain.ServiceNode
	err := r.db.WithContext(ctx).Find(&nodes).Error
	return nodes, err
}

func (r *gormServiceNodeRepository) UpdateLastHeartbeat(ctx context.Context, serviceID string) error {
	return r.db.WithContext(ctx).
		Model(&domain.ServiceNode{}).
		Where("id = ?", serviceID).
		Updates(map[string]interface{}{
			"status":         "active",
			"last_heartbeat": time.Now(),
		}).Error
}

func (r *gormServiceNodeRepository) MarkInactiveNodes(ctx context.Context, threshold time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&domain.ServiceNode{}).
		Where("last_heartbeat < ? AND status = ?", threshold, "active").
		Update("status", "inactive")
	return result.RowsAffected, result.Error
}
