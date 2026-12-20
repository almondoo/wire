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
	"example.com/bar"
	"github.com/almondoo/wire"
)

// 生成コードから参照できないものを使う場合は、どれもエラーになる

func injectNested() *bar.NestedHolder {
	wire.Build(bar.NestedSet)
	return nil
}

func injectField() *bar.FieldHolder {
	wire.Build(bar.FieldSet)
	return nil
}

func injectMethod() *bar.MethodHolder {
	wire.Build(bar.MethodSet)
	return nil
}

func injectRepo() *bar.RepoHolder {
	wire.Build(bar.RepoSet)
	return nil
}

// injector 側の型エイリアス経由で、非公開のフィールドを持つ構造体を使う
type localSecret = bar.Secret

func injectAlias() *localSecret {
	wire.Build(bar.ProvideName, bar.ProvideCount, wire.Struct(new(localSecret), "*"))
	return nil
}

func injectInternalFunc() *bar.Thing {
	wire.Build(bar.InternalFuncSet)
	return nil
}

func injectInternalValue() bar.Level {
	wire.Build(bar.InternalValueSet)
	return 0
}
