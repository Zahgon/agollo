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

package log

// Logger logger 对象
var Logger LoggerInterface

func init() {
	Logger = &DefaultLogger{}
}

// InitLogger 初始化logger对象
func InitLogger(ILogger LoggerInterface) {
	_ = "STUB: not implemented"

	// LoggerInterface 日志接口
	return
}

type LoggerInterface interface {
	Debugf(format string, params ...interface{})

	Infof(format string, params ...interface{})

	Warnf(format string, params ...interface{})

	Errorf(format string, params ...interface{})

	Debug(v ...interface{})

	Info(v ...interface{})

	Warn(v ...interface{})

	Error(v ...interface{})
}

// Debugf debug 格式化
func Debugf(format string, params ...interface{}) { _ = "STUB: not implemented"; return }

// Infof 打印info
func Infof(format string, params ...interface{}) { _ = "STUB: not implemented"; return }

// Warnf warn格式化
func Warnf(format string, params ...interface{}) { _ = "STUB: not implemented"; return }

// Errorf error格式化
func Errorf(format string, params ...interface{}) { _ = "STUB: not implemented"; return }

// Debug 打印debug
func Debug(v ...interface{}) {
	_ = "STUB: not implemented"

	// Info 打印Info
	return
}

func Info(v ...interface{}) {
	_ = "STUB: not implemented"

	// Warn 打印Warn
	return
}

func Warn(v ...interface{}) {
	_ = "STUB: not implemented"

	// Error 打印Error
	return
}

func Error(v ...interface{}) {
	_ = "STUB: not implemented"

	// DefaultLogger 默认日志实现
	return
}

type DefaultLogger struct {
}

// Debugf debug 格式化
func (d *DefaultLogger) Debugf(format string, params ...interface{}) {
	_ = "STUB: not implemented"

	// Infof 打印info
	return
}

func (d *DefaultLogger) Infof(format string, params ...interface{}) {
	_ = "STUB: not implemented"

	// Warnf warn格式化
	return
}

func (d *DefaultLogger) Warnf(format string, params ...interface{}) {
	_ = "STUB: not implemented"

	// Errorf error格式化
	return
}

func (d *DefaultLogger) Errorf(format string, params ...interface{}) {
	_ = "STUB: not implemented"

	// Debug 打印debug
	return
}

func (d *DefaultLogger) Debug(v ...interface{}) {
	_ = "STUB: not implemented"

	// Info 打印Info
	return
}

func (d *DefaultLogger) Info(v ...interface{}) {
	_ = "STUB: not implemented"

	// Warn 打印Warn
	return
}

func (d *DefaultLogger) Warn(v ...interface{}) {
	_ = "STUB: not implemented"

	// Error 打印Error
	return
}

func (d *DefaultLogger) Error(v ...interface{}) { _ = "STUB: not implemented"; return }
