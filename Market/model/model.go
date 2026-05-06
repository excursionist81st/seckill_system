package model

import "time"

type Goods struct {
	ID        uint64    `gorm:"primaryKey;autoincrement:False" json:"id"`
	Name      string    `gorm:"unique;not null" json:"name"`
	Price     float64   `gorm:"not null" json:"price"`
	Stock     int64     `gorm:"not null" json:"stock"`
	StartTime time.Time `gorm:"not null" json:"start_time"`
	EndTime   time.Time `gorm:"not null" json:"end_time"`
}
type Buy struct {
	GoodsID uint64
	Sum     int64
}
type Order struct {
	ID         uint64 `gorm:"primaryKey;autoincrement:False" json:"id"`
	GoodsID    uint64 `gorm:"not null" json:"goods_id"`
	CustomerID uint64 `gorm:"not null" json:"customer_id"`
}
