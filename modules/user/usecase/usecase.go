package usecase

import (
	"absensi_api/helper"
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"absensi_api/modules/user/entity"
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/xlzd/gotp"
)

type userUseCase struct {
	userRepository entity.UserRepository
}

func NewUserUseCase(ur entity.UserRepository) entity.UserUseCase {
	return &userUseCase{
		userRepository: ur,
	}
}

func (us *userUseCase) CreateUserAndSendOTP(ctx context.Context, req dto.CreateAccountUser) (valueUser user.DataUsers, err error) {
	// cari data user terlebih dahulu
	data, err := us.userRepository.GetKemployeByKTP(ctx, req.NIK)
	if err != nil || data.Ktp == "" {
		str := fmt.Sprintf("Karyawan tidak dapat didaftarkan %s", "")
		return valueUser, errors.New(str)
	}

	if len(req.Password) < 5 {
		str := fmt.Sprintf("Password harus lebih dari 5 karakter %s", "")
		return valueUser, errors.New(str)
	}

	var sha = sha1.New()
	sha.Write([]byte(req.Password))
	var encrypted = sha.Sum(nil)
	var passStr = fmt.Sprintf("%x", encrypted)

	var otp = gotp.RandomSecret(5)

	// KIRIMKAN OTP KE EMAIL
	helper.SendMail(data.Email, data.Email, otp)

	dataUser := user.DataUsers{ReqStatus: "0", NotifStatus: "0", DelStatus: "false", Email: data.Email, Nik: data.Ktp, NoHp: data.Hp, KodeModul: req.KodeModul, UserStatus: "deactivated", UserId: data.Idk, Password: passStr, CreateUser: "Create From Tablet", CreatePc: "None", ActivatedCode: otp}

	res, err := us.userRepository.SaveDataUsers(ctx, dataUser)
	if err != nil {
		str := fmt.Sprintf("Data gagal diregistrasi %s", "")
		return res, errors.New(str)
	}

	return res, nil
}

func (us *userUseCase) CreateAccountUser(ctx context.Context, req dto.CreateUserAccount) (valueUser user.Users, err error) {
	// GET DATA USER TERLEBIH DAHULU

	if req.RepeatPassword != req.Password {
		str := fmt.Sprintf("Password tidak sama %s", "")
		return valueUser, errors.New(str)
	}

	value, errs := us.userRepository.GetKemployeByKTP(ctx, req.NIK)

	if errs != nil {
		return valueUser, errors.New(err.Error())
	}

	var sha = sha1.New()
	sha.Write([]byte(req.Password))
	var encrypted = sha.Sum(nil)
	var passStr = fmt.Sprintf("%x", encrypted)

	// SIMPAN DATA USER
	dataUser := user.Users{ReqStatus: "0", NotifStatus: "0", DelStatus: "false", Email: req.Email, Nik: value.Ktp, NoHp: value.Hp, KodeModul: req.KodeModul, UserStatus: "activated", UserId: value.Idk, Password: passStr, CreateUser: "Create From Tablet"}

	res, err := us.userRepository.SaveUsers(ctx, dataUser)
	if err != nil {
		str := fmt.Sprintf("Data gagal diregistrasi %s", "")
		return res, errors.New(str)
	}

	return res, nil

}

func (us *userUseCase) RegisterUser(ctx context.Context, req dto.RegisterUser) (kodeOPT user.OTPUser, err error) {
	// CHECK USER APAKAH ADA DI KEMPLOYEE
	karyawan, err := us.userRepository.GetKemployeByKTPAndID(ctx, req.NIK, req.IDK)

	if err != nil {
		message := fmt.Sprintf("Karyawan dengan nik %s, \ntidak dapat ditemukan", req.NIK)
		return kodeOPT, errors.New(message)
	}

	if karyawan.Idk == "" {
		message := fmt.Sprintf("Karyawan dengan nik %s dan ID %s , \ntidak dapat ditemukan", req.NIK, req.IDK)
		return kodeOPT, errors.New(message)
	}

	// CARI USER DENGAN DIK TERSEBUT
	user, _ := us.userRepository.SearchUsers(ctx, req.Email)

	if user.Email != "" {
		message := fmt.Sprintf("Karyawan dengan email %s\ntersebut, sudah terdaftar", req.Email)
		return kodeOPT, errors.New(message)
	}

	exp := time.Now().Add(time.Minute + 5).Unix()
	otpKode := strconv.Itoa(int(exp))
	otpStr := otpKode[4:10]

	// SIMPAN KODE OTP
	kodeOPT, errs := us.userRepository.SaveOPT(ctx, req.Email, otpStr, int(exp))
	if errs != nil {
		message := fmt.Sprintf("Kode OPT gagal dikirim %s", "")
		return kodeOPT, errors.New(message)
	}

	helper.SendMail(req.Email, req.Email, otpStr)

	return kodeOPT, nil

}

func (us *userUseCase) SignInEmailWithPassword(ctx context.Context, req dto.RequestLoginEmailAndPassword) (res user.Users, err error) {
	user, err := us.userRepository.SearchUsersByEmailAndModul(ctx, req.Email, req.KodeModul)

	if err != nil || user.Email == "" {
		message := fmt.Sprintf("User dengan email %s, \ntidak dapat ditemukan \ndengan kode modul %s", req.Email, req.KodeModul)
		return res, errors.New(message)
	}

	var sha = sha1.New()
	sha.Write([]byte(req.Password))
	var encrypted = sha.Sum(nil)
	var passStr = fmt.Sprintf("%x", encrypted)

	if user.Password == passStr {
		return user, nil
	} else {
		message := fmt.Sprintf("Password Salah %s", "")
		return res, errors.New(message)
	}

}

func (us *userUseCase) SignInUserWithDevices(ctx context.Context, req dto.RequesLoginWithDevices) (res user.Users, err error) {
	user, err := us.userRepository.SearchUsers(ctx, req.Email)
	if err != nil || user.Email == "" {
		message := fmt.Sprintf("User dengan email %s, \ntidak dapat ditemukan", req.Email)
		return res, errors.New(message)
	}

	var sha = sha1.New()
	sha.Write([]byte(req.Password))
	var encrypted = sha.Sum(nil)
	var passStr = fmt.Sprintf("%x", encrypted)

	if user.Password == passStr {
		return user, nil
	} else {
		message := fmt.Sprintf("Password Salah %s", "")
		return res, errors.New(message)
	}

}

func (us *userUseCase) ActivatedCodeUser(ctx context.Context, req dto.RequestActivatedCode) (res user.Users, err error) {
	users, errs := us.userRepository.SearchUserByActivatedCode(ctx, req.ActivatedCode)

	if errs != nil || len(users.Nik) <= 2 {
		message := fmt.Sprintf("Kode tidak ditemuakan %s", "")
		return res, errors.New(message)
	}

	if users.UserStatus == "activated" {
		message := fmt.Sprintf("Kode sudah diaktivasi %s", "")
		return res, errors.New(message)
	}

	return users, nil
}
