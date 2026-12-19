// Copyright 2018 The Wire Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build wireinject
// +build wireinject

package main

import (
	"github.com/almondoo/wire"
)

// ポインタは提供されているが、値が必要
func injectServer() *Server {
	wire.Build(provideConfigPtr, provideServer)
	return nil
}

// 実装が 1 つ提供されているが、wire.Bind がない
func injectHandlerOneImpl() *Handler {
	wire.Build(providePgStore, provideHandler)
	return nil
}

// 実装が 2 つ提供されていて、wire.Bind がない
func injectHandlerTwoImpls() *Handler {
	wire.Build(providePgStore, provideMemStore, provideHandler)
	return nil
}

// 実装はあるが、どれも Store に依存している(勧めると循環する)
func injectCache() *Audit {
	wire.Build(provideCache, provideAudit)
	return nil
}

// 構造体プロバイダの値とポインタの両方が Store に依存している
func injectCacheStruct() *Cache {
	wire.Build(wire.Struct(new(Cache), "*"))
	return nil
}

// Store に依存する実装と、依存しない実装が混ざっている
func injectCacheWithPg() *Audit {
	wire.Build(providePgStore, provideCache, provideAudit)
	return nil
}

// 空のインターフェースが必要な場合
func injectAny() string {
	wire.Build(providePgStore, provideAny)
	return ""
}
