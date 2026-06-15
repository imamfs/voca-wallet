package entity

import "time"

type Owner struct {
	ID         string    `gorm:"column:id;primaryKey"`
	Name       string    `gorm:"column:name"`
	DateJoined time.Time `gorm:"column:date_joined"`
}
