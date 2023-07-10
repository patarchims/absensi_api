package pelayanan

import (
	"time"

	"github.com/leekchan/accounting"
)

type (
	DRekap struct {
		Id          string    `json:"id"`
		Pelayanan   string    `json:"pelayanan"`
		Tanggal     string    `json:"tanggal"`
		Noreg       string    `gorm:"primaryKey:Noreg json:noreg"`
		Noproses    string    `json:"noproses"`
		Jumlahakhir float64   `json:"jumlah"`
		Terbilang   string    `json:"terbilang"`
		Tanggungan  string    `json:"tanggungan"`
		Asal        string    `json:"asal"`
		Drekap1     []DRekap1 `gorm:"foreignKey:Noreg"`
	}

	DRekap1 struct {
		Noreg  string  `json:"noreg"`
		Item   string  `json:"item"`
		Jumlah float64 `json:"jumlah"`
		Rupiah float64 `json:"rupiah"`
		Total  float64 `json:"total"`
	}

	KPelayanan struct {
		KdBag      string `json:"kd_bagian"`
		Bagian     string `json:"bagian"`
		Pelayanan  string `json:"pelayanan"`
		MapingBpjs string `json:"maping_bpjs"`
	}

	DPenmlablain struct {
		Kodedr      string `json:"kode_dr"`
		Ket         string `json:"ket"`
		Keterangan  string `json:"keterangan"`
		Id          string `json:"id"`
		Noreg       string `json:"noreg"`
		Kodeperiksa string `json:"kodeperiksa"`
		Pemeriksaan string `json:"pemeriksaan"`
		Uraian      string `json:"uraian"`
		Hasil       string `json:"hasil"`
		Bagian      string `json:"bagian"`
	}

	DPenmlab struct {
		Noreg       string `json:"noreg"`
		Kelompok    string `json:"kelompok"`
		Pemeriksaan string `json:"pemeriksaan"`
		Normal      string `json:"normal"`
		Satuan      string `json:"satuan"`
		Hasil       string `json:"kel2"`
	}

	DRegister struct {
		Nama            string    `json:"nama"`
		Sep             string    `json:"sep"`
		Noreg           string    `json:"noreg"`
		TglKunjungan    time.Time `json:"tglKunjungan"`
		Id              string    `json:"id"`
		Umur            string    `json:"umur"`
		TipeKunjungan   string    `json:"tipeKunjungan"`
		StatusPelayanan string    `json:"statusPelayanan"`
		Kelas           string    `json:"kelas"`
		NamaDokter      string    `json:"namaDokter"`
		NamaPoli        string    `json:"namaPoli"`
		Pelayanan       string    `json:"pelayanan"`
		KodePoli        string    `json:"kodePoli"`
		KdDebitur       string    `json:"kodeDebitur"`
	}
)

func (KPelayanan) TableName() string {
	return "vicore_lib.kpelayanan"
}
func (DPenmlablain) TableName() string {
	return "vicore_lib.dpenmlablain"
}

func (DPenmlab) TableName() string {
	return "vicore_api.dpenmlab"
}

func (DRekap1) TableName() string {
	return "vicore_api.drekap1"
}

func (DRekap) TableName() string {
	return "vicore_api.drekap"
}

func (c DRekap1) GoalAmountFormatIDR() string {
	ac := accounting.Accounting{Symbol: "Rp", Precision: 2, Thousand: ".", Decimal: ","}
	return ac.FormatMoney(c.Rupiah)
}
