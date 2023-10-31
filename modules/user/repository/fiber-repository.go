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
