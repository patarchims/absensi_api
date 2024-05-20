package repository

import (
	"absensi_api/modules/accouting"
	"absensi_api/modules/accouting/entity"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type acctRepository struct {
	DB *gorm.DB
}

func NewAcctRepository(db *gorm.DB) entity.AcctRepository {
	return &acctRepository{
		DB: db,
	}
}

func (ar *acctRepository) GetAllCabangRepository() (res []accouting.KodeCabModel, err error) {

	var acct []accouting.KodeCabModel
	result := ar.DB.Find(&acct)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", result.Error)
		return res, errors.New(message)
	}
	return acct, nil
}

// SELECT PAROKI
func (ar *acctRepository) GetAllKodeCabRepository() (res []accouting.KapalKodeCab, err error) {
	var act []accouting.KapalKodeCab

	err12 := ar.DB.Select("kode", "nama", "alamat", "ka_paroki", "telp").Order("kode asc").Find(&act).Error

	if err12 != nil {
		return res, err12
	}

	return act, nil

}
