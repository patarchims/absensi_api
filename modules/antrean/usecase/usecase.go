package usecase

import "absensi_api/modules/antrean/entity"

type antreanUseCase struct {
	// userRepository entity.UserRepository
}

func NewAntreanUseCase(ur entity.AntreanRepository) entity.AntreanUseCase {
	return &antreanUseCase{
		// userRepository: ur,
	}
}
