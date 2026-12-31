package notification

type ListRequest struct {
	IsRead *string `query:"is_read" json:"-"`
}

type ReadRequest struct {
	IsRead *bool `json:"is_read"`
}
