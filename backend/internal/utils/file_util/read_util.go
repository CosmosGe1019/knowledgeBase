package file_util

import (
	"os"
	"path/filepath"
	"rustpbx-backend/internal/constant"
	"rustpbx-backend/pkg/log"
	"strings"

	"code.sajari.com/docconv/v2"
	"github.com/pkg/errors"
)

func FileToString(path string) (string, error) {
	fileType := filepath.Ext(path)
	for _, basicType := range constant.BasicFileTypes {
		if fileType == basicType {
			fileType = constant.BasicFileType
			break
		}
	}

	fileReader := map[string]func(string) (string, error){
		constant.BasicFileType: ReadText,
		".docx":                ReadDocx,
		".pdf":                 ReadPdf,
	}

	if reader, exists := fileReader[fileType]; exists {
		content, err := reader(path)
		if err != nil {
			log.Logger.Error("fileToString", log.Any("error", err))
			return "", err
		}
		return content, nil
	}

	log.Logger.Error("fileToString", log.String("error", "不支持的文件类型: "+fileType))
	return "", errors.New("不支持的文件类型: " + fileType)
}

func ReadText(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.Write(data)
	return sb.String(), nil
}

func ReadDocx(path string) (string, error) {
	data, err := docconv.ConvertPath(path)
	if err != nil {
		log.Logger.Error("ReadDocx", log.Any("error", err))
		return "", err
	}
	return data.Body, nil
}

func ReadPdf(path string) (string, error) {
	data, err := docconv.ConvertPath(path)
	if err != nil {
		log.Logger.Error("ReadDocx", log.Any("error", err))
		return "", err
	}
	return data.Body, nil
}
