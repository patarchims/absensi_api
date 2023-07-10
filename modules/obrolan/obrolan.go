package obrolan

type (
	PesanObrolan struct {
		Kepada    string `json:"kepada"`
		Dari      string `json:"dari"`
		Pesan     string `json:"pesan"`
		TimeEpoch int    `json:"time_epoch"`
	}

	Inbox struct {
		ID            int    `json:"ID"`
		Judul         string `json:"judul"`
		Image         string `json:"image"`
		Isi           string `json:"isi"`
		Kepada        string `json:"kepada"`
		TimeEpoch     int    `json:"timeEpoch"`
		InboxReadBy   []InboxReadBy
		InboxDeleteBy []InboxDeleteBy
	}

	InboxReadBy struct {
		InboxID int    `json:"idInbox"`
		Nik     string `json:"nik"`
	}

	InboxDeleteBy struct {
		InboxID int    `json:"idInbox"`
		Nik     string `json:"nik"`
	}
)

func (PesanObrolan) TableName() string {
	return "vicore_api.pesan_obrolan"
}
func (Inbox) TableName() string {
	return "vicore_api.inbox"
}
func (InboxReadBy) TableName() string {
	return "vicore_api.inbox_read_by"
}
func (InboxDeleteBy) TableName() string {
	return "vicore_api.inbox_delete_by"
}
