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
	"time"

	"github.com/apolloconfig/agollo/v5/env/config"
	"github.com/apolloconfig/agollo/v5/protocol/http"
)

const (
	//notify timeout
	notifyConnectTimeout = 10 * time.Minute //10m

	defaultContentKey = "content"
)

// CreateAsyncApolloConfig 创建异步 apollo 配置
func CreateAsyncApolloConfig() ApolloConfig { _ = "STUB: not implemented"; return *new(ApolloConfig) }

type asyncApolloConfig struct {
	AbsApolloConfig
}

func (*asyncApolloConfig) GetNotifyURLSuffix(notifications string, config config.AppConfig) string {
	_ = "STUB: not implemented"
	return ""
}

func (*asyncApolloConfig) GetSyncURI(config config.AppConfig, namespaceName string) string {
	_ = "STUB: not implemented"
	return ""
}

func (a *asyncApolloConfig) Sync(appConfigFunc func() config.AppConfig) []*config.ApolloConfig {
	_ = "STUB: not implemented"
	return nil
}

//只是拉去有变化的配置, 并更新拉取成功的namespace的notify ID

// Update notificationID if we got a successful response (including 304)

func (*asyncApolloConfig) CallBack(namespace string) http.CallBack {
	_ = "STUB: not implemented"
	return *new(http.CallBack)
}

func (a *asyncApolloConfig) notifyRemoteConfig(appConfigFunc func() config.AppConfig, namespace string) ([]*config.Notification, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func touchApolloConfigCache() error { _ = "STUB: not implemented"; return nil }

func toApolloConfig(resBody []byte) ([]*config.Notification, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func loadBackupConfig(namespace string, appConfig config.AppConfig) []*config.ApolloConfig {
	_ = "STUB: not implemented"
	return nil
}

func createApolloConfigWithJSON(b []byte, callback http.CallBack) (o interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}
