package entity

import (
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"context"
)

// UserUseCase
type UserUseCase interface {
	ValidasiTanggal(ctx context.Context, req string) (isTrue bool)
	ValidasiJamPulang(ctx context.Context, req dto.RequestAbsenKeluar, user user.ApiUser, instansi user.InstansiModel) (jamPulang string, err error)
	SignInByNik(ctx context.Context, req dto.RequesLoginByNIKtHeader) (err error)
	UpdatePhotoUser(ctx context.Context, user user.Users, path string) (err error)
	ChangePassword(ctx context.Context, userID int, req dto.RequestUpdatePassword) (err error)
	VerifikasiData(ctx context.Context, req dto.ReqVerifikasiData) (res user.OTPUser, err error)
	ResendKodeOTP(ctx context.Context, emailString string, userID string, nikUser string) (res user.OTPUser, err error)
	CreateAccountUser(ctx context.Context, idOTP string, req dto.ReqCreateAccountUser) (res user.UserModel, err error)
	SaveAreaAbsensi(ctx context.Context, userID string, req dto.ReqSaveAreaAbsensi) (res user.KemployModel, err error)

	SignInNiWithDeviceUser(ctx context.Context, req dto.RequestLoginWithDevices) (res user.KemployModel, err error)
	UserSersion(ctx context.Context, userID string) (res user.KemployModel, err error)
	AbsensiMasuk(ctx context.Context, req dto.RequestAbsensiMasuk, userID string) (res user.AbsesiModel, err error)
	AbsensiKeluar(ctx context.Context, req dto.RequestAbsensiKeluar, userID string) (res user.AbsesiModel, err error)
}

// UserRepository
type UserRepository interface {
	// SEARCH USER PADA TABLE vicore_absensi.user
	SearchUserByNik(ctx context.Context, nik string) (res user.UserModel, err error)
	SearchUserByID(c context.Context, userID string) (res user.UserModel, err error)
	OTPVerify(ctx context.Context, kodeOTP string, idOTP string) (res user.OTPUser, err error)
	UpdateKodeLokasiKemploy(ctx context.Context, nik string, kodeLokasi string) (res user.KemployModel, err error)
	AbsensiKeluar(ctx context.Context, userID string, req dto.RequestAbsensiKeluar) (res user.AbsesiModel, err error)
	TakeAbsensiUser(ctx context.Context, userID string, tanggal string) (res user.AbsesiModel, err error)

	SearhUserByNIK(ctx context.Context, nik string) (res user.UserModel, err error)
	GetAbsensiByDate(ctx context.Context, tanggal string, userID string) (res user.AbsesiModel, err error)
	InserAbsensiMasuk(ctx context.Context, userID string, req dto.RequestAbsensiMasuk) (res user.AbsesiModel, err error)
	// Search user hrd pada kemploy
	SearchUserKemploy(ctx context.Context, nik string) (res user.KemployModel, err error)
	SaveOPT(ctx context.Context, email string, kodeOPT string, nikUser string) (opt user.OTPUser, err error)
	FindOTPByID(ctx context.Context, idOTP string) (res user.OTPUser, err error)
	InsertDataUser(ctx context.Context, data user.UserModel) (res user.UserModel, err error)

	GetByID(ctx context.Context, userID int) (res user.ApiUser, err error)
	GetUserByID(ctx context.Context, userID int) (res user.Users, err error)
	UpdatePasswordUser(ctx context.Context, newPassword string, userDetail user.Users) (err error)
	SendOtpToEmail(ctx context.Context, strNIK string, strEmail string) (res user.KodeOtp, err error)
	UpdatePasswordUserByNIK(ctx context.Context, newPassword string, nik string) (err error)
	RiwayatAbsenWithLimit(ctx context.Context, userID int) (res []user.Absensi, err error)

	SaveDeviceUser(ctx context.Context, req dto.RequesLoginWithDevices, idUser int) (res user.ProfilePasien, err error)
	UpdateAlamatSelectedUser(ctx context.Context, idAlamat int, idUser int) (res user.AlamatUser, err error)

	// UPDATE DATA USER KARYAWAN & PASIEN
	UpdateKaryawanByNik(ctx context.Context, strNIK string, req dto.RequestUpdateProfil) (res user.Kemploye, err error)
	UpdatePasienByNik(ctx context.Context, strNIK string, req dto.RequestUpdateProfil) (res user.Pasien, err error)

	IntansiUser(ctx context.Context) (res user.InstansiModel, err error)
	GetShift(ctx context.Context, userID int) (res user.ShiftModel, err error)
	GetShiftByNIK(ctx context.Context, nikStr string) (res user.ShiftModel, err error)
	InsertAbsenMasuk(ctx context.Context, userID int, req dto.RequestAbsenMasuk) (res user.Absensi, err error)
	GetAbsenByDate(ctx context.Context, date string) (res user.Absensi, err error)
	CheckAbsenKeluar(ctx context.Context, userID int, req dto.RequestAbsenKeluar) (res user.Absensi, err error)
	InsertAbsenKeluar(ctx context.Context, userID int, req dto.RequestAbsenKeluar) (res user.Absensi, err error)
	RiwayatAbsen(ctx context.Context, userID int, req dto.RequestHistoryAbsensi) (res []user.Absensi, err error)
	TakeAbsensi(ctx context.Context, userID int, date string) (res user.Absensi, err error)
	GetDebitur(ctx context.Context) (req []user.DebiturModel, err error)

	CariUserByNIK(ctx context.Context, nikUser string) (res user.Users, err error)
	CariKaryawanByNIK(ctx context.Context, nikStr string) (res user.Kemploye, err error)
	CariPasienByNIK(ctx context.Context, nikStr string) (res user.Pasien, err error)
	SearchEmploye(ctx context.Context, nikStr string) (res user.Kemploye, err error)
	SearchPasien(ctx context.Context, nikStr string) (res user.ProfilePasien, err error)

	// REGISTRASI
	CreateOPT(ctx context.Context, req dto.RequestRegiterUser, userStatus string) (res user.KodeOtp, err error)
	RegistrasiUser(ctx context.Context, req dto.RequestCreateAccount) (res user.Users, err error)
	OTPVerifikasi(ctx context.Context, req dto.RequestOTPVerifikasi) (res user.KodeOtp, err error)
	RegisterKaryawan(ctx context.Context, req dto.RequestRegiterUser) (res user.Users, err error)
	RegisterPasien(ctx context.Context, req dto.RequestRegiterUser, norm string) (res user.Users, err error)

	// CREATE AKUN
	UpdateAkunKaryawan(ctx context.Context, req dto.RequestCreateAccount) (res user.Kemploye, err error)
	UpdateAkunPasien(ctx context.Context, req dto.RequestCreateAccount) (res user.ProfilePasien, err error)
	UpdatePhotoKaryawan(ctx context.Context, filePath string, user user.Users) (res user.Kemploye, err error)
	UpdatePhotoPasien(ctx context.Context, filePath string, user user.Users) (res user.ProfilePasien, err error)
	AlamatUser(ctx context.Context, nik string) (res []user.AlamatUser, err error)
	GetAlamat(ctx context.Context, idAlamat int) (res user.AlamatUser, err error)
	SaveAlamatUser(ctx context.Context, req dto.RequestAlamatUser, nikUser string) (err error)
	DeleteAlamatUser(ctx context.Context, req dto.RequestDeleteAlamat) (err error)

	// FINDE USER
	FindKarywanByEmail(email string) (isVailable bool)
	FindKarywanByNoHP(noHP string) (isVailable bool)
	FindPasienByEmail(email string) (isVailable bool)
	FindPasienByNoHP(noHP string) (isVailable bool)
}

// Mapper
type IUserMapper interface {
	ToUserModel(data user.ApiUser) (value user.User)
	ToSendOTP(data user.KodeOtp, userStatus string, email string, noHP string) (value dto.UserOTPStatus)
	ToTokenUserResponse(data user.OTPUser, token string, refreshToken string) (value dto.TokenUserResponse)
	ToTokenResponse(token string, refreshToken string) (value dto.TokenResponse)
	ToAbsensiResponse(data user.AbsesiModel) (value dto.UserAbsensiResponse)
}
