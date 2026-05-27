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

package storage

import (
	"errors"
)

const (
	fmtInvalidKey = "invalid key format for key %s"
)

var (
	//ErrNilListener 为没有找到listener的错误
	ErrNilListener = errors.New("nil listener")
)

// Event generated when any config changes
type Event struct {
	EventType ConfigChangeType
	Key       string
	Value     interface{}
}

// Listener All Listener should implement this Interface
type Listener interface {
	Event(event *Event)
}

// Dispatcher is the observer
type Dispatcher struct {
	listeners map[string][]Listener
}

// UseEventDispatch 用于开启事件分发功能
func UseEventDispatch() *Dispatcher { _ = "STUB: not implemented"; return nil }

// RegisterListener 是为某些key注释Listener的方法
func (d *Dispatcher) RegisterListener(listenerObject Listener, keys ...string) error {
	_ = "STUB: not implemented"
	return nil
}

// append new listener

func invalidKey(key string) bool { _ = "STUB: not implemented"; return false }

// UnRegisterListener 用于为某些key注释Listener
func (d *Dispatcher) UnRegisterListener(listenerObj Listener, keys ...string) error {
	_ = "STUB: not implemented"
	return nil
}

// remove listener

// assign latest listener list

// OnChange 实现Apollo的ChangeEvent处理
func (d *Dispatcher) OnChange(changeEvent *ChangeEvent) { _ = "STUB: not implemented"; return }

func (d *Dispatcher) OnNewestChange(event *FullChangeEvent) { _ = "STUB: not implemented"; return }

func (d *Dispatcher) dispatchEvent(eventKey string, event *ConfigChange) {
	_ = "STUB: not implemented"
	return
}

func convertToEvent(key string, event *ConfigChange) *Event { _ = "STUB: not implemented"; return nil }
