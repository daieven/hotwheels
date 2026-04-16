package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"column:username;type:varchar(50);not null;default:'';uniqueIndex"`
	Password string `gorm:"column:password;type:varchar(100);not null;default:''"`
	IsAdmin  bool   `gorm:"column:is_admin;type:bool;not null;default:false;index"`
}
