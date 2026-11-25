package main

import (
	"changeme/internal/types"
	"changeme/internal/utils"
)

type App struct{}

func (app *App) SaveConfigs(config types.ConfigData) utils.Result[bool] {
	result, err := types.SaveConfig(config)
	if err != nil {
		return utils.Error[bool](4001, "Failed to save configs, err: "+err.Error())
	}
	return utils.Success(result, "Configs saved successfully")
}

func (app *App) LoadConfigs() utils.Result[[]types.Config] {
	result, err := types.LoadConfig()
	if err != nil {
		return utils.Error[[]types.Config](4001, "Failed to load configs, err: "+err.Error())
	}
	return utils.Success(result, "Configs loaded successfully")

}
