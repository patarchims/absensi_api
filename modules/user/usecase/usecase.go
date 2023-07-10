package usecase

import (
	"absensi_api/helper"
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"absensi_api/modules/user/entity"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type userUseCase struct {
	userRepository entity.UserRepository
}

func NewUserUseCase(ur entity.UserRepository) entity.UserUseCase {
	return &userUseCase{
		userRepository: ur,
	}
}

func (us *userUseCase) ValidasiTanggal(ctx context.Context, req string) (isTrue bool) {
	value := "((19|20)\\d\\d)-(0?[1-9]|1[012])-(0?[1-9]|[12][0-9]|3[01])"
	re := regexp.MustCompile(value)
	return re.MatchString(req)
}

func (us *userUseCase) VerifikasiData(ctx context.Context, req dto.ReqVerifikasiData) (res user.OTPUser, err error) {
	// CEK APAKAH USER SUDAH ADA DI APLIKASI MOBILE ?
	userDetail, errs := us.userRepository.SearchUserByNik(ctx, req.Email)
	if userDetail.Nik != "" || len(userDetail.Nik) > 0 || errs != nil {
		message := fmt.Sprintf("Data Anda sebelumnya sudah terdaftar sebagai pengguna Mobile %s. Silahkan login", os.Getenv("CONFIG_NAME_APP"))
		return res, errors.New(message)
	}

	// CEK USER APAKAH ADA DI KEMPLOY
	userKemploy, err := us.userRepository.SearchUserKemploy(ctx, req.Nik)
	if err != nil || userKemploy.Ktp == "" || len(userDetail.Nik) > 0 {
		message := fmt.Sprintf("Nik tidak terdaftar pada Sistem ", os.Getenv("CONFIG_NAME_APP"))
		return res, errors.New(message)
	}

	// JIKA DATA KEMPLOY DI TEMUKAN,
	// KIRIMKAN KODE OTP KE EMAIL USER
	// JIKA ADA EMAIL, KIRIMKAN KODE OTP
	exp := time.Now().Add(time.Minute + 5).Unix()
	otpKode := strconv.Itoa(int(exp))
	otpStr := otpKode[6:10]

	userOPT, err := us.userRepository.SaveOPT(ctx, req.Email, otpStr, userKemploy.Ktp)

	helper.SendMail(req.Email, req.Email, otpStr)

	return userOPT, nil
}

func (us *userUseCase) ResendKodeOTP(ctx context.Context, emailString string, userID string, nikUser string) (res user.OTPUser, err error) {
	// JIKA ADA EMAIL, KIRIMKAN KODE OTP
	exp := time.Now().Add(time.Minute + 5).Unix()
	otpKode := strconv.Itoa(int(exp))
	otpStr := otpKode[6:10]

	// SIMPAN KODE OTP
	kodeOPT, errs := us.userRepository.SaveOPT(ctx, emailString, otpStr, nikUser)
	if errs != nil {
		message := fmt.Sprintf("Kode OPT gagal dikirim %s", "")
		return kodeOPT, errors.New(message)
	}

	helper.SendMail(emailString, emailString, otpStr)

	return kodeOPT, nil
}

func (us *userUseCase) ChangePassword(ctx context.Context, userID int, req dto.RequestUpdatePassword) (err error) {
	userDetail, err := us.userRepository.GetUserByID(ctx, userID)

	if err != nil {
		message := fmt.Sprintf("Password user dengan nik %s, tidak dapat diubah", userDetail.Nik)
		return errors.New(message)
	}

	err = bcrypt.CompareHashAndPassword([]byte(userDetail.Password), []byte(req.OldPassword))

	if err != nil {
		message := fmt.Sprintf("Password tidak sesuai%s", "")
		return errors.New(message)
	}

	if len(req.NewPassword) < 5 {
		message := fmt.Sprintf("Password terdiri setidaknya 6(enam) karakter %s", "")
		return errors.New(message)
	}

	if req.NewPassword == req.OldPassword {
		message := fmt.Sprintf("Password tidak boleh sama dengan sebelumnya %s", "")
		return errors.New(message)
	}

	// DECRIPT PASSWORD USER
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.MinCost)
	if err != nil {
		return err
	}

	// JIKA PASSWORD LAMA SESUAI,
	// UBAH PASSWORD
	errg := us.userRepository.UpdatePasswordUser(ctx, string(passwordHash), userDetail)

	if errg != nil {
		return errg
	}

	return nil

}

func (us *userUseCase) ValidasiJamPulang(ctx context.Context, req dto.RequestAbsenKeluar, user user.ApiUser, instansi user.InstansiModel) (jamPulang string, err error) {
	// Ambil sift user
	var shift string
	switch req.Shift {
	case "P":
		shift = instansi.P
	case "S":
		shift = instansi.S
	case "M":
		shift = instansi.M
	case "L":
		shift = "00:00|00:00"
	default:
		shift = instansi.K
	}

	// JAM  DARI DATABASE
	jam := strings.Split(shift, "|")
	jamPulang = jam[1] + ":00"

	reqWaktuPulang := req.Tanggal + " " + req.JamKeluar
	jamPulangNow := req.Tanggal + " " + jamPulang

	formatWaktuPulang, err := time.Parse("2006-01-02 15:04:05", reqWaktuPulang)
	formatPulangNow, _ := time.Parse("2006-01-02 15:04:05", jamPulangNow)

	if err != nil {
		message := fmt.Sprintf("Format jam 'hh:mm:ss' %s", req.JamKeluar)
		return "", errors.New(message)
	}

	if formatPulangNow.Unix() > formatWaktuPulang.Unix() {
		message := fmt.Sprintf("Waktu pulang Anda adalah %s", jamPulangNow)
		return "", errors.New(message)
	}

	return "OK", nil
}

func (us *userUseCase) SignInByNik(ctx context.Context, req dto.RequesLoginByNIKtHeader) (err error) {
	// Cek Apakah NIK terdaftar pada sistem

	return nil
}

func (us *userUseCase) UpdatePhotoUser(ctx context.Context, user user.Users, path string) (err error) {
	if user.Status == "Karyawan" {
		_, err := us.userRepository.UpdatePhotoKaryawan(ctx, path, user)
		if err != nil {
			return err
		}
	}

	if user.Status == "Pasien" {
		_, err := us.userRepository.UpdatePhotoPasien(ctx, path, user)
		if err != nil {
			return err
		}
	}

	return nil
}
