package request

type PageQuery struct {
	Page     int `form:"page" json:"page" binding:"required,min=1"`
	PageSize int `form:"pageSize" json:"pageSize" binding:"required,min=1,max=20"`
}
