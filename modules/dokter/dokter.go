package dokter

type (
	KTaripDokterModel struct {
		Ktp            string `json:"ktp"`
		AlamatSekarang string `json:"alamat_sekarang"`
		Filephoto      string `json:"filephoto"`
		Nama           string `json:"nama_dokter"`
		Jeniskelamin   string `json:"jeniskelamin"`
		Usia           int    `json:"usia"`
		Agama          string `json:"agama"`
		Pendidikan     string `json:"pendidikan"`
		Statusdokter   string `json:"status_dokter"`
		Taripdokter    int    `json:"tarip_dokter"`
		Nm             string `json:"spesialisasi"`
		Gelar          string `json:"gelar"`
	}

	DokterModel struct {
		Photo        string `json:"photo"`
		Spesialisasi string `json:"spesialisasi"`
		Namadokter   string `json:"namadokter"`
		Alamat       string `json:"alamat"`
		Jeniskelamin string `json:"jeniskelamin"`
		Pendidikan   string `json:"pendidikan"`
		Statusdokter string `json:"statusdokter"`
	}

	Dokter struct {
		Iddokter string `json:"iddokter"`
		Nama     string `json:"nama"`
	}

	InformasiModel struct {
		Id     string `json:"id"`
		Gambar string `json:"gambar"`
		Judul  string `json:"judul"`
		Isi    string `json:"isi"`
	}

	BangsalModel struct {
		Kodebangsal string `json:"kodebangsal"`
		Namabangsal string `json:"namabangsal"`
		Jum         string `json:"jumlah"`
		Pasien      int    `json:"pasien"`
		Pros        string `json:"proses"`
		Tiga        string `json:"tiga"`
		Dua         string `json:"dua"`
		Satu        string `json:"satu"`
		Vip         string `json:"vip"`
		Vvip        string `json:"vvip"`
		Cad         string `json:"cad"`
		Jum2        string `json:"jumlah2"`
		Pasien2     string `json:"pasien2"`
		Pros2       string `json:"pros2"`
		Tersedia    string `json:"tersedia"`
	}
)

func (DokterModel) TableName() string {
	return "vicore_api.ktaripdokter"
}

func (InformasiModel) TableName() string {
	return "vicore_api.informasi"
}

func (BangsalModel) TableName() string {
	return "vicore_api.kbangsal"
}
