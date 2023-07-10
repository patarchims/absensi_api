package repository

import (
	"absensi_api/modules/lib"
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"absensi_api/modules/user/entity"
	"context"
	"errors"
	"fmt"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type userRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) entity.UserRepository {
	return &userRepository{
		DB: db,
	}
}

func (ur *userRepository) GetKemployeByKTPAndID(ctx context.Context, ktp string, idKaryawan string) (user user.Kemploye, err error) {
	query := "SELECT * FROM vicore_hrd.kemployee WHERE ktp=? AND idk=?  LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, ktp, idKaryawan).Scan(&user)

	if result.Error != nil {
		return user, err
	}

	return user, nil
}

func (ur *userRepository) SearchUsers(ctx context.Context, email string) (users user.Users, err error) {
	query := "SELECT * FROM vicore_usr.users AS a INNER JOIN vicore_hrd.kemployee AS b ON a.user_id = b.idk WHERE a.email=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, email).Scan(&users)
	logrus.Println(query)

	if result.Error != nil {
		return users, err
	}

	return users, nil
}
func (ur *userRepository) SearchUsersByEmailAndModul(ctx context.Context, email string, modul string) (users user.Users, err error) {
	query := "SELECT * FROM vicore_usr.users AS a INNER JOIN vicore_hrd.kemployee AS b ON a.user_id = b.idk WHERE a.email=? AND a.kode_modul=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, email, modul).Scan(&users)

	if result.Error != nil {
		return users, err
	}

	return users, nil
}

func (ur *userRepository) SaveUsers(ctx context.Context, user user.Users) (res user.Users, err error) {
	result := ur.DB.Create(&user)
	if result.Error != nil {
		return user, err
	}
	return user, nil
}
func (ur *userRepository) SaveDataUsers(ctx context.Context, user user.DataUsers) (res user.DataUsers, err error) {
	result := ur.DB.Create(&user)
	if result.Error != nil {
		return user, err
	}
	return user, nil
}

func (ur *userRepository) SaveOPT(ctx context.Context, email string, kodeOPT string, exp int) (opt user.OTPUser, err error) {
	data := user.OTPUser{Email: email, KodeOtp: kodeOPT, Exp: exp}

	result := ur.DB.Create(&data)

	if result.Error != nil {
		return data, err
	}

	return data, nil
}

func (ur *userRepository) OTPVerify(ctx context.Context, req dto.VerifyOTP) (res user.OTPUser, err error) {
	query := "SELECT * FROM vicore_usr.users_otp  WHERE email = ? AND kode_otp=?"
	result := ur.DB.WithContext(ctx).Raw(query, req.Email, req.KodeOtp).Scan(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

func (ur *userRepository) GetKemployeByKTP(ctx context.Context, ktp string) (user user.Kemploye, err error) {
	query := "SELECT * FROM vicore_hrd.kemployee WHERE ktp=?  LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, ktp).Scan(&user)

	if result.Error != nil {
		return user, err
	}

	return user, nil
}
func (ur *userRepository) GetKemploye(ctx context.Context, params string) (user user.Kemploye, err error) {
	query := "SELECT * FROM vicore_hrd.kemployee WHERE  email=? OR hp=? OR ktp=? OR idk=?   LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, params, params, params, params).Scan(&user)
	// result := ur.DB.Where("email = ?", params).Or("hp = ?", params).Or("ktp = ?", params).Or("idk = ?", params).First(&user)

	if result.Error != nil {
		return user, err
	}

	return user, nil
}

func (ur *userRepository) GetUsersByID(ctx context.Context, userID string) (users user.Users, err error) {
	query := "SELECT * FROM vicore_usr.users AS a INNER JOIN vicore_hrd.kemployee AS b ON a.user_id = b.idk WHERE a.user_id=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, userID).Scan(&users)

	if result.Error != nil {
		return users, err
	}

	return users, nil
}

func (ur *userRepository) SearchUserByActivatedCode(ctx context.Context, activatedCode string) (users user.Users, err error) {
	query := "SELECT * FROM vicore_usr.users AS a INNER JOIN vicore_hrd.kemployee AS b ON a.user_id = b.idk WHERE a.activated_code=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, activatedCode).Scan(&users)
	if result.Error != nil {
		return users, errors.New("kode activasi tidak ditemukan")
	}

	return users, nil

}

func (ur *userRepository) GetKPelayananByKode(ctx context.Context, kode string) (res lib.KPelayanan, err error) {
	result := ur.DB.Where("kd_bag = ?", kode).First(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}
func (ur *userRepository) UpdateUserActive(ctx context.Context, activatedCode string) {
	ur.DB.Model(user.Users{}).Where("activated_code  = ?", activatedCode).Updates(user.Users{UserStatus: "activated"})
}
