package types

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"syscall"
)

// Listen 监听结构体
type Listen struct {
	ListenPort    int    `json:"listenPort"`
	ListenStatus  bool   `json:"listenStatus"`
	ListenMessage string `json:"listenMessage"`
}

// 错误常量
const (
	PortInUse     syscall.Errno = 10048
	PortProtected syscall.Errno = 10013
	PortNotAvail  syscall.Errno = 10049
)

// 全局变量
var (
	ListenData *Listen
	ListenLn   net.Listener
)

// StartListen 启动监听
func StartListen(configs ConfigData) error {
	ListenData = &Listen{
		ListenPort:    configs.ListenPort,
		ListenStatus:  false,
		ListenMessage: "",
	}
	if configs.ListenPort < 1 || configs.ListenPort > 65535 {
		ListenData.ListenMessage = "监听端口无效"
		return errors.New("监听端口无效")
	}
	if len(configs.Configs) != 0 {
		for i := range configs.Configs {
			if configs.Configs[i].Port == 0 {
				continue
			}
			if configs.Configs[i].Port < 1 || configs.Configs[i].Port > 65535 {
				ListenData = &Listen{
					ListenPort:    configs.ListenPort,
					ListenStatus:  false,
					ListenMessage: "映射端口无效",
				}
				ListenData.ListenMessage = "映射端口无效"
				return errors.New("映射端口无效")
			}
			if configs.ListenPort == configs.Configs[i].Port {
				ListenData.ListenMessage = "监听端口与映射端口冲突"
				return errors.New("监听端口与映射端口冲突")
			}
		}
	}
	listen, err := net.Listen("tcp", net.JoinHostPort(LOCAL_HOST_NOT_PREFIX, strconv.Itoa(configs.ListenPort)))
	if err != nil {
		switch {
		case errors.Is(err, syscall.EADDRINUSE), errors.Is(err, PortInUse):
			ListenData.ListenMessage = "端口已被占用"
			return fmt.Errorf("端口 %d 已被占用", configs.ListenPort)
		case errors.Is(err, syscall.EACCES), errors.Is(err, PortProtected):
			ListenData.ListenMessage = "端口受系统保护"
			return fmt.Errorf("端口 %d 受系统保护", configs.ListenPort)
		case errors.Is(err, PortNotAvail):
			ListenData.ListenMessage = "端口绑定地址无效"
			return fmt.Errorf("端口 %d 绑定地址无效", configs.ListenPort)
		default:
			ListenData.ListenMessage = "未知错误"
			return fmt.Errorf("未知错误: %w", err)
		}
	}
	_, err = SaveConfig(configs)
	if err != nil {
		ListenData.ListenMessage = "配置保存失败"
		return fmt.Errorf("配置保存失败: %w", err)
	}
	ListenData.ListenStatus = true
	ListenData.ListenMessage = "运行中"
	ListenLn = listen
	rs, err := buildFromConfig(configs)
	if err != nil {
		ListenData.ListenMessage = "配置错误"
		return fmt.Errorf("配置错误: %w", err)
	}
	go http.Serve(ListenLn, rs)
	return nil
}

// Start 启动
func Start(configs ConfigData) Listen {
	_ = StartListen(configs)
	if ListenData == nil {
		return Listen{ListenPort: configs.ListenPort, ListenStatus: false, ListenMessage: "启动失败"}
	}
	return *ListenData
}

// Close 关闭
func Close() Listen {
	port := 0
	if ListenData != nil {
		port = ListenData.ListenPort
	}
	if ListenLn != nil {
		ListenLn.Close()
		ListenLn = nil
		ListenData = nil
		return Listen{ListenPort: port, ListenStatus: false, ListenMessage: "未启动"}
	}
	return Listen{ListenPort: port, ListenStatus: false, ListenMessage: "未启动"}
}

// GetListenData 获取监听数据

func GetListenData() Listen {
	if ListenData == nil {
		return Listen{ListenPort: 0, ListenStatus: false, ListenMessage: "未启动"}
	}
	return *ListenData
}
