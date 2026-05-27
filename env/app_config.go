// Copyright 2025 Apollo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package env

import (
	"sync"

	"github.com/apolloconfig/agollo/v5/env/config"
)

const (
	appConfigFile     = "app.properties"
	appConfigFilePath = "AGOLLO_CONF"

	defaultCluster   = "default"
	defaultNamespace = "application"
)

var (
	executeConfigFileOnce sync.Once
	configFileExecutor    config.File
)

// InitFileConfig 使用文件初始化配置
func InitFileConfig() *config.AppConfig {
	_ = "STUB: not implemented"
	// default use application.properties
	return nil
}

// InitConfig 使用指定配置初始化配置
func InitConfig(loadAppConfig func() (*config.AppConfig, error)) (*config.AppConfig, error) {
	_ = "STUB: not implemented"
	//init config file
	return nil, nil
}

// set load app config's function
func getLoadAppConfig(loadAppConfig func() (*config.AppConfig, error)) (*config.AppConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetConfigFileExecutor 获取文件执行器
func GetConfigFileExecutor() config.File { _ = "STUB: not implemented"; return *new(config.File) }

// Unmarshal 反序列化
func Unmarshal(b []byte) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }
