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

package serverlist

import (
	"sync"
	"time"

	"github.com/apolloconfig/agollo/v5/env/config"
	"github.com/apolloconfig/agollo/v5/protocol/http"
)

const (
	//refresh ip list
	refreshIPListInterval = 20 * time.Minute //20m
)

func init() {

}

// InitSyncServerIPList 初始化同步服务器信息列表
// Deprecated 该方式启动的SyncServerIPListComponent无法关闭，强烈建议使用NewSyncServerIPListComponent
func InitSyncServerIPList(appConfig func() config.AppConfig) { _ = "STUB: not implemented"; return }

func NewSyncServerIPListComponent(appConfig func() config.AppConfig) *SyncServerIPListComponent {
	_ = "STUB: not implemented"
	return nil
}

// SyncServerIPListComponent set timer for update ip list
// interval : 20m
type SyncServerIPListComponent struct {
	appConfig func() config.AppConfig
	stopCh    chan struct{}
	stopOnce  sync.Once
	stopMu    sync.Mutex
}

// Start 启动同步服务器列表
func (s *SyncServerIPListComponent) Start() { _ = "STUB: not implemented"; return }

func (s *SyncServerIPListComponent) Stop() { _ = "STUB: not implemented"; return }

func (s *SyncServerIPListComponent) ensureStopCh() chan struct{} {
	_ = "STUB: not implemented"
	return nil
}

// SyncServerIPList sync ip list from server
// then
// 1.update agcache
// 2.store in disk
func SyncServerIPList(appConfigFunc func() config.AppConfig) (map[string]*config.ServerInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// SyncServerIPListSuccessCallBack 同步服务器列表成功后的回调
func SyncServerIPListSuccessCallBack(responseBody []byte, callback http.CallBack) (o interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}
