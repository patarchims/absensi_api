package usecase

import (
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (us *userUseCase) CreateAccountUserUsecaseV2(idOTP string, req dto.ReqCreateAccountUserV2) (res user.UserModel, err error) {
	// Ambil data dari table otp
	kodeOTP, _ := us.userRepository.FindOTPByIDRepository(idOTP)

	// DECRIPT PASSWORD USER
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.MinCost)

	if err != nil {
		return res, err
	}

	// INSERT DATA USER
	dataUser := user.UserModel{UidUser: uuid.NewString(), Nik: kodeOTP.Nik, Password: string(passwordHash), IdDevice: req.IdDevice, NamaDevice: req.NamaDevice, TokenDevice: req.TokenDevice}
	user, err := us.userRepository.InsertDataUserRepository(dataUser)

	if err != nil {
		message := fmt.Sprintf("User gagal didaftarkan %s", "")
		return user, errors.New(message)
	}

	return user, nil
}
