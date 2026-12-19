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

// wire.Struct の第 1 引数が new(型名) でない場合は、どれもエラーになる

// 構造体リテラルのアドレス
func injectAddrOfLiteral() *Foo {
	wire.Build(wire.Struct(&Foo{}, "*"), provideN)
	return nil
}

// ポインタ型の変数
func injectPointerVar() *Foo {
	wire.Build(wire.Struct(fooPtr, "*"), provideN)
	return nil
}

// 引数のない関数呼び出し
func injectZeroArgCall() *Foo {
	wire.Build(wire.Struct(newFoo(), "*"), provideN)
	return nil
}

// 引数が型名ではなく変数の関数呼び出し
func injectCallWithVar() *Foo {
	wire.Build(wire.Struct(ptrTo(fooValue), "*"), provideN)
	return nil
}

// 引数が変数の添字式の関数呼び出し
func injectCallWithIndexedVar() *Foo {
	wire.Build(wire.Struct(ptrTo(fooList[0]), "*"), provideN)
	return nil
}
