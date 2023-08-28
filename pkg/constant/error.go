package constant

import "errors"

var (
	DataKosong                  = errors.New("Data tidak boleh kosong")
	TokenKosong                 = errors.New("Token tidak boleh kosong")
	UserExpired                 = errors.New("User Expired")
	IsianTidakLengkap           = errors.New("Isian tidak lengkap")
	VerifikasiOtpGagal          = errors.New("Verifikasi OTP Gagal")
	PasswordLebih8Karakter      = errors.New("Password harus lebih dari 8 karakter")
	RegistrasiGagal             = errors.New("Registrasi gagal")
	GagalBuatAkun               = errors.New("Gagal buat akun")
	VerifikasiOTPGagal          = errors.New("Verifikasi kode OTP gagal")
	EmailTersebutSudahTerdaftar = errors.New("Email tersebut sudah terdaftar")
	NomorHPSudahTerdaftar       = errors.New("Nomor HP tersebut sudah terdaftar")
	SilahkanDatangKerumahSakit  = errors.New("Silahkan datang kerumah sakit untuk membuat nomor rekam medik")
	DataSudahTerdaftar          = errors.New("Data Anda sebelumnya sudah terdaftar sebagai pengguna Mobile RS Fatima Ketapang. Silahkan login")
)
