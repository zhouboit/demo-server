package domain

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// JSON is a custom type that stores JSON data as a map and serializes to/from JSON strings.
type JSON map[string]interface{}

func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSON)
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		return nil
	}
	return json.Unmarshal(bytes, j)
}

func (j JSON) MarshalJSON() ([]byte, error) {
	if j == nil {
		return []byte("null"), nil
	}
	return json.Marshal(map[string]interface{}(j))
}

func (j *JSON) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*j = make(JSON)
		return nil
	}
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	*j = m
	return nil
}

type HeartbeatRecord struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	ServiceID string    `gorm:"index;type:varchar(36)" json:"service_id"`
	NodeID    string    `gorm:"index;type:varchar(36)" json:"node_id"`
	Status    string    `gorm:"type:varchar(20)" json:"status"`
	Message   string    `gorm:"type:text" json:"message"`
	Timestamp time.Time `gorm:"index" json:"timestamp"`
	Metadata  JSON      `gorm:"type:text" json:"metadata"`
}

func (HeartbeatRecord) TableName() string {
	return "heartbeat_records"
}

type ServiceNode struct {
	ID            string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name          string    `gorm:"uniqueIndex;type:varchar(100)" json:"name"`
	Endpoint      string    `gorm:"type:varchar(255)" json:"endpoint"`
	Status        string    `gorm:"type:varchar(20);default:active" json:"status"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	RegisteredAt  time.Time `json:"registered_at"`
	Version       string    `gorm:"type:varchar(50)" json:"version"`
	Metadata      JSON      `gorm:"type:text" json:"metadata"`
}

func (ServiceNode) TableName() string {
	return "service_nodes"
}
