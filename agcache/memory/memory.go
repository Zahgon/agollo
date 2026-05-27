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

package memory

import (
	"sync"

	"github.com/apolloconfig/agollo/v5/agcache"
)

// DefaultCache 默认缓存
type DefaultCache struct {
	defaultCache sync.Map
	count        int64
}

// Set 获取缓存
func (d *DefaultCache) Set(key string, value interface{}, expireSeconds int) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// EntryCount 获取实体数量
func (d *DefaultCache) EntryCount() (entryCount int64) { _ = "STUB: not implemented"; return 0 }

// Get 获取缓存
func (d *DefaultCache) Get(key string) (value interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Range 遍历缓存
func (d *DefaultCache) Range(f func(key, value interface{}) bool) {
	_ = "STUB: not implemented"
	return

	// Del 删除缓存
}

func (d *DefaultCache) Del(key string) (affected bool) { _ = "STUB: not implemented"; return false }

// Clear 清除所有缓存
func (d *DefaultCache) Clear() { _ = "STUB: not implemented"; return }

// DefaultCacheFactory 构造默认缓存组件工厂类
type DefaultCacheFactory struct {
}

// Create 创建默认缓存组件
func (d *DefaultCacheFactory) Create() agcache.CacheInterface {
	_ = "STUB: not implemented"
	return *new(agcache.CacheInterface)
}
