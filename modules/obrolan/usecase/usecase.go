package usecase

import "absensi_api/modules/obrolan/entity"

type obrolanUseCase struct {
	obrolanRepository entity.OborolanRepository
}

func NewObrolanUseCase(or entity.OborolanRepository) entity.OborolanUseCase {
	return &obrolanUseCase{
		obrolanRepository: or,
	}
}
