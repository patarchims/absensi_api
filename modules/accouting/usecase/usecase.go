package usecase

import (
	"absensi_api/modules/accouting/entity"
)

type acctUseCase struct {
	acctRepository entity.AcctRepository
}

func NewAcctUseCase(ar entity.AcctRepository) entity.AcctUseCase {
	return &acctUseCase{
		acctRepository: ar,
	}
}
