package hrd

type (
	Kabupaten struct {
		IdKab   string
		IdProv  string
		Nama    string
		IdJenis string
	}

	Kecamatan struct {
		IdKec string
		IdKab string
		Nama  string
	}

	Kelurahan struct {
		IdKel   string
		IdKec   string
		Nama    string
		IdJenis string
	}

	Kemploye struct {
		KodeWilayahSak    string
		KodeUnitKerja     string
		KodeJabatan       string
		Ktp               string
		Noka              string
		UrlPhoto          string
		Nomor             string
		Bagian            string
		Tlgmasuk          string
		Tglkontrak        string
		Keterangan        string
		Idk               string
		Nama              string
		JenisKelamin      string
		Tgllahir          string
		Tempatlahir       string
		Agama             string
		Alamat            string
		AlamatSekarang    string
		Pendidikan        string
		Jurusan           string
		Thnlulus          string
		Noijazah          string
		Verifikasi        string
		Status            string
		Anak              string
		Hp                string
		Email             string
		Posisi            string
		Kodepos           string
		Univ              string
		Kota              string
		Negara            string
		Provinsi          string
		Kabupaten         string
		Kecamatan         string
		Kelurahan         string
		RtRw              string
		Bank              string
		Account           string
		Cabang            string
		Peringatan        int
		Teguran           int
		BatasPensiunTahun int
		UmurKontrak       string
		Berkala           string
		KodeLokasi        string
	}
)
