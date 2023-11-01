package repository

import (
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"errors"
	"fmt"
)

func (ur *userRepository) RiwayatAbsenRepositoryFiber(userID string, req dto.RequestHistoryAbsensiV2) (res []user.Absensi, err error) {
	query := `SELECT * FROM absensi WHERE id_user =? AND YEAR(tanggal)=? AND MONTH(tanggal) =?`
	result := ur.DB.Raw(query, userID, req.Tahun, req.Bulan).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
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
