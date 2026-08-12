package models

import "time"

// ---------- MES ----------
type AuthUser struct {
	Id                int
	Rfid              string
	EngLastname       string
	RusLastname       string
	Active            int8
	Email             *string
	GroupId           int
	AvatarPath        *string
	RusFullname       *string
	EngFullname       *string
	InsertionDatetime *time.Time
	Height            *int
	ClothingSize      *int
	ShoeSize          *int
	GlovesSize        *int
	FrameId           *int
	ShiftId           *int
}

type MesSkudLog struct {
	DeviceName        *string
	PositionName      *string
	SkudName          *string
	SkudSurname       *string
	SkudLastname      *string
	UserId            *int
	LogDatetime       time.Time
	InsertionDatetime *time.Time
}

// ---------- SKUD ----------
type SkudLog struct {
	DeviceName   *string
	PositionName *string
	Surname      string
	Name         string
	Lastname     string
	Datetime     time.Time
}
