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

package server

import (
	"sync"

	"github.com/apolloconfig/agollo/v5/env/config"
)

// ip -> server
var (
	ipMap      map[string]*Info
	serverLock sync.Mutex
	//next try connect period - 60 second
	nextTryConnectPeriod int64 = 30
)

func init() {
	ipMap = make(map[string]*Info)
}

type Info struct {
	//real servers ip
	serverMap       map[string]*config.ServerInfo
	nextTryConnTime int64
}

// GetServersLen 获取服务器数组
func GetServers(configIp string) map[string]*config.ServerInfo {
	_ = "STUB: not implemented"
	return nil
}

// GetServersLen 获取服务器数组长度
func GetServersLen(configIp string) int { _ = "STUB: not implemented"; return 0 }

func SetServers(configIp string, serverMap map[string]*config.ServerInfo) {
	_ = "STUB: not implemented"
	return
}

// SetDownNode 设置失效节点
func SetDownNode(configService string, serverHost string) { _ = "STUB: not implemented"; return }

// init server map

// if some node has down then select next node

// IsConnectDirectly is connect by ip directly
// false : yes
// true : no
func IsConnectDirectly(configIp string) bool { _ = "STUB: not implemented"; return false }

// SetNextTryConnTime if this connect is fail will set this time
func SetNextTryConnTime(configIp string, nextPeriod int64) { _ = "STUB: not implemented"; return }
