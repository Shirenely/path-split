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
	Status        *bool  `json:"status,omitempty"`
	StatusMessage string `json:"statusMessage,omitempty"`
}

type ConfigData struct {
	ListenPort int      `json:"listenPort"`
	Configs    []Config `json:"configs"`
}

const (
	CONFIG_URL = "config.json"
	LOCAL_HOST = "http://127.0.0.1"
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

func LoadConfig() ([]Config, error) {
	file, err := os.ReadFile(CONFIG_URL)
	if err != nil {
		return nil, err
	}
	var configs []Config
	err = json.Unmarshal(file, &configs)
	if err != nil {
		return nil, err
	}
	for i := range configs {
		flag, message := validateMapping(configs[i].Port)
		configs[i].Status = &flag
		configs[i].StatusMessage = message
	}
	return configs, nil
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
