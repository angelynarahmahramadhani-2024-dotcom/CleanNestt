package model

// WebResponse adalah format standar untuk seluruh respon JSON sukses maupun gagal.
type WebResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
	Errors  any    `json:"errors,omitempty"`
}

// Meta menyimpan metadata pagination.
type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// ListQuery menampung parameter pagination & filter.
type ListQuery struct {
	Page   int
	Limit  int
	Search string
	Sort   string
	Order  string
}

// ErrorResponse memuat struktur JSON error terstandar.
type ErrorResponse struct {
	Success bool              `json:"success"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}
