package mapper

import (
	"absensi_api/modules/accouting"
	"absensi_api/modules/accouting/dto"
	"absensi_api/modules/accouting/entity"
)

type AccountingMapperImpl struct{}

func NewAccountingMapperImple() entity.AccountingMapper {
	return &AccountingMapperImpl{}
}

func (ac *AccountingMapperImpl) ToMapperKodeCabb(data []accouting.KapalKodeCab) (res []dto.ResponseKodeCabb) {
	var acounting []dto.ResponseKodeCabb

	if len(data) == 0 {
		acounting = make([]dto.ResponseKodeCabb, 0)
	} else {

		for _, V := range data {
			acounting = append(acounting, dto.ResponseKodeCabb{
				Kode:     V.Kode,
				Nama:     V.Nama,
				Alamat:   V.Alamat,
				KaParoki: V.KaParoki,
				Telp:     V.Telp,
			})
		}

		return acounting

	}

	// ACCOUNTING
	return acounting
}
