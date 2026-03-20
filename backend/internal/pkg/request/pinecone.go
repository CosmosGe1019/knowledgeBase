package request

type CreateNamespaceRequest struct {
	Name        string `json:"name" binding:"required"` // 命名空间名称，必填
	Description string `json:"description"`             // 命名空间描述，可选
}

type UpdateNamespaceRequest struct {
	UUID        string `json:"uuid" binding:"required"` // 命名空间 UUID，必填
	Description string `json:"description"`             // 命名空间描述，可选
}
