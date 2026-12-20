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
	"example.com/bar/internal/hidden"
	"github.com/almondoo/wire"
)

type Name string

type name string

type Box[T any] struct {
	V T
}

func ProvideName() Name {
	return "exported"
}

// 無名の構造体の中に非公開の型がある型引数
type NestedHolder struct {
	B *Box[struct{ V name }]
}

func ProvideNested() struct{ V name } {
	return struct{ V name }{V: "n"}
}

var NestedSet = wire.NewSet(
	ProvideNested,
	wire.Struct(new(Box[struct{ V name }]), "*"),
	wire.Struct(new(NestedHolder), "*"))

// 無名の構造体に非公開のフィールドがある型引数
type FieldHolder struct {
	B *Box[struct{ x int }]
}

func ProvideField() struct{ x int } {
	return struct{ x int }{x: 1}
}

var FieldSet = wire.NewSet(
	ProvideField,
	wire.Struct(new(Box[struct{ x int }]), "*"),
	wire.Struct(new(FieldHolder), "*"))

// 無名のインターフェースに非公開のメソッドがある型引数
type impl struct{}

func (impl) m() {}

type MethodHolder struct {
	B *Box[interface{ m() }]
}

func ProvideMethod() interface{ m() } {
	return impl{}
}

var MethodSet = wire.NewSet(
	ProvideMethod,
	wire.Struct(new(Box[interface{ m() }]), "*"),
	wire.Struct(new(MethodHolder), "*"))

// ジェネリックな関数の型引数が非公開の型
type Repo[T any] struct {
	Items []T
}

func NewRepo[T any](seed []T) *Repo[T] {
	return &Repo[T]{Items: seed}
}

type RepoHolder struct {
	R *Repo[name]
}

func ProvideLowerSlice() []name {
	return []name{"a"}
}

var RepoSet = wire.NewSet(
	ProvideLowerSlice,
	NewRepo[name],
	wire.Struct(new(RepoHolder), "*"))

// 非公開のフィールドを持つ構造体。injector 側で型エイリアスを作って使う
type Secret struct {
	N Name
	n int
}

func ProvideCount() int {
	return 1
}

// internal パッケージの関数プロバイダ
type Thing = hidden.Thing

var InternalFuncSet = wire.NewSet(hidden.NewThing)

// internal パッケージの値
type Level = hidden.Level

var InternalValueSet = wire.NewSet(wire.Value(hidden.Default))
