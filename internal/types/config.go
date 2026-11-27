package types

import (
	"encoding/json"
	"net"
	"os"
	"strconv"
	"time"
)

type ListenPort int

type Config struct {
	ID            int    `json:"id"`
	Prefix        string `json:"prefix"`
	Port          int    `json:"port"`
	Target        string `json:"target,omitempty"`
	Strip         *bool  `json:"strip,omitempty"`
	Status        *bool  `json:"status,omitempty"`
	StatusMessage string `json:"statusMessage,omitempty"`
}

type ConfigData struct {
	ListenPort int      `json:"listenPort"`
	Configs    []Config `json:"configs"`
}

const (
	CONFIG_URL = "config.json"
	LOCAL_HOST = "127.0.0.1"
)

func SaveConfig(configs ConfigData) (bool, error) {
	data, err := json.MarshalIndent(configs, "", "    ")
	for i := range configs.Configs {
		configs.Configs[i].StatusMessage = "unknown"
		configs.Configs[i].Status = nil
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

func LoadConfig() (ConfigData, error) {
	file, err := os.ReadFile(CONFIG_URL)
	if err != nil {
		return ConfigData{}, err
	}
	var configData ConfigData
	err = json.Unmarshal(file, &configData)
	if err != nil {
		return ConfigData{}, err
	}
	for i := range configData.Configs {
		flag, message := validateMapping(configData.Configs[i].Port)
		configData.Configs[i].Status = &flag
		configData.Configs[i].StatusMessage = message
	}
	return configData, nil
}

// validateMapping 检测映射端口状态
func validateMapping(mapping int) (bool, string) {
	if mapping < 1 || mapping > 65535 {
		return false, "非法端口"
	}
	timeout, err := net.DialTimeout("tcp", LOCAL_HOST+":"+strconv.Itoa(mapping), 10*time.Second)
	if err != nil {
		return false, "无服务"
	}
	defer timeout.Close()

	return true, "正常"
}
