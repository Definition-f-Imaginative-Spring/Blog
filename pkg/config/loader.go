package config

import (
	appErr "Blog/pkg/errors"
	"errors"

	"github.com/spf13/viper"
)

var globalConfig *Config

func Get() *Config {
	if globalConfig == nil {
		panic("配置未初始化，请先调用 Load() 加载配置")
	}
	return globalConfig
}
func Load(configPath string) (*Config, error) {
	v := viper.New()

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath("./configs")
		v.AddConfigPath(".")
	}

	// 读取配置文件
	if err := v.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError

		if errors.As(err, &configFileNotFoundError) {
			return nil, appErr.NewWithErr(appErr.CodeFileNotFound, "配置文件未找到", err)
		}
		return nil, appErr.NewWithErr(appErr.CodeInternalError, "读取配置文件失败", err)
	}

	config := &Config{}
	if err := v.Unmarshal(config); err != nil {
		return nil, appErr.NewWithErr(appErr.CodeParamFormatError, "解析配置文件失败", err)
	}
	globalConfig = config
	return config, nil
}
