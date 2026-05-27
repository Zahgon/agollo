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

package sign

import (
	"crypto/sha1"
	"hash"
)

const (
	httpHeaderAuthorization = "Authorization"
	httpHeaderTimestamp     = "Timestamp"

	authorizationFormat = "Apollo %s:%s"

	delimiter = "\n"
	question  = "?"
)

var (
	h = sha1.New
)

// SetHash set hash function
func SetHash(f func() hash.Hash) func() hash.Hash { _ = "STUB: not implemented"; return nil }

// AuthSignature apollo 授权
type AuthSignature struct {
}

// HTTPHeaders HTTPHeaders
func (t *AuthSignature) HTTPHeaders(url string, appID string, secret string) map[string][]string {
	_ = "STUB: not implemented"
	return nil
}

func signString(stringToSign string, accessKeySecret string) string {
	_ = "STUB: not implemented"
	return ""
}

func url2PathWithQuery(rawURL string) string { _ = "STUB: not implemented"; return "" }
