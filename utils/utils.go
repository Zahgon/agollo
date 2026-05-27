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

package utils

import (
	"sync"
)

const (
	//Empty 空字符串
	Empty = ""
)

var (
	internalIPOnce sync.Once
	internalIP     = ""
)

// GetInternal 获取内部ip
func GetInternal() string { _ = "STUB: not implemented"; return "" }

// IsNotNil 判断是否nil
func IsNotNil(object interface{}) bool { _ = "STUB: not implemented"; return false }

// IsNilObject 判断是否空对象
func IsNilObject(object interface{}) bool { _ = "STUB: not implemented"; return false }
