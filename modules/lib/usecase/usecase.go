package usecase

import "absensi_api/modules/lib/entity"

type libUseCase struct {
}

func NewLibUseCase(ur entity.LibRepository) entity.LibUseCase {
	return &libUseCase{}
}
