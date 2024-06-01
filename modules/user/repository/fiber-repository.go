package repository

import (
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func (ur *userRepository) RiwayatAbsenRepositoryFiber(userID string, req dto.RequestHistoryAbsensiV2) (res []user.Absensi, err error) {
	query := `SELECT * FROM absensi WHERE id_user =? AND YEAR(tanggal)=? AND MONTH(tanggal) =?`
	result := ur.DB.Raw(query, userID, req.Tahun, req.Bulan).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", result.Error)
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) RegisterKaryawanRepositoryV2(req dto.RequestRegiterUserV2) (res user.Users, err error) {
	data := user.Users{Status: "Karyawan", IsActive: "N", Nik: req.Nik}
	result := ur.DB.Create(&data)

	if result.RowsAffected > 0 {
		// JIKA DATA BERHASIL DISIMPAN, KIRIMKAN VERIFIKASI KE EMAIL USER
		return data, nil
	}

	return res, nil
}

func (ur *userRepository) RegisterPasienRepositoryV2(req dto.RequestRegiterUserV2, norm string) (res user.Users, err error) {
	data := user.Users{Status: "Pasien", IsActive: "N", Nik: res.Nik, Norm: norm}
	result := ur.DB.Create(&data)

	if result.RowsAffected > 0 {
		return data, nil
	}

	return res, nil
}

func (ur *userRepository) SaveAlamatUserRepositoryV2(req dto.RequestAlamatUserV2, nikUser string) (err error) {
	data := user.AlamatUser{UserNik: nikUser, Alamat: req.Alamat, Keterangan: req.Keterangan, Latt: req.Latt, Long: req.Long}
	result := ur.DB.Create(&data)

	if result.RowsAffected > 0 {
		return nil
	} else {
		return result.Error
	}
}

func (ur *userRepository) UpdateAkunKaryawanRepositoryV2(req dto.RequestCreateAccountV2) (res user.Kemploye, err error) {
	if len(req.Nohp) > 0 {
		query := "UPDATE vicore_hrd.kemployee SET hp=?  WHERE ktp=?"
		result := ur.DB.Raw(query, req.Nohp, req.Nik).Scan(&res)

		if result.Error != nil {
			return res, err
		}
	}

	if len(req.Email) > 0 {
		query := "UPDATE vicore_hrd.kemployee SET email=?  WHERE ktp=?"
		result := ur.DB.Raw(query, req.Email, req.Nik).Scan(&res)

		if result.Error != nil {
			return res, err
		}
	}

	return res, nil
}

func (ur *userRepository) UpdateAkunPasienRepositoryV2(req dto.RequestCreateAccountV2) (res user.ProfilePasien, err error) {
	if len(req.Nohp) > 0 {
		query := "UPDATE vicore_hrd.dprofilpasien SET hp=?  WHERE nik=?"
		result := ur.DB.Raw(query, req.Nohp, req.Nik).Scan(&res)

		if result.Error != nil {
			return res, err
		}
	}

	if len(req.Email) > 0 {
		query := "UPDATE vicore_hrd.dprofilpasien SET email=?  WHERE nik=?"
		result := ur.DB.Raw(query, req.Nohp, req.Nik).Scan(&res)

		if result.Error != nil {
			return res, err
		}
	}

	return res, nil
}

func (ur *userRepository) RiwayatAbsenRepositoryV2(userID string, req dto.RequestHistoryAbsensiV2) (res []user.Absensi, err error) {
	query := `SELECT * FROM absensi WHERE id_user =? AND YEAR(tanggal)=? AND MONTH(tanggal) =?`
	result := ur.DB.Raw(query, userID, req.Tahun, req.Bulan).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", result.Error)
		return res, errors.New(message)
	}

	return res, nil
}

func (ur *userRepository) DeleteAlamatUserRepositoryV2(req dto.RequestDeleteAlamatV2) (err error) {

	result := ur.DB.Where("id = ?", req.ID).Delete(&user.AlamatUser{})

	if result.RowsAffected > 0 {
		return nil
	} else {
		return result.Error
	}

}

func (ur *userRepository) RegistrasiUserRepositoryV2(req dto.RequestCreateAccountV2) (res user.Users, err error) {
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
