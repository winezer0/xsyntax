package syntax

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

// GenerateCacheFileName 生成缓存文件名
func GenerateCacheFileName(projectName, projectPath string) string {
	h := md5.New()
	io.WriteString(h, projectName)
	io.WriteString(h, projectPath)
	hash := fmt.Sprintf("%x", h.Sum(nil))
	// 缓存文件名为 .xsyntax_<hash>.cache
	return fmt.Sprintf(".xsyntax_%s.cache", hash)
}

// LoadCacheFromDisk 从磁盘加载缓存
func LoadCacheFromDisk(cacheFile string) (map[string]*symodels.ParsedInfo, error) {
	if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
		return nil, nil // 缓存不存在
	}

	logging.Infof("Loading syntax cache from: %s", cacheFile)
	data, err := os.ReadFile(cacheFile)
	if err != nil {
		return nil, err
	}

	var parsedInfos map[string]*symodels.ParsedInfo
	if err := json.Unmarshal(data, &parsedInfos); err != nil {
		logging.Warnf("Failed to unmarshal cache: %v", err)
		return nil, err
	}

	return parsedInfos, nil
}

// SaveCacheToDisk 保存缓存到磁盘
func SaveCacheToDisk(cacheFile string, parsedInfos map[string]*symodels.ParsedInfo) error {
	logging.Infof("Saving syntax cache to: %s", cacheFile)
	data, err := json.Marshal(parsedInfos)
	if err != nil {
		return err
	}

	return os.WriteFile(cacheFile, data, 0644)
}
