// package data_masking_util

// import (
// 	"encoding/json"
// 	"fmt"
// 	"reflect"
// 	"strings"
// )

// // 默认需要过滤的敏感字段
// var defaultSensitiveFields = map[string][]string{
// 	"Id":          {"id", "Id"},
// 	"CreatedAt":   {"created_at", "CreatedAt", "createdAt"},
// 	"UpdatedAt":   {"updated_at", "UpdatedAt", "updatedAt"},
// 	"DeletedAt":   {"deleted_at", "DeletedAt", "deletedAt"},
// 	"DbStatus":    {"db_status", "DbStatus"},
// 	"InternalRemark": {"internal_remark", "InternalRemark"},
// }

// // FilterSensitiveFields 过滤结构体中的敏感字段
// func FilterSensitiveFields(data interface{}) (interface{}, error) {
// 	if data == nil {
// 		return nil, nil
// 	}

// 	// 获取数据的反射值和类型
// 	value := reflect.ValueOf(data)
// 	// 处理指针类型
// 	if value.Kind() == reflect.Ptr {
// 		if value.IsNil() {
// 			return nil, nil
// 		}
// 		value = value.Elem()
// 	}

// 	// 根据不同类型进行处理
// 	switch value.Kind() {
// 	case reflect.Struct:
// 		return processStruct(value)
// 	case reflect.Slice, reflect.Array:
// 		return processSlice(value)
// 	case reflect.Map:
// 		return processMap(value)
// 	default:
// 		// 基本类型直接返回
// 		return data, nil
// 	}
// }

// // processStruct 处理结构体类型
// func processStruct(value reflect.Value) (interface{}, error) {
// 	result := make(map[string]interface{})
// 	typ := value.Type()

// 	for i := 0; i < value.NumField(); i++ {
// 		field := typ.Field(i)
// 		fieldValue := value.Field(i)

// 		// 检查是否为敏感字段
// 		if isSensitiveField(field.Name) {
// 			continue
// 		}

// 		// 获取JSON标签名
// 		jsonTag := field.Tag.Get("json")
// 		if jsonTag == "" {
// 			jsonTag = field.Name
// 		} else if idx := strings.Index(jsonTag, ","); idx != -1 {
// 			jsonTag = jsonTag[:idx]
// 		}

// 		// 递归处理嵌套结构
// 		processedValue, err := processField(fieldValue)
// 		if err != nil {
// 			return nil, err
// 		}

// 		result[jsonTag] = processedValue
// 	}

// 	return result, nil
// }

// // processSlice 处理切片和数组类型
// func processSlice(value reflect.Value) (interface{}, error) {
// 	result := make([]interface{}, value.Len())

// 	for i := 0; i < value.Len(); i++ {
// 		elem := value.Index(i)
// 		processedValue, err := processField(elem)
// 		if err != nil {
// 			return nil, err
// 		}
// 		result[i] = processedValue
// 	}

// 	return result, nil
// }

// // processMap 处理映射类型
// func processMap(value reflect.Value) (interface{}, error) {
// 	result := make(map[string]interface{})

// 	for _, key := range value.MapKeys() {
// 		keyStr := fmt.Sprintf("%v", key.Interface())
// 		// 检查键是否为敏感字段
// 		if isSensitiveField(keyStr) {
// 			continue
// 		}

// 		mapValue := value.MapIndex(key)
// 		processedValue, err := processField(mapValue)
// 		if err != nil {
// 			return nil, err
// 		}

// 		result[keyStr] = processedValue
// 	}

// 	return result, nil
// }

// // processField 处理单个字段值
// func processField(value reflect.Value) (interface{}, error) {
// 	// 处理指针类型
// 	if value.Kind() == reflect.Ptr {
// 		if value.IsNil() {
// 			return nil, nil
// 		}
// 		value = value.Elem()
// 	}

// 	// 根据不同类型进行递归处理
// 	switch value.Kind() {
// 	case reflect.Struct:
// 		return processStruct(value)
// 	case reflect.Slice, reflect.Array:
// 		return processSlice(value)
// 	case reflect.Map:
// 		return processMap(value)
// 	default:
// 		return value.Interface(), nil
// 	}
// }

// // isSensitiveField 检查字段是否为敏感字段
// func isSensitiveField(fieldName string) bool {
// 	for structField, jsonTags := range defaultSensitiveFields {
// 		if structField == fieldName {
// 			return true
// 		}
// 		// 检查JSON标签名
// 		for _, tag := range jsonTags {
// 			if strings.EqualFold(fieldName, tag) {
// 				return true
// 			}
// 		}
// 	}
// 	return false
// }

// // FilterJSON 过滤JSON数据中的敏感字段
// func FilterJSON(jsonData []byte) ([]byte, error) {
// 	var data interface{}
// 	if err := json.Unmarshal(jsonData, &data); err != nil {
// 		return nil, err
// 	}

// 	filteredData, err := FilterSensitiveFields(&data)
// 	filteredJSON, _ := json.Marshal(filteredData)
// 	fmt.Println(string(filteredJSON))
// 	if err != nil {
// 		return nil, err
// 	}

// 	return json.Marshal(filteredData)
// }package utils

package data_masking_util

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// 默认需要过滤的敏感字段（同时包含结构体字段名和JSON标签名）
var defaultSensitiveFields = map[string][]string{
	"Id":        {"id", "Id"},
	"CreatedAt": {"created_at", "CreatedAt", "createdAt"},
	"UpdatedAt": {"updated_at", "UpdatedAt", "updatedAt"},
	"DeletedAt": {"deleted_at", "DeletedAt", "deletedAt"},
}

// FilterSensitiveFields 过滤结构体中的敏感字段
func FilterSensitiveFields(data interface{}) (interface{}, error) {
	if data == nil {
		return nil, nil
	}

	// 获取数据的反射值和类型
	value := reflect.ValueOf(data)
	// 处理指针类型
	if value.Kind() == reflect.Ptr {
		if value.IsNil() {
			return nil, nil
		}
		value = value.Elem()
	}

	// 根据不同类型进行处理
	switch value.Kind() {
	case reflect.Struct:
		return processStruct(value)
	case reflect.Slice, reflect.Array:
		return processSlice(value)
	case reflect.Map:
		return processMap(value)
	default:
		// 基本类型直接返回
		return data, nil
	}
}

// processStruct 处理结构体类型
func processStruct(value reflect.Value) (interface{}, error) {
	result := make(map[string]interface{})
	typ := value.Type()

	for i := 0; i < value.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := value.Field(i)

		// 检查是否为敏感字段
		if isSensitiveField(field.Name) {
			continue
		}

		// 获取JSON标签名
		jsonTag := field.Tag.Get("json")
		if jsonTag == "" {
			jsonTag = field.Name
		} else if idx := strings.Index(jsonTag, ","); idx != -1 {
			jsonTag = jsonTag[:idx]
		}

		// 递归处理嵌套结构
		processedValue, err := processField(fieldValue)
		if err != nil {
			return nil, err
		}

		result[jsonTag] = processedValue
	}

	return result, nil
}

// processSlice 处理切片和数组类型
func processSlice(value reflect.Value) (interface{}, error) {
	result := make([]interface{}, value.Len())

	for i := 0; i < value.Len(); i++ {
		elem := value.Index(i)
		processedValue, err := processField(elem)
		if err != nil {
			return nil, err
		}
		result[i] = processedValue
	}

	return result, nil
}

// processMap 处理映射类型
func processMap(value reflect.Value) (interface{}, error) {
	result := make(map[string]interface{})

	for _, key := range value.MapKeys() {
		keyStr := fmt.Sprintf("%v", key.Interface())
		// 检查键是否为敏感字段
		if isSensitiveField(keyStr) {
			continue
		}

		mapValue := value.MapIndex(key)
		processedValue, err := processField(mapValue)
		if err != nil {
			return nil, err
		}

		result[keyStr] = processedValue
	}

	return result, nil
}

// processField 处理单个字段值
func processField(value reflect.Value) (interface{}, error) {
	// 处理指针类型
	if value.Kind() == reflect.Ptr {
		if value.IsNil() {
			return nil, nil
		}
		value = value.Elem()
	}

	// 根据不同类型进行递归处理
	switch value.Kind() {
	case reflect.Struct:
		return processStruct(value)
	case reflect.Slice, reflect.Array:
		return processSlice(value)
	case reflect.Map:
		return processMap(value)
	default:
		return value.Interface(), nil
	}
}

// isSensitiveField 检查字段是否为敏感字段
func isSensitiveField(fieldName string) bool {
	// 检查结构体字段名
	for structField, jsonTags := range defaultSensitiveFields {
		if structField == fieldName {
			return true
		}
		// 检查JSON标签名
		for _, tag := range jsonTags {
			if strings.EqualFold(fieldName, tag) {
				return true
			}
		}
	}
	return false
}

// FilterJSON 过滤JSON数据中的敏感字段
func FilterJSON(jsonData []byte) ([]byte, error) {
	var data interface{}
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return nil, err
	}

	// 使用与结构体相同的过滤逻辑处理解析后的JSON数据
	filteredData, err := filterJSONData(data)
	if err != nil {
		return nil, err
	}

	return json.Marshal(filteredData)
}

// filterJSONData 递归过滤JSON数据中的敏感字段
func filterJSONData(data interface{}) (interface{}, error) {
	if data == nil {
		return nil, nil
	}

	switch value := data.(type) {
	case map[string]interface{}:
		// 处理对象
		result := make(map[string]interface{})
		for key, val := range value {
			// 检查键是否为敏感字段
			if isSensitiveField(key) {
				continue
			}

			// 递归处理值
			processedVal, err := filterJSONData(val)
			if err != nil {
				return nil, err
			}

			result[key] = processedVal
		}
		return result, nil

	case []interface{}:
		// 处理数组
		result := make([]interface{}, len(value))
		for i, elem := range value {
			processedElem, err := filterJSONData(elem)
			if err != nil {
				return nil, err
			}
			result[i] = processedElem
		}
		return result, nil

	default:
		// 基本类型直接返回
		return data, nil
	}
}
