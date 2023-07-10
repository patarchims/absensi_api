package version

type VersionModel struct {
	AndroidVersion int `json:"android_version"`
	IosVersion     int `json:"ios_version"`
}

func (VersionModel) TableName() string {
	return "vicore_absensi.tb_version"
}
