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

package notify

import (
	"sync"
	"time"

	"github.com/apolloconfig/agollo/v5/env/config"
	"github.com/apolloconfig/agollo/v5/storage"
)

const (
	longPollInterval = 2 * time.Second //2s
)

// ConfigComponent 配置组件
type ConfigComponent struct {
	appConfigFunc func() config.AppConfig
	cache         *storage.Cache
	stopCh        chan struct{}
	stopOnce      sync.Once
	stopMu        sync.Mutex
}

func NewConfigComponent(appConfigFunc func() config.AppConfig, cache *storage.Cache) *ConfigComponent {
	_ = "STUB: not implemented"
	return nil
}

// Start 启动配置组件定时器
func (c *ConfigComponent) Start() { _ = "STUB: not implemented"; return }

//long poll for sync

// Stop 停止配置组件定时器
func (c *ConfigComponent) Stop() { _ = "STUB: not implemented"; return }

func (c *ConfigComponent) ensureStopCh() chan struct{} { _ = "STUB: not implemented"; return nil }
