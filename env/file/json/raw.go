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
	"github.com/apolloconfig/agollo/v5/env/file"
)

var (
	raw     file.FileHandler
	rawOnce sync.Once
)

// rawFileHandler 写入备份文件时，同时写入原始内容和namespace类型
type rawFileHandler struct {
	*FileHandler
}

func writeWithRaw(config *config.ApolloConfig, configDir string) error {
	_ = "STUB: not implemented"
	return nil
}

// WriteConfigFile write config to file
func (fileHandler *rawFileHandler) WriteConfigFile(config *config.ApolloConfig, configPath string) error {
	_ = "STUB: not implemented"
	return nil
}

// GetRawFileHandler 获取 rawFileHandler 实例
func GetRawFileHandler() file.FileHandler { _ = "STUB: not implemented"; return *new(file.FileHandler) }
