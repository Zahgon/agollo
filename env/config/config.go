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

var (
	defaultNotificationID = int64(-1)
	Comma                 = ","
)

// File 读写配置文件
type File interface {
	Load(fileName string, unmarshal func([]byte) (interface{}, error)) (interface{}, error)

	Write(content interface{}, configPath string) error
}

// AppConfig 配置文件
type AppConfig struct {
	AppID             string `json:"appId"`
	Cluster           string `json:"cluster"`
	NamespaceName     string `json:"namespaceName"`
	IP                string `json:"ip"`
	IsBackupConfig    bool   `default:"true" json:"isBackupConfig"`
	BackupConfigPath  string `json:"backupConfigPath"`
	Secret            string `json:"secret"`
	Label             string `json:"label"`
	SyncServerTimeout int    `json:"syncServerTimeout"`
	// MustStart 可用于控制第一次同步必须成功
	MustStart               bool `default:"false"`
	notificationsMap        *notificationsMap
	currentConnApolloConfig *CurrentApolloConfig
}

// ServerInfo 服务器信息
type ServerInfo struct {
	AppName     string `json:"appName"`
	InstanceID  string `json:"instanceId"`
	HomepageURL string `json:"homepageUrl"`
	IsDown      bool   `json:"-"`
}

// GetIsBackupConfig whether backup config after fetch config from apollo
// false : no
// true : yes (default)
func (a *AppConfig) GetIsBackupConfig() bool { _ = "STUB: not implemented"; return false }

// GetBackupConfigPath GetBackupConfigPath
func (a *AppConfig) GetBackupConfigPath() string { _ = "STUB: not implemented"; return "" }

// GetHost GetHost
func (a *AppConfig) GetHost() string { _ = "STUB: not implemented"; return "" }

// Init 初始化notificationsMap
func (a *AppConfig) Init() { _ = "STUB: not implemented"; return }

// Notification 用于保存 apollo Notification 信息
type Notification struct {
	NamespaceName  string `json:"namespaceName"`
	NotificationID int64  `json:"notificationId"`
}

// InitAllNotifications 初始化notificationsMap
func (a *AppConfig) initAllNotifications(callback func(namespace string)) {
	_ = "STUB: not implemented"
	return
}

// SplitNamespaces 根据namespace字符串分割后，并执行callback函数
func SplitNamespaces(namespacesStr string, callback func(namespace string)) sync.Map {
	_ = "STUB: not implemented"
	return *new(sync.Map)
}

// GetNotificationsMap 获取notificationsMap
func (a *AppConfig) GetNotificationsMap() *notificationsMap { _ = "STUB: not implemented"; return nil }

// GetServicesConfigURL 获取服务器列表url
func (a *AppConfig) GetServicesConfigURL() string { _ = "STUB: not implemented"; return "" }

// SetCurrentApolloConfig nolint
func (a *AppConfig) SetCurrentApolloConfig(apolloConfig *ApolloConnConfig) {
	_ = "STUB: not implemented"
	return
}

// GetCurrentApolloConfig nolint
func (a *AppConfig) GetCurrentApolloConfig() *CurrentApolloConfig {
	_ = "STUB: not implemented"
	return nil
}

// map[string]int64
type notificationsMap struct {
	notifications sync.Map
}

func (n *notificationsMap) UpdateAllNotifications(remoteConfigs []*Notification) {
	_ = "STUB: not implemented"
	return
}

// UpdateNotify update namespace's notification ID
func (n *notificationsMap) UpdateNotify(namespaceName string, notificationID int64) {
	_ = "STUB: not implemented"
	return
}

func (n *notificationsMap) setNotify(namespaceName string, notificationID int64) {
	_ = "STUB: not implemented"
	return
}

func (n *notificationsMap) GetNotify(namespace string) int64 { _ = "STUB: not implemented"; return 0 }

func (n *notificationsMap) GetNotifyLen() int { _ = "STUB: not implemented"; return 0 }

func (n *notificationsMap) GetNotifications() sync.Map {
	_ = "STUB: not implemented"
	return *new(sync.Map)
}

func (n *notificationsMap) GetNotifies(namespace string) string {
	_ = "STUB: not implemented"
	return ""
}
