package entity

import (
	"absensi_api/modules/lib"
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"context"
)

// UserUseCase
type UserUseCase interface {
	RegisterUser(ctx context.Context, req dto.RegisterUser) (kodeOPT user.OTPUser, err error)
	CreateAccountUser(ctx context.Context, req dto.CreateUserAccount) (valueUser user.Users, err error)
	SignInUserWithDevices(ctx context.Context, req dto.RequesLoginWithDevices) (res user.Users, err error)
	// CreateUserAndSendOTP(ctx context.Context, req dto.CreateAccountUser) (valueUser user.Users, err error)
	SignInEmailWithPassword(ctx context.Context, req dto.RequestLoginEmailAndPassword) (res user.Users, err error)
	ActivatedCodeUser(ctx context.Context, req dto.RequestActivatedCode) (res user.Users, err error)
	CreateUserAndSendOTP(ctx context.Context, req dto.CreateAccountUser) (valueUser user.DataUsers, err error)
}

// UserRepository
type UserRepository interface {
	GetKemployeByKTPAndID(ctx context.Context, ktp string, idKaryawan string) (user user.Kemploye, err error)
	GetKemployeByKTP(ctx context.Context, ktp string) (user user.Kemploye, err error)
	SaveOPT(ctx context.Context, email string, kodeOPT string, exp int) (opt user.OTPUser, err error)

	//
	SearchUsers(ctx context.Context, email string) (users user.Users, err error)
	GetUsersByID(ctx context.Context, userID string) (users user.Users, err error)

	OTPVerify(ctx context.Context, req dto.VerifyOTP) (res user.OTPUser, err error)
	SaveUsers(ctx context.Context, user user.Users) (res user.Users, err error)
	GetKemploye(ctx context.Context, params string) (user user.Kemploye, err error)
	SearchUserByActivatedCode(ctx context.Context, activatedCode string) (users user.Users, err error)
	GetKPelayananByKode(ctx context.Context, kode string) (res lib.KPelayanan, err error)
	UpdateUserActive(ctx context.Context, activatedCode string)
	SaveDataUsers(ctx context.Context, user user.DataUsers) (res user.DataUsers, err error)
	SearchUsersByEmailAndModul(ctx context.Context, email string, modul string) (users user.Users, err error)
}

// Mapper
type IUserMapper interface {
	ToSendOTP(data user.OTPUser, email string, req dto.RegisterUser) (value dto.UserOTPStatus)
	ToUserResponse(data user.Users, token string, refreshToken string, pelayanan lib.KPelayanan) (value dto.UsersResponse)
}
