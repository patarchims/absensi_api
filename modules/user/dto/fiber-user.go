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

	RequestAbsensiKeluarV2 struct {
		JamKeluar string `json:"jam_keluar"  validate:"required" bson:"jam_keluar"`
		Tanggal   string `json:"tanggal"  validate:"required" bson:"tanggal"`
	}

	RequestHistoryAbsensiV2 struct {
		Bulan string `json:"bulan"  validate:"required" bson:"bulan"`
		Tahun string `json:"tahun"  validate:"required" bson:"tahun"`
	}

	ReqVerifyOTPV2 struct {
		KodeOTP string `json:"kode_otp"  validate:"required"`
	}

	ReqCreateAccountUserV2 struct {
		NewPassword     string `json:"new_password"  validate:"eqfield=ConfirmPassword,min=8"`
		ConfirmPassword string `json:"confirm_password"  validate:"required"`
		IdDevice        string `json:"id_device"  validate:"omitempty" bson:"id_device, omitempty"`
		NamaDevice      string `json:"nama_device"  validate:"omitempty" bson:"nama_device, omitempty"`
		TokenDevice     string `json:"token_device"  validate:"omitempty" bson:"token_device, omitempty"`
	}
)
