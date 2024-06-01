package accouting

type (
	KodeCabModel struct {
		Kode      string  `json:"kode"`
		Nama      string  `json:"nama"`
		Alamat    string  `json:"alamat"`
		Latitude  float64 `json:"lat"`
		Longitude float64 `json:"long"`
	}

	KapalKodeCab struct {
		Kocaba          string
		Kode            string
		Nama            string
		Alamat          string
		Telp            string
		Fax             string
		Email           string
		Web             string
		TglBerdiri      string
		KaParoki        string
		Rekan1          string
		Rekan2          string
		Rekan3          string
		Rekan4          string
		JumStasi        int
		JumKk           int
		JumUmat         int
		Laki            int
		Perempuan       int
		Bendahara       int
		Bendahara2      int
		HutJum          float64
		HutBay          float64
		HutSal          float64
		KodeDekanat     string
		Mutasi          string
		PphPotong       float64
		Kanwil          string
		Npwp            string
		Pemilik         string
		PemilikAlamat   string
		PemilikTelp     string
		PemilikEmail    string
		PemilikPimpinan string
		Pendiri         string
		Sejarah         string
		Visi            string
		Motto           string
		Longitude       float64
		Latitude        float64
	}
)

func (KodeCabModel) TableName() string {
	return "kapal_acct.kodecabb"
}

func (KapalKodeCab) TableName() string {
	return "kapal_acct.kodecabb"
}
