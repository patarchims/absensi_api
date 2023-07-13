package repository

import (
	"absensi_api/modules/accouting"
	"absensi_api/modules/accouting/entity"
	"context"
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

func (ar *acctRepository) GetAllCabang(ctx context.Context) (res []accouting.KodeCabModel, err error) {

	var acct []accouting.KodeCabModel
	result := ar.DB.Find(&acct)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return acct, nil
}
