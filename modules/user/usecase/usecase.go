package usecase

import (
	"absensi_api/app/rest"
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"absensi_api/modules/user/entity"
	"absensi_api/pkg/helper"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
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

// ABENSI MASUK
func (us *userUseCase) AbsensiMasuk(ctx context.Context, req dto.RequestAbsensiMasuk, userID string) (res user.AbsesiModel, err error) {
	// API GOOGLE MAP BERBAYAR

	// LAKUKAN VALIDASI JAM DARI REQUEST YANG DILAKUKAN
	reqWaktu := req.Tanggal + " " + req.JamMasuk
	jam, err := time.Parse("2006-01-02 15:04:05", reqWaktu)
	fmt.Println(jam)
	if err != nil {
		message := fmt.Sprintf("Format jam 'hh:mm:ss' %s", req.JamMasuk)
		return res, errors.New(message)
	}

	// LAKUKAN VALIDASI TANGGAL
	valid := helper.ValidasiTanggal(req.Tanggal)
	if !valid {
		message := fmt.Sprintf("Format Tanggal (YYYY-MM-DD) %s", req.Tanggal)
		return res, errors.New(message)
	}

	// AMBIL DATA ABSENSI SAAT MELAKUKAN ABSENSI
	user, _ := us.userRepository.GetAbsensiByDate(ctx, req.Tanggal, userID)

	// CHECK APAKAH SUDAH MELAKUKAN ABSENSI
	if user.JamMasuk != "" {
		fmt.Println("Gagal Get Absensi By Data & User ID")
		message := fmt.Sprintf("Anda sudah melakukan absen masuk pada tanggal %s", req.Tanggal)
		return res, errors.New(message)
	}

	// SIMPAN DATA ABSENSI
	insert, err := us.userRepository.InserAbsensiMasuk(ctx, userID, req)
	if err != nil || insert.UidUser == "" {
		return res, errors.New(err.Error())
	}

	insert.Tanggal = insert.Tanggal[0:10]

	return insert, nil
}

func (us *userUseCase) AbsensiKeluar(ctx context.Context, req dto.RequestAbsensiKeluar, userID string) (res user.AbsesiModel, err error) {
	// LAKUKAN VALIDASI JAM DARI REQUEST YANG DILAKUKAN
	reqWaktu := req.Tanggal + " " + req.JamKeluar
	jam, err := time.Parse("2006-01-02 15:04:05", reqWaktu)
	fmt.Println(jam)
	if err != nil {
		message := fmt.Sprintf("Format jam 'hh:mm:ss' %s", req.JamKeluar)
		return res, errors.New(message)
	}

	// LAKUKAN VALIDASI TANGGAL
	valid := helper.ValidasiTanggal(req.Tanggal)
	if !valid {
		message := fmt.Sprintf("Format Tanggal (YYYY-MM-DD) %s", req.Tanggal)
		return res, errors.New(message)
	}

	// AMBIL DATA ABSENSI SAAT MELAKUKAN ABSENSI
	user, _ := us.userRepository.GetAbsensiByDate(ctx, req.Tanggal, userID)

	// CHECK APAKAH SUDAH
	// MELAKUKAN ABSENSI

	if user.JamMasuk == "00:00:00" || user.JamMasuk == "" {
		message := fmt.Sprintf("Anda belum melakukan absensi masuk pada tanggal %s", req.Tanggal)
		return res, errors.New(message)
	}

	if user.JamKeluar != "00:00:00" {
		message := fmt.Sprintf("Anda sudah melakukan absensi keluar pada tanggal %s", req.Tanggal)
		return res, errors.New(message)
	}

	// SIMPAN DATA ABSENSI
	insert, err := us.userRepository.AbsensiKeluar(ctx, userID, req)
	if err != nil || insert.UidUser == "" {
		return res, errors.New(err.Error())
	}

	insert.Tanggal = insert.Tanggal[0:10]

	return res, nil
}

func (us *userUseCase) ValidasiTanggal(ctx context.Context, req string) (isTrue bool) {
	value := "((19|20)\\d\\d)-(0?[1-9]|1[012])-(0?[1-9]|[12][0-9]|3[01])"
	re := regexp.MustCompile(value)
	return re.MatchString(req)
}

func (us *userUseCase) SaveAreaAbsensi(ctx context.Context, userID string, req dto.ReqSaveAreaAbsensi) (res user.KemployModel, err error) {
	user, err := us.userRepository.SearchUserByID(ctx, userID)
	if err != nil {
		return res, errors.New("gagal save data")
	}

	// JIKA USER DITEMUKAN
	// AMIL DATA USER
	// UPDATE PADA TABLE KEMPLOY
	userData, err := us.userRepository.UpdateKodeLokasiKemploy(ctx, user.Nik, req.KodeLokasi)
	if err != nil {
		return res, errors.New("gagal save data")
	}

	return userData, nil
}

func (us *userUseCase) VerifikasiData(ctx context.Context, req dto.ReqVerifikasiData) (res user.OTPUser, err error) {
	// CEK APAKAH USER SUDAH ADA DI APLIKASI MOBILE ?
	userDetail, errs := us.userRepository.SearchUserByNik(ctx, req.Nik)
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

func (us *userUseCase) CreateAccountUser(ctx context.Context, idOTP string, req dto.ReqCreateAccountUser) (res user.UserModel, err error) {
	// Ambil data dari table otp
	kodeOTP, _ := us.userRepository.FindOTPByID(ctx, idOTP)

	// BUAT AKUN DARI DATA OTP
	// var sha = sha1.New()
	// sha.Write([]byte(req.NewPassword))
	// var encrypted = sha.Sum(nil)
	// var passStr = fmt.Sprintf("%x", encrypted)

	// DECRIPT PASSWORD USER
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.MinCost)
	if err != nil {
		return res, err
	}

	// data := user.Users{Status: req.UserStatus, IsActive: "Y", Nik: req.Nik, Password: string(passwordHash)}
	// result := ur.DB.Create(&data)

	// INSERT DATA USER
	dataUser := user.UserModel{UidUser: uuid.NewString(), Nik: kodeOTP.Nik, Password: string(passwordHash), IdDevice: req.IdDevice, NamaDevice: req.NamaDevice, TokenDevice: req.TokenDevice}
	user, err := us.userRepository.InsertDataUser(ctx, dataUser)

	if err != nil {
		message := fmt.Sprintf("User gagal didaftarkan %s", "")
		return user, errors.New(message)
	}

	return user, nil
}

func (us *userUseCase) UserSersion(ctx context.Context, userID string) (res user.KemployModel, err error) {
	chekUser, err := us.userRepository.SearchUserByID(ctx, userID)

	if err != nil {
		return res, errors.New("token expired")
	}

	// GENERATE NEW TOKEN
	token, _ := rest.GenerateUserToken(chekUser.UidUser)
	kemploy, _ := us.userRepository.SearchUserKemploy(ctx, chekUser.Nik)
	kemploy.Token = token["token"]
	kemploy.RefreshToken = token["refresh_token"]
	kemploy.Tgllahir = kemploy.Tgllahir[0:10]

	return kemploy, nil
}

func (us *userUseCase) SignInNiWithDeviceUser(ctx context.Context, req dto.RequestLoginWithDevices) (res user.KemployModel, err error) {
	// VALIDASI BY NIK
	// JIKA NIK TIDAK DITEMUKAN DI TABLE USER,
	// User dengan nik tersebut belum terdaftar.
	chekUser, err := us.userRepository.SearchUserByNik(ctx, req.Nik)

	if err != nil || chekUser.Nik == "" {
		message := fmt.Sprintf("User dengan nik %s, belum terdaftar", req.Nik)
		return res, errors.New(message)
	}

	// VALIDASI PASSWORD
	// VERIFIKASI HASH PASSWORD
	err = bcrypt.CompareHashAndPassword([]byte(chekUser.Password), []byte(req.Password))
	if err != nil {
		message := fmt.Sprintf("Password tidak sesuai %s", "")
		return res, errors.New(message)
	}

	// VALIDASI DEVICE ID
	// VERIFIKASI DEVICE ID
	if req.TokenDevices != chekUser.TokenDevice {
		message := fmt.Sprintf("User dengan nik %s, sudah login dengan devices %s", req.Nik, chekUser.NamaDevice)
		return res, errors.New(message)
	}

	// GENERATE NEW TOKEN
	token, _ := rest.GenerateUserToken(chekUser.UidUser)
	kemploy, _ := us.userRepository.SearchUserKemploy(ctx, chekUser.Nik)
	kemploy.Tgllahir = kemploy.Tgllahir[0:10]
	kemploy.Token = token["token"]
	kemploy.RefreshToken = token["refresh_token"]

	return kemploy, nil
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
