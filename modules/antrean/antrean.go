package antrean

import "time"

type (
	TempObatResep struct {
		Signa    string `json:"signa"`
		Nomor    string `json:"nomor"`
		KdDokter string `json:"kdDokter"`
		KdBagian string `json:"kdBagian"`
		Tglinput string `json:"tglInput"`
		Id       string `json:"id"`
		Noreg    string `json:"noreg"`
		Kodeobat string `json:"kodeObat"`
		Namaobat string `json:"namaObat"`
		Satuan   string `json:"satuan"`
		Jumlah   string `json:"jumlah"`
		Dosis    string `json:"dosis"`
		Cara     string `json:"cara"`
		Racik    string `json:"racik"`
		Alergi   string `json:"alergi"`
	}

	BookKamar struct {
		Status       string `json:"no"`
		ProsesDttm   string `json:"prosesDttm"`
		ProsesByUser string `json:"prosesByUser"`
		InsertDttm   string `json:"insertDttm"`
		UserBy       string `json:"userBy"`
		KdBooking    string `json:"kdBooking"`
		Nik          string `json:"nik"`
		Nama         string `json:"nama"`
		Alamat       string `json:"alamat"`
		Nohp         string `json:"nohp"`
		Kamar        string `json:"kamar"`
	}

	AntreanResep struct {
		No             int       `json:"no"`
		KodeBookingRef string    `json:"kodeBookingRef"`
		Cdttm          time.Time `json:"cdttm"`
		JenisAtrean    string    `json:"jenisAntrean"`
		JenisPasien    string    `json:"jenisPasien"`
		Tanggal        time.Time `json:"tanggal"`
		Jam            string    `json:"jam"`
		TimeEslapsed   time.Time `json:"timeEslapsed"`
		NoAntrean      string    `json:"noAntrean"`
		KodeBooking    string    `json:"kodeBooking"`
		Racikan        string    `json:"racikan"`
		Dilayani       string    `json:"dilayani"`
		UpdDttm        time.Time `json:"updDttm"`
	}

	AntrianPasien struct {
		Tgllahir     string `json:"tglLahir"`
		NoAntrean    string `json:"noAntrean"`
		JenisKelamin string `json:"jenisKelamin"`
		Debitur      string `json:"debitur"`
		KodeDebitur  string `json:"kdDebitur"`
		Noreg        string `json:"noreg"`
		RegType      string `json:"regType"`
		Mrn          string `json:"mrn"`
		Status       string `json:"status"`
		Keterangan   string `json:"keterangan"`
		Proses       string `json:"proses"`
		NamaPasien   string `json:"namaPasien"`
		Bagian       string `json:"bagian"`
		Pelayanan    string `json:"pelayanan"`
		NamaDokter   string `json:"namaDokter"`
	}

	RiwayatPasien struct {
		Noreg         string `json:"noreg"`
		RegInsertDttm string `json:"dttm"`
		Dokter        string `json:"dokter"`
		Bagian        string `json:"bagian"`
		Umur          string `json:"umur"`
		Debitur       string `json:"debitur"`
		NoSep         string `json:"noSEP"`
	}

	DprofilePasien struct {
		ID           string `json:"id"`
		Nik          string `json:"nik"`
		Nokapst      string `json:"nokapst"`
		Nama         string `json:"nama"`
		Tempatlahir  string `json:"tempatlahir"`
		HAR          string `json:"har"`
		BUL          string `json:"bul"`
		TAH          string `json:"tah"`
		Jeniskelamin string `json:"jeniskelamin"`
		Status       string `json:"status"`
		Negara       string `json:"negara"`
		Propinsi     string `json:"provinsi"`
		Kabupaten    string `json:"kabupaten"`
		Kecamatan    string `json:"kecamatan"`
		Kelurahan    string `json:"kelurahan"`
		Rtrw         string `json:"rtrw"`
		Alamat       string `json:"alamat"`
		Alamat2      string `json:"alamat2"`
		Hp           string `json:"hp"`
		CPN          string `json:"cpn"`
		Agama        string `json:"agama"`
		Suku         string `json:"suku"`
		Pendidikan   string `json:"pendidikan"`
		Pekerjaan    string `json:"pekerjaan"`
		CpName       string `json:"cpName"`
		CpNumber     string `json:"cpNumber"`
		CpRelasi     string `json:"cpRelasi"`
		Tahun        int    `json:"tahun"`
		Bulan        int    `json:"bulan"`
		Hari         int    `json:"hari"`
	}
)

func (AntreanResep) TableName() string {
	return "vicore_posfar.antrean_resep"
}

func (BookKamar) TableName() string {
	return "vicore_tmp.book_kamar"
}

func (TempObatResep) TableName() string {
	return "vicore_tmp.tempobatresep"
}
