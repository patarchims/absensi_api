package dto

type (
	ResponseKodeCabb struct {
		Kode     string `json:"kode"`
		Nama     string `json:"nama"`
		Alamat   string `json:"alamat"`
		KaParoki string `json:"ka_paroki"`
		Telp     string `json:"telp"`
	}
)
