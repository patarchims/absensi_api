package dto

type (
	RequestAbsensiMasukV2 struct {
		JamMasuk string `json:"jam_masuk"  validate:"required" bson:"jam_masuk"`
		Tanggal  string `json:"tanggal"  validate:"required" bson:"tanggal"`
	}

	// RequestLogin  With Devices
	RequestLoginWithDevicesV2 struct {
		Nik          string `json:"nik"  validate:"required" bson:"nik"`
		Password     string `json:"password"  validate:"required" bson:"password"`
		TokenDevices string `json:"token_device"  validate:"omitempty" bson:"token_device"`
	}

	RequesLoginWithDevicesV2 struct {
		Nik         string `json:"nik" binding:"required" bson:"nik"`
		Password    string `json:"password" binding:"required" bson:"password"`
		IDDevice    string `json:"iddevice" binding:"omitempty" bson:"iddevice"`
		NamaDevice  string `json:"namadevice" binding:"omitempty" bson:"namadevice"`
		TokenDevice string `json:"tokendevice" binding:"omitempty" bson:"tokendevice"`
	}
)
