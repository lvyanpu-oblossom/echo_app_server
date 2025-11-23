package model

import (
	"context"
	"echo_app_golang/util"
	"time"

	"github.com/uptrace/bun"
)

const (
	UserTypeNormal    = 1
	UserTypeAnonymous = 0

	UserStatusActive   = 0
	UserStatusCooling  = 1
	UserStatusUnlocked = 2
	UserStatusBanned   = 3

	UserGenderMale   = 1
	UserGenderFemale = 2
)

type User struct {
	ID              string     `db:"id"`
	AppID           string     `db:"app_id"`
	Name            string     `db:"name"`
	DeviceName      string     `db:"device_name"` // 设备名称，匿名用户时使用
	Email           string     `db:"email"`
	Phone           string     `db:"phone"`
	EmailVerifiedAt *time.Time `db:"email_verified_at"`
	PhoneVerifiedAt *time.Time `db:"phone_verified_at"`
	Password        string     `db:"password"`
	UserType        int        `db:"user_type"` // 用户类型 0普通用户 1游客账户 2第三方登录用户
	RememberToken   string     `db:"remember_token,null"`
	Avatar          string     `db:"avatar"`
	Gender          int        `db:"gender"` // 用户性别:1男2女
	DateOfBirth     string     `db:"date_of_birth"`
	Intro           string     `db:"intro"`
	AgeGroup        string     `db:"age_group"`
	Activated       int        `db:"activated"` // 0正常 1账户冷却中 2账户解除冷却 3账户被封禁
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
	DeletedAt       *time.Time `db:"deleted_at,null"`
}

func GetUserByID(ctx context.Context, db *bun.DB, appID string, userID string) (*User, error) {
	var user User
	err := db.NewSelect().Model(&user).
		Where("id = ?", userID).
		Where("app_id = ?", appID).
		Where("activated = ?", UserStatusActive).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	if user.ID == "" {
		return nil, nil
	}
	return &user, nil
}
