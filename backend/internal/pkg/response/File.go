package response

type FileResponse struct {
	UUID       string `json:"uuid"`
	Name       string `json:"name"`
	UpdateTime string `json:"update_time"`
	SliceCount int    `json:"slice_count"`
}
