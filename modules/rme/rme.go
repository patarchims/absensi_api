package rme

import "time"

type (
	DCPPT struct {
		TglMasuk     time.Time `json:"tglMasuk"`
		TglKeluar    time.Time `json:"tglKeluar"`
		JamCheckOut  time.Time `json:"jamCheckOut"`
		Noreg        string    `json:"noReg"`
		KdDokter     string    `json:"kdDokter"`
		Resep        string    `json:"resep"`
		PrimaryIcd   string    `json:"primaryICD"`
		SecondaryIcd string    `json:"secondaryICD"`
		Prosedur     string    `json:"prosedur"`
	}

	DCCPTSoapPasien struct {
		TglMasuk       time.Time `json:"tglMasuk"`
		TglKeluar      time.Time `json:"TglKeluar"`
		JamCheckOut    time.Time `json:"jamCheckOut"`
		KdBagian       string    `json:"kdBagian"`
		Noreg          string    `json:"noReg"`
		KdPpa          string    `json:"kodePpa"`
		KdDpjp         string    `json:"KdDpjp"`
		Subjectif      string    `json:"subjectif"`
		Objectif       string    `json:"objectif"`
		Asesmen        string    `json:"Asesmen"`
		Plan           string    `json:"plan"`
		PpaPascaBedah  string    `json:"ppaPascaBedah"`
		IcdKerja       string    `json:"IcdKerja"`
		IcdDeferensial string    `json:"IcdDeferensial"`
		Icd9           string    `json:"Icd9"`
		Note           string    `json:"note"`
	}

	DResumeMedik struct {
		TglMasuk         time.Time `json:"tglMasuk"`
		TglKeluar        time.Time `json:"TglKeluar"`
		JamCheckOut      time.Time `json:"jamCheckOut"`
		Id               string    `json:"id"`
		Noreg            string    `json:"noreg"`
		KdDokter         string    `json:"kodeDokter"`
		Resep            string    `json:"resep"`
		PrimaryIcd       string    `json:"primaryID"`
		SecondarIcd      string    `json:"secondaryID"`
		Procedure        string    `json:"procedure"`
		Kasus            string    `json:"kasus"`
		KasusMeninggal   string    `json:"kasusMeninggal"`
		Triase           string    `json:"Triase"`
		JenisKasus       string    `json:"jenisKasus"`
		TindakLanjut     string    `json:"tindakLajut"`
		ResponIGD        string    `json:"responIGD"`
		TipeKunjungan    string    `json:"tipeKunjungan"`
		GolonganPenyakit string    `json:"golonganPenyakit"`
		Emergency        string    `json:"emergency"`
	}
)
