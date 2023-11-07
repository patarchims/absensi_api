package entity

import (
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
)

// UserUseCase
type UserUseCase interface {
	UpdatePhotoUserUsecase(user user.Users, path string) (err error)
	ValidasiJamPulangUsecase(req dto.RequestAbsenKeluar, user user.ApiUser, instansi user.InstansiModel) (jamPulang string, err error)
	CreateAccountUserUsecase(idOTP string, req dto.ReqCreateAccountUser) (res user.UserModel, err error)
	VerifikasiDataUsecase(nik string, email string) (res user.OTPUser, err error)
	ResendKodeOTPUsecase(emailString string, userID string, nikUser string) (res user.OTPUser, err error)
	SaveAreaAbsensiUsecase(userID string, kodeLokasi string) (res user.KemployModel, err error)
	SignInNiWithDeviceUserUsecase(nik string, password string, tokenDevice string) (res user.KemployModel, err error)
	ChangePasswordUsecase(userID string, newPassword string, oldPassword string) (err error)
	UserSersionUsecase(userID string) (res user.KemployModel, err error)
	AbsensiMasukUsecase(jamMasuk string, tanggal string, userID string) (res user.AbsesiModel, err error)
	AbsensiKeluarUsecase(jamKeluar string, tanggal string, userID string) (res user.AbsesiModel, err error)
	ValidasiTanggalUsecase(req string) (isTrue bool)
	CreateAccountUserUsecaseV2(idOTP string, req dto.ReqCreateAccountUserV2) (res user.UserModel, err error)
}

// UserRepository
type UserRepository interface {
	// SEARCH USER PADA TABLE vicore_absensi.user
	SearchUserByNikRepository(nik string) (res user.UserModel, err error)
	SearchUserKemployRepository(nik string) (res user.KemployModel, err error)
	AbsensiKeluarRepository(userID string, jamKeluar string, tanggal string) (res user.AbsesiModel, err error)
	SearchUserByIDRepository(userID string) (res user.UserModel, err error)
	OTPVerifyRepository(kodeOTP string, idOTP string) (res user.OTPUser, err error)
	UpdateKodeLokasiKemployRepository(nik string, kodeLokasi string) (res user.KemployModel, err error)
	TakeAbsensiUserRepository(userID string, tanggal string) (res user.AbsesiModel, err error)

	// SearhUserByNIKRepository(nik string) (res user.UserModel, err error)
	GetAbsensiByDateRepository(tanggal string, userID string) (res user.AbsesiModel, err error)
	InserAbsensiMasukRepository(userID string, jamMasuk string, tanggal string) (res user.AbsesiModel, err error)
	// // Search user hrd pada kemploy
	SaveOPTRepository(email string, kodeOPT string, nikUser string) (opt user.OTPUser, err error)
	FindOTPByIDRepository(idOTP string) (res user.OTPUser, err error)
	InsertDataUserRepository(data user.UserModel) (res user.UserModel, err error)

	GetByIDRepository(userID string) (user user.ApiUser, err error)
	GetUserByIDRepository(userID string) (res user.Users, err error)
	UpdatePasswordUserRepository(newPassword string, userDetail user.Users) (err error)
	SendOtpToEmailRepository(strNIK string, strEmail string) (res user.KodeOtp, err error)
	UpdatePasswordUserByNIKRepository(newPassword string, nik string) (err error)
	RiwayatAbsenWithLimitRepository(userID string) (res []user.Absensi, err error)

	SaveDeviceUserRepository(req dto.RequesLoginWithDevices, idUser string) (res user.ProfilePasien, err error)
	UpdateAlamatSelectedUserRepository(idAlamat int, idUser string) (res user.AlamatUser, err error)

	// UPDATE DATA USER KARYAWAN & PASIEN
	UpdateKaryawanByNikRepository(strNIK string, req dto.RequestUpdateProfil) (res user.Kemploye, err error)
	UpdatePasienByNikRepository(strNIK string, req dto.RequestUpdateProfil) (res user.Pasien, err error)

	IntansiUserRepository() (res user.InstansiModel, err error)
	GetShiftRepository(userID string) (res user.ShiftModel, err error)
	GetShiftByNIKRepository(nikStr string) (res user.ShiftModel, err error)
	InsertAbsenMasukRepository(userID string, req dto.RequestAbsenMasuk) (res user.Absensi, err error)

	GetAbsenByDateRepository(date string) (res user.Absensi, err error)
	CheckAbsenKeluarRepository(userID string, req dto.RequestAbsenKeluar) (res user.Absensi, err error)
	InsertAbsenKeluarRespository(userID string, req dto.RequestAbsenKeluar) (res user.Absensi, err error)
	RiwayatAbsenRepository(userID string, req dto.RequestHistoryAbsensi) (res []user.Absensi, err error)
	TakeAbsensiRepository(userID string, date string) (res user.Absensi, err error)
	GetDebiturRepository() (req []user.DebiturModel, err error)

	CariUserByNIKRepository(nikUser string) (res user.Users, err error)
	CariKaryawanByNIKRepository(nikStr string) (res user.Kemploye, err error)
	CariPasienByNIKRepository(nikStr string) (res user.Pasien, err error)
	SearchEmployeRepository(nikStr string) (res user.Kemploye, err error)
	SearchPasienRepository(nikStr string) (res user.ProfilePasien, err error)

	// GER
	RiwayatAbsenRepositoryV2(userID string, req dto.RequestHistoryAbsensiV2) (res []user.Absensi, err error)

	// REGISTRASI
	CreateOPTRepository(req dto.RequestRegiterUser, userStatus string) (res user.KodeOtp, err error)
	RegistrasiUserRepository(req dto.RequestCreateAccount) (res user.Users, err error)
	RegistrasiUserRepositoryV2(req dto.RequestCreateAccountV2) (res user.Users, err error)

	OTPVerifikasiRepository(req dto.RequestOTPVerifikasi) (res user.KodeOtp, err error)
	RegisterKaryawanRepository(req dto.RequestRegiterUser) (res user.Users, err error)
	RegisterPasienRepository(req dto.RequestRegiterUser, norm string) (res user.Users, err error)

	// CREATE AKUN
	UpdateAkunKaryawanRepository(req dto.RequestCreateAccount) (res user.Kemploye, err error)
	UpdateAkunKaryawanRepositoryV2(req dto.RequestCreateAccountV2) (res user.Kemploye, err error)
	UpdateAkunPasienRepositoryV2(req dto.RequestCreateAccountV2) (res user.ProfilePasien, err error)

	UpdateAkunPasienRepository(req dto.RequestCreateAccount) (res user.ProfilePasien, err error)
	UpdatePhotoKaryawanRepository(filePath string, user user.Users) (res user.Kemploye, err error)
	UpdatePhotoPasienRepository(filePath string, user user.Users) (res user.ProfilePasien, err error)
	AlamatUserRepository(nik string) (res []user.AlamatUser, err error)
	GetAlamatRepository(idAlamat int) (res user.AlamatUser, err error)
	SaveAlamatUserRepository(req dto.RequestAlamatUser, nikUser string) (err error)
	SaveAlamatUserRepositoryV2(req dto.RequestAlamatUserV2, nikUser string) (err error)
	DeleteAlamatUserRepository(req dto.RequestDeleteAlamat) (err error)
	DeleteAlamatUserRepositoryV2(req dto.RequestDeleteAlamatV2) (err error)

	// FIND USER
	FindKarywanByEmailRepository(email string) (isVailable bool)
	FindKarywanByNoHPRepository(noHP string) (isVailable bool)
	FindPasienByEmailRepository(email string) (isVailable bool)
	FindPasienByNoHPRepository(noHP string) (isVailable bool)

	// // === >
	// RiwayatAbsenRepositoryFiber(userID string, req dto.RequestHistoryAbsensiV2) (res []user.Absensi, err error)
	CreateOPTRepositoryV2(req dto.RequestRegiterUserV2, userStatus string) (res user.KodeOtp, err error)
	RegisterKaryawanRepositoryV2(req dto.RequestRegiterUserV2) (res user.Users, err error)
	RegisterPasienRepositoryV2(req dto.RequestRegiterUserV2, norm string) (res user.Users, err error)
}

// Mapper
type IUserMapper interface {
	ToUserModel(data user.ApiUser) (value user.User)
	ToSendOTP(data user.KodeOtp, userStatus string, email string, noHP string) (value dto.UserOTPStatus)
	ToTokenUserResponse(data user.OTPUser, token string, refreshToken string) (value dto.TokenUserResponse)
	ToTokenResponse(token string, refreshToken string) (value dto.TokenResponse)
	ToAbsensiResponseMapper(data user.AbsesiModel) (value dto.UserAbsensiResponse)
}
