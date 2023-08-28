package repository

import (
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"absensi_api/modules/user/entity"
	"absensi_api/pkg/helper"
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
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

func (ur *userRepository) GetByID(ctx context.Context, userID int) (user user.ApiUser, err error) {
	query := `SELECT a.*, b.nama_bagian, b.shift from vicore_api.user a INNER JOIN vicore_api.bagian b ON  b.idbagian = a.idbagian WHERE a.id_user=? LIMIT 1`
	result := ur.DB.WithContext(ctx).Raw(query, userID).Scan(&user)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return user, errors.New(message)
	}

	return user, nil
}

func (ur *userRepository) GetUserByID(ctx context.Context, userID int) (res user.Users, err error) {
	query := `SELECT * FROM vicore_api.user WHERE id_user=? LIMIT 1`
	result := ur.DB.WithContext(ctx).Raw(query, userID).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) GetByUser(ctx context.Context, userName string) (user user.ApiUser, err error) {
	query := `SELECT a.*, b.nama_bagian, b.shift from vicore_api.user a
	INNER JOIN vicore_api.bagian b ON  b.idbagian = a.idbagian WHERE a.username=? LIMIT 1`
	result := ur.DB.WithContext(ctx).Raw(query, userName).Scan(&user)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return user, errors.New(message)
	}

	return user, nil

}

// UPDATE DATA USER SEBAGAI PASIEN

func (ur *userRepository) IntansiUser(ctx context.Context) (res user.InstansiModel, err error) {
	query := `SELECT * from vicore_api.instansi LIMIT 1`
	result := ur.DB.WithContext(ctx).Raw(query).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) GetShift(ctx context.Context, userID int) (res user.ShiftModel, err error) {
	currentTime := time.Now()
	query := "SELECT `" + strconv.Itoa(currentTime.Day()) +
		"` AS Sift FROM vicore_api.roster_absensi a WHERE a.iduser=? AND a.bulan=? AND a.tahun=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, userID, currentTime.Month(), currentTime.Year()).Scan(&res)

	if result.Error != nil {
		log.Fatal(err.Error())
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}
func (ur *userRepository) GetShiftByNIK(ctx context.Context, nikStr string) (res user.ShiftModel, err error) {
	currentTime := time.Now()
	query := "SELECT `" + strconv.Itoa(currentTime.Day()) +
		"` AS Sift FROM vicore_api.roster_absensi a WHERE a.nik=? AND a.bulan=? AND a.tahun=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, nikStr, currentTime.Month(), currentTime.Year()).Scan(&res)

	if result.Error != nil {
		log.Fatal(err.Error())
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) CheckAbsenKeluar(ctx context.Context, userID int, req dto.RequestAbsenKeluar) (res user.Absensi, err error) {
	query := "SELECT * FROM vicore_api.absensi WHERE tanggal=?  AND id_user=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, req.Tanggal, userID).Scan(&res)

	if result.Error != nil {
		log.Fatal(err.Error())
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) GetAbsensiByDate(ctx context.Context, tanggal string, userID string) (res user.AbsesiModel, err error) {
	result := ur.DB.Where("tanggal = ? AND uid_user = ?", tanggal, userID).Find(&res)
	if result.Error != nil {
		return res, err
	}
	return res, nil
}

func (ur *userRepository) GetAbsenByDate(ctx context.Context, date string) (res user.Absensi, err error) {
	query := "SELECT * FROM vicore_api.absensi WHERE tanggal=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, date).Scan(&res)

	if result.Error != nil {
		log.Fatal(err.Error())
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) InsertAbsenMasuk(ctx context.Context, userID int, req dto.RequestAbsenMasuk) (res user.Absensi, err error) {
	absenMasuk := user.Absensi{IdUser: userID, JamMasuk: req.JamMasuk, Shift: req.Shift, Tanggal: req.Tanggal}
	result := ur.DB.Create(&absenMasuk)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak dapat disimpan", err.Error())
		return res, errors.New(message)
	}
	absen, _ := ur.TakeAbsensi(ctx, userID, req.Tanggal)
	return absen, nil

}

func (ur *userRepository) InserAbsensiMasuk(ctx context.Context, userID string, req dto.RequestAbsensiMasuk) (res user.AbsesiModel, err error) {
	absensiMasuk := user.AbsesiModel{UidAbsensi: uuid.NewString(), UidUser: userID, Tanggal: req.Tanggal, JamMasuk: req.JamMasuk}
	result := ur.DB.Create(&absensiMasuk).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak dapat disimpan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}

func (ur *userRepository) AbsensiKeluar(ctx context.Context, userID string, req dto.RequestAbsensiKeluar) (res user.AbsesiModel, err error) {
	result := ur.DB.Model(res).Where("tanggal = ? AND uid_user = ?", req.Tanggal, userID).Updates(user.AbsesiModel{JamKeluar: req.JamKeluar}).Find(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak dapat disimpan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) TakeAbsensiUser(ctx context.Context, userID string, tanggal string) (res user.AbsesiModel, err error) {
	result := ur.DB.Model(user.AbsesiModel{}).Where("tanggal = ? AND uid_user = ?", tanggal, userID).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak dapat disimpan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) TakeAbsensi(ctx context.Context, userID int, date string) (res user.Absensi, err error) {
	query := "SELECT * FROM vicore_api.absensi WHERE tanggal=? AND id_user=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, date, userID).Scan(&res)
	if result.Error != nil {
		log.Fatal(err.Error())
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}

func (ur *userRepository) InsertAbsenKeluar(ctx context.Context, userID int, req dto.RequestAbsenKeluar) (res user.Absensi, err error) {
	var ress = user.Absensi{}
	result := ur.DB.Model(&ress).Where("tanggal=?", req.Tanggal).Updates(user.Absensi{JamKeluar: req.JamKeluar})

	if result.Error != nil || result.RowsAffected == 0 {
		message := fmt.Sprintf("Error %s, absen keluar gagal disimpan", err.Error())
		return res, errors.New(message)
	}

	return ress, nil
}

func (ur *userRepository) RiwayatAbsen(ctx context.Context, userID int, req dto.RequestHistoryAbsensi) (res []user.Absensi, err error) {

	query := `SELECT * FROM absensi WHERE id_user =? AND YEAR(tanggal)=? AND MONTH(tanggal) =?`
	result := ur.DB.WithContext(ctx).Raw(query, userID, req.Tahun, req.Bulan).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) RiwayatAbsenWithLimit(ctx context.Context, userID int) (res []user.Absensi, err error) {
	t := time.Now()
	bulan := t.Month()
	tahun := t.Year()

	query := `SELECT * FROM vicore_api.absensi WHERE id_user=? AND YEAR(tanggal)=? AND MONTH(tanggal) =? ORDER BY id DESC LIMIT 6 `
	result := ur.DB.WithContext(ctx).Raw(query, userID, tahun, int(bulan)).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) GetDebitur(ctx context.Context) (res []user.DebiturModel, err error) {
	query := `SELECT * FROM vicore_lib.kdebitur`
	result := ur.DB.WithContext(ctx).Raw(query).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) CariPasienByNik(ctx context.Context, req dto.RequestCariPasien) (res user.ProfilePasien, err error) {
	query := "SELECT id, nik, nama, jeniskelamin, agama, hp FROM vicore_his.dprofilpasien WHERE nik=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, req.Nik).Scan(&res)

	if result.Error != nil {
		log.Fatal(err.Error())
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) InsertDataUser(ctx context.Context, data user.UserModel) (res user.UserModel, err error) {
	result := ur.DB.Create(&data).Scan(&data)

	if result.Error != nil {
		return data, err
	}

	return data, nil
}

func (ur *userRepository) OTPVerify(ctx context.Context, kodeOTP string, idOTP string) (res user.OTPUser, err error) {

	result := ur.DB.Where("uid_otp = ? AND kode_otp = ?", idOTP, kodeOTP).Find(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

func (ur *userRepository) FindOTPByID(ctx context.Context, idOTP string) (res user.OTPUser, err error) {
	result := ur.DB.Where("uid_otp = ?", idOTP).First(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

// KodeCabModel
func (ur *userRepository) UpdateKodeLokasiKemploy(ctx context.Context, nik string, kodeLokasi string) (res user.KemployModel, err error) {
	result := ur.DB.Model(&res).Where("ktp = ?", nik).Update("kode_lokasi", kodeLokasi).Preload("KantorCabangModel", "kode = ?", kodeLokasi).Find(&res)
	if result.Error != nil {
		return res, err
	}

	return res, err
}

func (ur *userRepository) SearchUserByNik(ctx context.Context, nik string) (res user.UserModel, err error) {
	result := ur.DB.Where("nik = ?", nik).First(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

func (ur *userRepository) SearchUserByID(c context.Context, userID string) (res user.UserModel, err error) {
	result := ur.DB.Where("uid_user = ?", userID).First(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

func (ur *userRepository) SaveOPT(ctx context.Context, email string, kodeOPT string, nikUser string) (opt user.OTPUser, err error) {
	data := user.OTPUser{KodeOtp: kodeOPT, Nik: nikUser, Email: email, UidOtp: uuid.NewString()}

	result := ur.DB.Create(&data)

	if result.Error != nil {
		return data, err
	}

	return data, nil
}

func (ur *userRepository) SearchUserKemploy(ctx context.Context, nik string) (res user.KemployModel, err error) {
	result := ur.DB.Where("ktp = ?", nik).Preload("KantorCabangModel").Find(&res)

	if result.Error != nil {
		return res, err
	}
	return res, err
}

func (ur *userRepository) SearhUserByNIK(ctx context.Context, nik string) (res user.UserModel, err error) {
	result := ur.DB.Where("nik = ?", nik).First(&res)

	if result.Error != nil {
		return res, err
	}
	return res, err
}

func (ur *userRepository) CariUserByNIK(ctx context.Context, nikUser string) (res user.Users, err error) {
	query := "SELECT * FROM vicore_api.user WHERE nik=? LIMIT 1"
	result := ur.DB.WithContext(ctx).Raw(query, nikUser).Scan(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

func (ur *userRepository) RegisterPasien(ctx context.Context, req dto.RequestRegiterUser, norm string) (res user.Users, err error) {
	data := user.Users{Status: "Pasien", IsActive: "N", Nik: res.Nik, Norm: norm}
	result := ur.DB.Create(&data)

	if result.RowsAffected > 0 {
		return data, nil
	}

	return res, nil
}

func (ur *userRepository) DeleteAlamatUser(ctx context.Context, req dto.RequestDeleteAlamat) (err error) {

	result := ur.DB.Where("id = ?", req.ID).Delete(&user.AlamatUser{})

	if result.RowsAffected > 0 {
		return nil
	} else {
		return result.Error
	}

}

func (ur *userRepository) SaveAlamatUser(ctx context.Context, req dto.RequestAlamatUser, nikUser string) (err error) {
	data := user.AlamatUser{UserNik: nikUser, Alamat: req.Alamat, Keterangan: req.Keterangan, Latt: req.Latt, Long: req.Long}
	result := ur.DB.Create(&data)

	if result.RowsAffected > 0 {
		return nil
	} else {
		return result.Error
	}

}

func (ur *userRepository) AlamatUser(ctx context.Context, nik string) (res []user.AlamatUser, err error) {
	result := ur.DB.Where("user_nik = ?", nik).Find(&res)
	if result.Error != nil {
		return res, result.Error
	}

	if result.RowsAffected > 0 {
		return res, nil
	}

	return res, nil

}

func (ur *userRepository) GetAlamat(ctx context.Context, idAlamat int) (res user.AlamatUser, err error) {
	result := ur.DB.Where("id = ?", idAlamat).Find(&res)
	if result.Error != nil {
		return res, result.Error
	}

	if result.RowsAffected > 0 {
		return res, nil
	}

	return res, nil

}

func (ur *userRepository) RegistrasiUser(ctx context.Context, req dto.RequestCreateAccount) (res user.Users, err error) {

	// DECRIPT PASSWORD USER
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.MinCost)
	if err != nil {
		return res, err
	}

	data := user.Users{Status: req.UserStatus, IsActive: "Y", Nik: req.Nik, Password: string(passwordHash)}
	result := ur.DB.Create(&data)

	if result.RowsAffected > 0 {
		// JIKA DATA BERHASIL DISIMPAN, KIRIMKAN VERIFIKASI KE EMAIL USER
		return data, nil
	}

	return res, nil
}

func (ur *userRepository) RegisterKaryawan(ctx context.Context, req dto.RequestRegiterUser) (res user.Users, err error) {
	data := user.Users{Status: "Karyawan", IsActive: "N", Nik: req.Nik}
	result := ur.DB.Create(&data)

	if result.RowsAffected > 0 {
		// JIKA DATA BERHASIL DISIMPAN, KIRIMKAN VERIFIKASI KE EMAIL USER
		return data, nil
	}

	return res, nil
}

func (ur *userRepository) SearchEmploye(ctx context.Context, nikStr string) (res user.Kemploye, err error) {
	query := "SELECT * FROM vicore_hrd.kemployee WHERE ktp =?"
	result := ur.DB.WithContext(ctx).Raw(query, nikStr).Scan(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

func (ur *userRepository) SearchPasien(ctx context.Context, nikStr string) (res user.ProfilePasien, err error) {
	query := "SELECT * FROM  vicore_his.dprofilpasien  WHERE nik = ?"
	result := ur.DB.WithContext(ctx).Raw(query, nikStr).Scan(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

func (ur *userRepository) CariKaryawanByNIK(ctx context.Context, nikStr string) (res user.Kemploye, err error) {
	query := "SELECT * FROM vicore_api.user as a LEFT JOIN vicore_hrd.kemployee  as b ON a.nik=b.ktp WHERE nik =?"
	result := ur.DB.WithContext(ctx).Raw(query, nikStr).Scan(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

func (ur *userRepository) CariPasienByNIK(ctx context.Context, nikStr string) (res user.Pasien, err error) {
	query := "SELECT * FROM vicore_api.user as a LEFT JOIN vicore_his.dprofilpasien  as b ON a.nik=b.nik WHERE a.nik = ?"
	result := ur.DB.WithContext(ctx).Raw(query, nikStr).Scan(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil
}

func (ur *userRepository) OTPVerifikasi(ctx context.Context, req dto.RequestOTPVerifikasi) (res user.KodeOtp, err error) {
	query := "SELECT * FROM vicore_api.kode_otp  WHERE nik = ? AND kode_otp=?"
	result := ur.DB.WithContext(ctx).Raw(query, req.Nik, req.KodeOTP).Scan(&res)

	if result.Error != nil {
		return res, err
	}

	return res, nil

}

func (ur *userRepository) UpdateAlamatSelectedUser(ctx context.Context, idAlamat int, idUser int) (res user.AlamatUser, err error) {
	query := "UPDATE vicore_api.user SET alamat=?  WHERE id_user=?"
	result := ur.DB.WithContext(ctx).Raw(query, idAlamat, idUser).Scan(&res)
	if result.Error != nil {
		fmt.Println(result.Error)
		return res, err
	}

	querys := "SELECT * FROM vicore_api.alamat WHERE id=?"
	results := ur.DB.WithContext(ctx).Raw(querys, idAlamat).Scan(&res)

	if results.Error != nil {
		fmt.Println(result.Error)
		return res, err
	} else {
		fmt.Println(result.Error)
		return res, nil
	}

}

func (ur *userRepository) UpdateAkunPasien(ctx context.Context, req dto.RequestCreateAccount) (res user.ProfilePasien, err error) {
	if len(req.Nohp) > 0 {
		query := "UPDATE vicore_hrd.dprofilpasien SET hp=?  WHERE nik=?"
		result := ur.DB.WithContext(ctx).Raw(query, req.Nohp, req.Nik).Scan(&res)

		if result.Error != nil {
			return res, err
		}
	}

	if len(req.Email) > 0 {
		query := "UPDATE vicore_hrd.dprofilpasien SET email=?  WHERE nik=?"
		result := ur.DB.WithContext(ctx).Raw(query, req.Nohp, req.Nik).Scan(&res)

		if result.Error != nil {
			return res, err
		}
	}

	return res, nil
}

func (ur *userRepository) UpdateAkunKaryawan(ctx context.Context, req dto.RequestCreateAccount) (res user.Kemploye, err error) {
	if len(req.Nohp) > 0 {
		query := "UPDATE vicore_hrd.kemployee SET hp=?  WHERE ktp=?"
		result := ur.DB.WithContext(ctx).Raw(query, req.Nohp, req.Nik).Scan(&res)

		if result.Error != nil {
			return res, err
		}
	}

	if len(req.Email) > 0 {
		query := "UPDATE vicore_hrd.kemployee SET email=?  WHERE ktp=?"
		result := ur.DB.WithContext(ctx).Raw(query, req.Email, req.Nik).Scan(&res)

		if result.Error != nil {
			return res, err
		}
	}

	return res, nil

}

func (ur *userRepository) UpdatePhotoKaryawan(ctx context.Context, filePath string, user user.Users) (res user.Kemploye, err error) {
	query := "UPDATE vicore_hrd.kemployee SET filephoto =? WHERE ktp=?"
	result := ur.DB.WithContext(ctx).Raw(query, filePath, user.Nik).Scan(&res)

	if result.Error != nil {
		return res, err
	}
	return res, nil
}

func (ur *userRepository) UpdatePasswordUserByNIK(ctx context.Context, newPassword string, nik string) (err error) {
	query := "UPDATE vicore_api.user SET password=? WHERE nik=?"
	result := ur.DB.WithContext(ctx).Raw(query, newPassword, nik)

	if result.Error != nil {
		return err
	}

	return nil
}
func (ur *userRepository) UpdatePasswordUser(ctx context.Context, newPassword string, userDetail user.Users) (err error) {
	query := "UPDATE vicore_api.user SET password=? WHERE nik=?"
	result := ur.DB.WithContext(ctx).Raw(query, newPassword, userDetail.Nik)

	if result.Error != nil {
		return err
	}

	return nil
}

func (ur *userRepository) UpdatePhotoPasien(ctx context.Context, filePath string, user user.Users) (res user.ProfilePasien, err error) {
	query := "UPDATE vicore_his.dprofilpasien SET link_foto =? WHERE nik=?"
	result := ur.DB.WithContext(ctx).Raw(query, filePath, user.Nik).Scan(&res)

	if result.Error != nil {
		return res, err
	}
	return res, nil
}

func (ur *userRepository) SaveDeviceUser(ctx context.Context, req dto.RequesLoginWithDevices, idUser int) (res user.ProfilePasien, err error) {
	query := "UPDATE vicore_api.user SET id_device=?, nama_device=?, token_device=? WHERE id_user=?"
	result := ur.DB.WithContext(ctx).Raw(query, req.IDDevice, req.NamaDevice, req.TokenDevice, idUser).Scan(&res)

	fmt.Println(result)

	if result.Error != nil {
		return res, err
	}
	return res, nil
}

func (ur *userRepository) SendOtpToEmail(ctx context.Context, strNIK string, strEmail string) (res user.KodeOtp, err error) {

	if len(strEmail) == 0 {
		return res, errors.New("email tidak valid, Tidak dapat mengirimkan kode OTP")
	}

	exp := time.Now().Add(time.Minute + 5).Unix()
	otpKode := strconv.Itoa(int(exp))
	otpStr := otpKode[6:10]
	data := user.KodeOtp{Nik: strNIK, KodeOtp: otpStr, Exp: int(exp), Ket: "LUPA PASSWORD"}

	helper.SendMail(strEmail, strEmail, otpStr)
	result := ur.DB.Create(&data)

	if result.RowsAffected > 0 {
		return data, nil
	}

	return data, nil

}

func (ur *userRepository) CreateOPT(ctx context.Context, req dto.RequestRegiterUser, userStatus string) (res user.KodeOtp, err error) {
	exp := time.Now().Add(time.Minute + 5).Unix()
	otpKode := strconv.Itoa(int(exp))
	otpStr := otpKode[6:10]
	data := user.KodeOtp{Nik: req.Nik, KodeOtp: otpStr, Exp: int(exp)}

	// JIKA EMAIL DAN NO HP TIDAK DI ISI
	if len(req.Email) == 0 && len(req.Nohp) == 0 {
		message := fmt.Sprintf("Error %s, Tidak dapat mengirimkan kode OTP", err.Error())
		return data, errors.New(message)
	}

	// SEBELUM MENGIRIM OTP, PASTIKAN NOMOR HP ATAU EMAIL UNIQ DI DATABASE

	// JIKA EMAIL DI ISI => KIRIM OPT KE EMAIL
	if len(req.Email) > 0 {
		helper.SendMail(req.Email, req.Email, otpStr)
		result := ur.DB.Create(&data)

		if result.RowsAffected > 0 {
			return data, nil
		}

	}

	// JIKA PHONE NUMBER  DI ISI => KIRIM OPT KE PHONE NUMBER
	if len(req.Nohp) > 0 {
		// SEND TO PHONE NUMBER
		// KIRIMKAN NOMOR OPT KE WHASTAPP
		helper.SendMessageWA(req.Nohp, otpStr)
		result := ur.DB.Create(&data)
		if result.RowsAffected > 0 {
			return data, nil
		}
	}

	return data, nil
}

// UPDATE DATA KARYAWAN
func (ur *userRepository) UpdateKaryawanByNik(ctx context.Context, strNIK string, req dto.RequestUpdateProfil) (res user.Kemploye, err error) {
	// LAKUKAN UPDATE KARYAWAN
	result := ur.DB.Model(user.Kemploye{}).Where("ktp=?", strNIK).Updates(user.Kemploye{
		Nama: req.Nama, Jeniskelamin: req.JenisKelamin, AlamatSekarang: req.Alamat, Tgllahir: req.TglLahir,
		Hp: req.Hp,
	})

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, data user gagal diubah", err.Error())
		return res, errors.New(message)
	} else {
		ur.DB.Where("ktp = ?", strNIK).First(&res)
		return res, nil
	}
}

// UPDATE DATA PASIEN BY NIK
func (ur *userRepository) UpdatePasienByNik(ctx context.Context, strNIK string, req dto.RequestUpdateProfil) (res user.Pasien, err error) {

	myDate, _ := time.Parse("2006-01-02", req.TglLahir)

	result := ur.DB.Model(user.Pasien{}).Where("nik=?", strNIK).Updates(user.Pasien{
		Nama: req.Nama, Jeniskelamin: req.JenisKelamin, Alamat: req.Alamat, Hp: req.Hp, Tgllahir: myDate, Propinsi: req.Prov, Kecamatan: req.Kec, Kelurahan: req.Kel, Rtrw: req.RtRw, Kabupaten: req.Kab,
	})

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, data user gagal diubah", err.Error())
		return res, errors.New(message)
	} else {
		ur.DB.Where("nik = ?", strNIK).First(&res)
		return res, nil
	}
}

// FIND DATA KARYAWAN BY EMAIL
func (ur *userRepository) FindKarywanByEmail(email string) (isVailable bool) {
	var user user.Kemploye
	result := ur.DB.Where("email = ?", email).Find(&user)
	if result.Error != nil {
		return false
	}

	if result.RowsAffected > 0 {
		return true
	}

	return false

}

func (ur *userRepository) FindKarywanByNoHP(noHP string) (isVailable bool) {
	var user user.Kemploye
	result := ur.DB.Where("hp = ?", noHP).Find(&user)
	if result.Error != nil {
		return false
	}

	if result.RowsAffected > 0 {
		return true
	}

	return false
}

func (ur *userRepository) FindPasienByEmail(email string) (isVailable bool) {
	var user user.Pasien
	result := ur.DB.Where("email = ?", email).Find(&user)
	if result.Error != nil {
		return false
	}

	if result.RowsAffected > 0 {
		return true
	}

	return false
}

func (ur *userRepository) FindPasienByNoHP(noHP string) (isVailable bool) {

	var user user.Pasien
	result := ur.DB.Where("hp = ?", noHP).Find(&user)
	if result.Error != nil {
		return false
	}

	if result.RowsAffected > 0 {
		return true
	}

	return false
}
