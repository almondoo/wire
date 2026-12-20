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

package bar

import (
	"github.com/almondoo/wire"
)

type Name string

type name string

func ProvideName() Name {
	return "exported"
}

func ProvideLower() name {
	return "unexported"
}

// 非公開の関数プロバイダ
type FromFunc struct{}

func provideFromFunc() *FromFunc {
	return &FromFunc{}
}

var FuncSet = wire.NewSet(provideFromFunc)

// 非公開の構造体
type lowbox struct {
	N Name
}

type Holder struct {
	L *lowbox
}

var StructSet = wire.NewSet(
	ProvideName,
	wire.Struct(new(lowbox), "*"),
	wire.Struct(new(Holder), "*"))

// 非公開の型を型引数に使う構造体
type Box[T any] struct {
	V T
}

type ArgHolder struct {
	B *Box[name]
}

var TypeArgSet = wire.NewSet(
	ProvideLower,
	wire.Struct(new(Box[name]), "*"),
	wire.Struct(new(ArgHolder), "*"))

// 非公開のフィールドを持つ構造体
type Hidden struct {
	secret Name
}

var HiddenSet = wire.NewSet(
	ProvideName,
	wire.Struct(new(Hidden), "*"))

// 非公開のフィールドを取り出す
type Opts struct {
	secret Name
}

func ProvideOpts() Opts {
	return Opts{secret: "s"}
}

var FieldSet = wire.NewSet(
	ProvideOpts,
	wire.FieldsOf(new(Opts), "secret"))
