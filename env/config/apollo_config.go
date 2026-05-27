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

package config

import (
	"sync"
)

// CurrentApolloConfig 当前 apollo 返回的配置信息
type CurrentApolloConfig struct {
	l       sync.RWMutex
	configs map[string]*ApolloConnConfig
}

// CreateCurrentApolloConfig nolint
func CreateCurrentApolloConfig() *CurrentApolloConfig { _ = "STUB: not implemented"; return nil }

// SetCurrentApolloConfig 设置apollo配置
func (c *CurrentApolloConfig) Set(namespace string, connConfig *ApolloConnConfig) {
	_ = "STUB: not implemented"
	return
}

// GetCurrentApolloConfig 获取Apollo链接配置
func (c *CurrentApolloConfig) Get() map[string]*ApolloConnConfig {
	_ = "STUB: not implemented"
	return nil
}

// GetCurrentApolloConfigReleaseKey 获取release key
func (c *CurrentApolloConfig) GetReleaseKey(namespace string) string {
	_ = "STUB: not implemented"
	return ""
}

// ApolloConnConfig apollo链接配置
type ApolloConnConfig struct {
	AppID         string `json:"appId"`
	Cluster       string `json:"cluster"`
	NamespaceName string `json:"namespaceName"`
	ReleaseKey    string `json:"releaseKey"`
	sync.RWMutex
}

// ApolloConfig apollo配置
type ApolloConfig struct {
	ApolloConnConfig
	Configurations map[string]interface{} `json:"configurations"`
}

// Init 初始化
func (a *ApolloConfig) Init(appID string, cluster string, namespace string) {
	_ = "STUB: not implemented"
	return
}
