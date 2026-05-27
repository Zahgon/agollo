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

package agollo

import (
	"container/list"

	"github.com/apolloconfig/agollo/v5/agcache"
	"github.com/apolloconfig/agollo/v5/agcache/memory"
	"github.com/apolloconfig/agollo/v5/cluster/roundrobin"
	"github.com/apolloconfig/agollo/v5/component"
	"github.com/apolloconfig/agollo/v5/component/remote"
	"github.com/apolloconfig/agollo/v5/constant"
	"github.com/apolloconfig/agollo/v5/env/config"
	jsonFile "github.com/apolloconfig/agollo/v5/env/file/json"
	"github.com/apolloconfig/agollo/v5/extension"
	"github.com/apolloconfig/agollo/v5/protocol/auth/sign"
	"github.com/apolloconfig/agollo/v5/storage"
	"github.com/apolloconfig/agollo/v5/utils/parse/normal"
	"github.com/apolloconfig/agollo/v5/utils/parse/properties"
	"github.com/apolloconfig/agollo/v5/utils/parse/yaml"
	"github.com/apolloconfig/agollo/v5/utils/parse/yml"
)

const separator = ","

func init() {
	extension.SetCacheFactory(&memory.DefaultCacheFactory{})
	extension.SetLoadBalance(&roundrobin.RoundRobin{})
	extension.SetFileHandler(&jsonFile.FileHandler{})
	extension.SetHTTPAuth(&sign.AuthSignature{})

	// file parser
	extension.AddFormatParser(constant.DEFAULT, &normal.Parser{})
	extension.AddFormatParser(constant.Properties, &properties.Parser{})
	extension.AddFormatParser(constant.YML, &yml.Parser{})
	extension.AddFormatParser(constant.YAML, &yaml.Parser{})
}

var syncApolloConfig = remote.CreateSyncApolloConfig()

// Client apollo 客户端接口
type Client interface {
	GetConfig(namespace string) *storage.Config
	GetConfigAndInit(namespace string) *storage.Config
	GetConfigCache(namespace string) agcache.CacheInterface
	GetDefaultConfigCache() agcache.CacheInterface
	GetApolloConfigCache() agcache.CacheInterface
	GetValue(key string) string
	GetStringValue(key string, defaultValue string) string
	GetIntValue(key string, defaultValue int) int
	GetFloatValue(key string, defaultValue float64) float64
	GetBoolValue(key string, defaultValue bool) bool
	GetStringSliceValue(key string, defaultValue []string) []string
	GetIntSliceValue(key string, defaultValue []int) []int
	AddChangeListener(listener storage.ChangeListener)
	RemoveChangeListener(listener storage.ChangeListener)
	GetChangeListeners() *list.List
	UseEventDispatch()
	Close()
}

// internalClient apollo 客户端实例
type internalClient struct {
	initAppConfigFunc func() (*config.AppConfig, error)
	appConfig         *config.AppConfig
	cache             *storage.Cache
	components        []component.Stoppable
}

func (c *internalClient) getAppConfig() config.AppConfig {
	_ = "STUB: not implemented"
	return *new(config.AppConfig)
}

func create() *internalClient { _ = "STUB: not implemented"; return nil }

// Start 根据默认文件启动
func Start() (Client, error) { _ = "STUB: not implemented"; return *new(Client), nil }

// StartWithConfig 根据配置启动
func StartWithConfig(loadAppConfig func() (*config.AppConfig, error)) (Client, error) {
	_ = "STUB: not implemented"
	// 有了配置之后才能进行初始化
	return *new(Client), nil
}

// start ipList component

//first sync

//start long poll sync config

// GetConfig 根据namespace获取apollo配置
func (c *internalClient) GetConfig(namespace string) *storage.Config {
	_ = "STUB: not implemented"
	return nil
}

// GetConfigAndInit 根据namespace获取apollo配置
func (c *internalClient) GetConfigAndInit(namespace string) *storage.Config {
	_ = "STUB: not implemented"
	return nil
}

//sync config

func (c *internalClient) SyncAndUpdate(namespace string, apolloConfig *config.ApolloConfig) {
	_ = "STUB: not implemented"
	// update appConfig only if namespace does not exist yet
	return
}

// update notification

// update cache

// GetConfigCache 根据namespace获取apollo配置的缓存
func (c *internalClient) GetConfigCache(namespace string) agcache.CacheInterface {
	_ = "STUB: not implemented"
	return *new(agcache.CacheInterface)
}

// GetDefaultConfigCache 获取默认缓存
func (c *internalClient) GetDefaultConfigCache() agcache.CacheInterface {
	_ = "STUB: not implemented"
	return *new(agcache.CacheInterface)
}

// GetApolloConfigCache 获取默认namespace的apollo配置
func (c *internalClient) GetApolloConfigCache() agcache.CacheInterface {
	_ = "STUB: not implemented"
	return *new(agcache.CacheInterface)
}

// GetValue 获取配置
func (c *internalClient) GetValue(key string) string { _ = "STUB: not implemented"; return "" }

// GetStringValue 获取string配置值
func (c *internalClient) GetStringValue(key string, defaultValue string) string {
	_ = "STUB: not implemented"
	return ""
}

// GetIntValue 获取int配置值
func (c *internalClient) GetIntValue(key string, defaultValue int) int {
	_ = "STUB: not implemented"
	return 0
}

// GetFloatValue 获取float配置值
func (c *internalClient) GetFloatValue(key string, defaultValue float64) float64 {
	_ = "STUB: not implemented"
	return 0
}

// GetBoolValue 获取bool 配置值
func (c *internalClient) GetBoolValue(key string, defaultValue bool) bool {
	_ = "STUB: not implemented"
	return false
}

// GetStringSliceValue 获取[]string 配置值
func (c *internalClient) GetStringSliceValue(key string, defaultValue []string) []string {
	_ = "STUB: not implemented"
	return nil
}

// GetIntSliceValue 获取[]int 配置值
func (c *internalClient) GetIntSliceValue(key string, defaultValue []int) []int {
	_ = "STUB: not implemented"
	return nil
}

func (c *internalClient) getConfigValue(key string) interface{} {
	_ = "STUB: not implemented"
	return nil
}

func (c *internalClient) appendComponent(comp component.Stoppable) {
	_ = "STUB: not implemented"
	return
}

// AddChangeListener 增加变更监控
func (c *internalClient) AddChangeListener(listener storage.ChangeListener) {
	_ = "STUB: not implemented"
	return
}

// RemoveChangeListener 增加变更监控
func (c *internalClient) RemoveChangeListener(listener storage.ChangeListener) {
	_ = "STUB: not implemented"
	return
}

// GetChangeListeners 获取配置修改监听器列表
func (c *internalClient) GetChangeListeners() *list.List { _ = "STUB: not implemented"; return nil }

// UseEventDispatch  添加为某些key分发event功能
func (c *internalClient) UseEventDispatch() { _ = "STUB: not implemented"; return }

// Close stop components
func (c *internalClient) Close() { _ = "STUB: not implemented"; return }
