package types

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// ListenPort 监听端口类型
type ListenPort int

// Config 配置结构
type Config struct {
	ID            int    `json:"id"`
	Prefix        string `json:"prefix"`
	Port          int    `json:"port"`
	Target        string `json:"target,omitempty"`
	Strip         *bool  `json:"strip,omitempty"`
	Status        *bool  `json:"status,omitempty"`
	StatusMessage string `json:"statusMessage,omitempty"`
}

// ConfigData 配置数据结构
type ConfigData struct {
	ListenPort int      `json:"listenPort"`
	Configs    []Config `json:"configs"`
}

// 配置文件常量
const (
	CONFIG_URL            = "config.json"
	LOCAL_HOST            = "http://127.0.0.1"
	LOCAL_HOST_NOT_PREFIX = "127.0.0.1"
)

// SaveConfig 保存配置文件
func SaveConfig(configs ConfigData) (bool, error) {
	data, err := json.MarshalIndent(configs, "", "    ")
	for i := range configs.Configs {
		configs.Configs[i].StatusMessage = "unknown"
		configs.Configs[i].Status = nil
		if configs.Configs[i].Target != "" && configs.Configs[i].Port != 0 {
			return false, fmt.Errorf("配置错误: 监听端口和目标路径不能同时存在")
		}
	}
	if err != nil {
		return false, err
	}
	err = os.WriteFile(CONFIG_URL, data, 0644)
	if err != nil {
		return false, err
	}
	return true, nil
}

// LoadConfig 读取配置文件
func LoadConfig() (ConfigData, error) {
	file, err := os.ReadFile(CONFIG_URL)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ConfigData{}, nil
		}
		return ConfigData{}, err
	}
	var configData ConfigData
	err = json.Unmarshal(file, &configData)
	if err != nil {
		return ConfigData{}, err
	}
	for i := range configData.Configs {
		flag, message := validateMapping(configData.Configs[i])
		configData.Configs[i].Status = &flag
		configData.Configs[i].StatusMessage = message
	}
	return configData, nil
}

// validateMapping 检测映射端口状态
func validateMapping(config Config) (bool, string) {
	if config.Target != "" && !strings.HasPrefix(config.Target, "http") {
		if _, err := os.Stat(config.Target); err != nil {
			return false, "目标路径不存在"
		}
		return true, "正常"
	}

	url := LOCAL_HOST + ":" + strconv.Itoa(config.Port)
	if config.Target != "" {
		url = config.Target
	}
	response, err := (&http.Client{Timeout: 2 * time.Second}).Head(url)
	if err != nil {
		return false, "无服务"
	}
	defer response.Body.Close()
	return true, "正常"
}
