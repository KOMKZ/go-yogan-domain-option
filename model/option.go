package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type Option struct {
	ID              uint      `gorm:"primarykey" json:"id"`
	Key             string    `gorm:"column:key;size:100;uniqueIndex;not null" json:"key"`
	Value           string    `gorm:"type:text;not null" json:"value"`
	GroupType       string    `gorm:"size:50;not null;default:system;index" json:"group_type"`
	Component       string    `gorm:"size:50" json:"component"`
	ComponentParams JSONValue `gorm:"type:json" json:"component_params"`
	CreatedAt       time.Time `gorm:"not null;index" json:"created_at"`
	UpdatedAt       time.Time `gorm:"not null" json:"updated_at"`
}

func (Option) TableName() string {
	return "options"
}

type JSONValue map[string]interface{}

func (j *JSONValue) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

func (j JSONValue) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j JSONValue) String() string {
	if j == nil {
		return ""
	}
	bytes, err := json.Marshal(j)
	if err != nil {
		return ""
	}
	return string(bytes)
}
