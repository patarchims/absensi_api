package entity

import (
	"absensi_api/modules/version"
	"absensi_api/modules/version/dto"
	"context"
)

type VersionUseCase interface {
	GetVersion(ctx context.Context) (res dto.Version, err error)
}

// Repository Version
type VersionRepository interface {
	GetVersionRepository() (res dto.Version, err error)
	VersionAppRespository() (res version.VersionModel, err error)
}
