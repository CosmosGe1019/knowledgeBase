package request

type AISettingCreateRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=20"`
	Desc        string `json:"desc" binding:"required,min=1,max=200"`
	Personality string `json:"personality" binding:"required,min=1,max=200"`
}

type AISettingUpdateRequest struct {
	ID          uint   `json:"id" binding:"required,min=1"`
	Name        string `json:"name" binding:"required,min=1,max=20"`
	Desc        string `json:"desc" binding:"required,min=1,max=200"`
	Personality string `json:"personality" binding:"required,min=1,max=200"`
}
