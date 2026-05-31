package cmd

import "github.com/leandergangso/cadock/internal/config"

func loadConfigFile(global *globalFlags) (config.File, error) {
	return config.Load(global.ConfigPath)
}
