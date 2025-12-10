package utils

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadJSON 从文件加载JSON数据
func LoadJSON(filePath string, v interface{}) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read json file error: %v", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("parse json data error: %v", err)
	}

	return nil
}

// SaveJSON 保存JSON数据到文件
func SaveJSON(filePath string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("serialization of JSON data failed: %v", err)
	}
	if err := SaveToFile(filePath, data); err != nil {
		return fmt.Errorf("failed to save the JSON file: %v", err)
	}
	return nil
}
