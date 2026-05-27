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

package json

import (
	"sync"

	"github.com/apolloconfig/agollo/v5/env/config"
	jsonConfig "github.com/apolloconfig/agollo/v5/env/config/json"
)

// Suffix 默认文件保存类型
const Suffix = ".json"

var (
	//jsonFileConfig 处理文件的json格式存取
	jsonFileConfig = &jsonConfig.ConfigFile{}
	//configFileMap 存取namespace文件地址
	configFileMap = make(map[string]string, 1)
	//configFileMapLock configFileMap的读取锁
	configFileMapLock sync.Mutex

	//configFileDirMap 存取 configFileDir 文件所在地址，用于判断是否已经存在目录
	configFileDirMap = make(map[string]bool, 1)
	//configFileDirMapLock configFileDirMap的读取锁
	configFileDirMapLock sync.Mutex
)

// FileHandler 默认备份文件读写
type FileHandler struct {
}

// WriteConfigFile write config to file
func (fileHandler *FileHandler) createDir(configPath string) error {
	_ = "STUB: not implemented"
	return nil
}

// WriteConfigFile write config to file
func (fileHandler *FileHandler) WriteConfigFile(config *config.ApolloConfig, configPath string) error {
	_ = "STUB: not implemented"
	return nil
}

// GetConfigFile get real config file
func (fileHandler *FileHandler) GetConfigFile(configDir string, appID string, namespace string) string {
	_ = "STUB: not implemented"
	return ""
}

// LoadConfigFile load config from file
func (fileHandler *FileHandler) LoadConfigFile(configDir string, appID string, namespace string) (*config.ApolloConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
