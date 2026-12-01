package models

import (
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Application struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID          bson.ObjectID `bson:"user_id" json:"-"`
	Company         string        `bson:"company" json:"company"`
	Position        string        `bson:"position" json:"position"`
	Status          string        `bson:"status" json:"status"`
	ApplicationDate string        `bson:"application_date" json:"applicationDate"`
	CreatedAt       time.Time     `bson:"created_at" json:"createdAt"`
	UpdatedAt       time.Time     `bson:"updated_at" json:"updatedAt"`
}

var statuses = map[string]bool{
	"applied": true, "interview": true, "offer": true, "rejected": true, "withdrawn": true,
}

func NormalizeStatus(status string) (string, bool) {
	status = strings.ToLower(strings.TrimSpace(status))
	return status, statuses[status]
}
