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
	"github.com/apolloconfig/agollo/v5/agcache"
	"github.com/apolloconfig/agollo/v5/cluster"
	"github.com/apolloconfig/agollo/v5/component/log"
	"github.com/apolloconfig/agollo/v5/env/file"
	"github.com/apolloconfig/agollo/v5/protocol/auth"
)

// SetSignature 设置自定义 http 授权控件
func SetSignature(auth auth.HTTPAuth) { _ = "STUB: not implemented"; return }

// SetBackupFileHandler 设置自定义备份文件处理组件
func SetBackupFileHandler(file file.FileHandler) { _ = "STUB: not implemented"; return }

// SetLoadBalance 设置自定义负载均衡组件
func SetLoadBalance(loadBalance cluster.LoadBalance) { _ = "STUB: not implemented"; return }

// SetLogger 设置自定义logger组件
func SetLogger(loggerInterface log.LoggerInterface) { _ = "STUB: not implemented"; return }

// SetCache 设置自定义cache组件
func SetCache(cacheFactory agcache.CacheFactory) { _ = "STUB: not implemented"; return }
