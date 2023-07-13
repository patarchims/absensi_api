package accouting

type (
	KodeCabModel struct {
		Kode   string  `json:"kode"`
		Nama   string  `json:"nama"`
		Alamat string  `json:"alamat"`
		Lat    float64 `json:"lat"`
		Long   float64 `json:"long"`
	}
)

func (KodeCabModel) TableName() string {
	return "vicore_act.kodecabb"
}
