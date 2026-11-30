package main

import (
	"changeme/internal/types"
	"changeme/internal/utils"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type App struct{}

func init() {
	application.RegisterEvent[types.LogColumn]("log:updated")
}
func (app *App) SaveConfigs(config types.ConfigData) utils.Result[bool] {
	result, err := types.SaveConfig(config)
	if err != nil {
		return utils.Error[bool](4001, "Failed to save configs, err: "+err.Error())
	}
	return utils.Success(result, "Configs saved successfully")
}

func (app *App) LoadConfigs() utils.Result[types.ConfigData] {
	result, err := types.LoadConfig()
	if err != nil {
		return utils.Error[types.ConfigData](4001, "Failed to load configs, err: "+err.Error())
	}
	return utils.Success[types.ConfigData](result, "Configs loaded successfully")
}

func (app *App) Start(config types.ConfigData) utils.Result[types.Listen] {
	start := types.Start(config)
	if !start.ListenStatus {
		return utils.Error[types.Listen](4001, start.ListenMessage)
	}
	return utils.Success[types.Listen](start, "启动成功")
}

func (app *App) Close() utils.Result[types.Listen] {
	stop := types.Close()
	if stop.ListenStatus {
		return utils.Error[types.Listen](4001, stop.ListenMessage)
	}
	return utils.Success[types.Listen](stop, "已停止")
}

func (app *App) GetListenData() utils.Result[types.Listen] {
	return utils.Success[types.Listen](types.GetListenData(), "Get listen data successfully")
}

func (app *App) GetLogs() utils.Result[[]types.LogColumn] {
	return utils.Success[[]types.LogColumn](types.GetLogColumns(), "Get logs successfully")
}

func (app *App) GetDetailLog(id int) utils.Result[types.Log] {
	log, err := types.DetailInfo(id)
	if err != nil {
		return utils.Error[types.Log](4001, "Failed to get log, err: "+err.Error())
	}
	return utils.Success[types.Log](log, "Get log successfully")
}
