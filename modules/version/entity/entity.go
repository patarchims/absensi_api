package entity

import (
	"absensi_api/modules/version/dto"
	"context"
)

type VersionUseCase interface {
	GetVersion(ctx context.Context) (res dto.Version, err error)
}

// UserRepository
type VersionRepository interface {
	GetVersion(ctx context.Context) (res dto.Version, err error)
}
