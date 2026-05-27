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

package remote

import (
	"github.com/apolloconfig/agollo/v5/env/config"
	"github.com/apolloconfig/agollo/v5/protocol/http"
)

// CreateSyncApolloConfig 创建同步获取 Apollo 配置
func CreateSyncApolloConfig() ApolloConfig { _ = "STUB: not implemented"; return *new(ApolloConfig) }

type syncApolloConfig struct {
	AbsApolloConfig
}

func (*syncApolloConfig) GetNotifyURLSuffix(notifications string, config config.AppConfig) string {
	_ = "STUB: not implemented"
	return ""
}

func (*syncApolloConfig) GetSyncURI(config config.AppConfig, namespaceName string) string {
	_ = "STUB: not implemented"
	return ""
}

func (*syncApolloConfig) CallBack(namespace string) http.CallBack {
	_ = "STUB: not implemented"
	return *new(http.CallBack)
}

func processJSONFiles(b []byte, callback http.CallBack) (o interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (a *syncApolloConfig) Sync(appConfigFunc func() config.AppConfig) []*config.ApolloConfig {
	_ = "STUB: not implemented"
	return nil
}
