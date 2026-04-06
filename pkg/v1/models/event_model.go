package models

import (
	"time"

	"gorm.io/gorm"
)

type EventLogs struct {
	gorm.Model
	Name           string    `gorm:"not null" json:"name"`
	Message        string    `json:"message"`
	FirstTimestamp time.Time `json:"first_timestamp"`
	Type           string    `gorm:"not null" json:"type"`
	Reason         string    `json:"reason"`
	Count          int       `json:"count"`

	ReadyReplicas  int 		 `json:"ready_replicas"`
	Replicas       int 	     `json:"replicas"`
	DisplayMsg     string    `json:"display_msg"`
}

type ResponseLogs struct {
	Name           string    `gorm:"not null" json:"name"`
	Message        string    `json:"message"`
	CreatedAt      time.Time `json:"created_at"`
	Reason         string    `json:"reason"`

	DisplayMsg     string    `json:"display_msg"`
}

type Response struct {
	Logs        []ResponseLogs `json:"logs"`
	Count       int64       `json:"count"`
	ServiceList []string    `json:"service_list"`
}

type QueryParams struct {
	Limit int
	Page  int

	ServiceName string
	QueryText   string
	StartDate   string
	EndDate     string
}
