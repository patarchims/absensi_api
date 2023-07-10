package regional

type (
	Provinsi struct {
		IdProv string `json:"IDProv" bson:"IDProv"`
		Nama   string `json:"NamaProv" bson:"NamaProv"`
	}

	Kecamatan struct {
		IdKec string `json:"IDKec" bson:"IDKec"`
		IdKab string `json:"IDKab" bson:"IDKab"`
		Nama  string `json:"NamaKec" bson:"NamaKec"`
	}

	Kelurahan struct {
		IdKel string `json:"IDKel" bson:"IDKel"`
		IdKec string `json:"IDKec" bson:"IDKec"`
		Nama  string `json:"NamaKel" bson:"NamaKel"`
	}

	Kabupaten struct {
		IdKab  string `json:"IDKab" bson:"IDKab"`
		IdProv string `json:"IDProv" bson:"IDProv"`
		Nama   string `json:"NamaKab" bson:""`
	}

	ProvAndKab struct {
		Provinsi  string `json:"Provinsi" bson:"Provinsi"`
		Kabupaten string `json:"Kabupaten" bson:"Kabupaten"`
	}

	KecAndKab struct {
		Kecamatan string `json:"Kecamatan" bson:"Kecamatan"`
		Kabupaten string `json:"Kabupaten" bson:"Kabupaten"`
	}

	KeluarahanModel struct {
		Kelurahan string `json:"Kelurahan" bson:"Kelurahan"`
		Kecamatan string `json:"Kecamatan" bson:"Kecamatan"`
	}
)
