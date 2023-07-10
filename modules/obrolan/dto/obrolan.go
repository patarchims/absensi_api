package dto

type (
	RequestObrolan struct {
		To   string `json:"to"  binding:"required"`
		From string `json:"from"  binding:"required"`
		Text string `json:"text"  binding:"required"`
	}

	RequestReadInbox struct {
		IDInbox int `json:"id_inbox"  binding:"required"`
	}

	Request struct {
		From    string `json:"from"  binding:"required"`
		To      string `json:"to"  binding:"required"`
		Message string `json:"message"  binding:"required"`
	}
)
