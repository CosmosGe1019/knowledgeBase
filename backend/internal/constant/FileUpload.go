package constant

const (
	UploadPath    = "./static/user/upload"
	MaxUploadSize = 20 * 1024 * 1024 // 20MB
	BasicFileType = "basic"          // 基础文件类型
)

var BasicFileTypes = []string{".txt", ".json", ".csv", ".xml", ".md"}
var ExtendedFileTypes = []string{".docx", ".pdf"}
var ValidFileTypes = append(BasicFileTypes, ExtendedFileTypes...)
