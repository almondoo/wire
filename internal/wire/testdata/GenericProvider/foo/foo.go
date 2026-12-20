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

package main

import (
	"fmt"
	"time"

	"example.com/bar"
	"github.com/almondoo/wire"
)

func main() {
	app, cleanup, err := injectApp()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(len(app.Users.Items), len(app.Items.Items), app.Cache != nil)
	cleanup()
}

type User string

type Cache[K comparable, V any] struct {
	m map[K]V
}

// 型引数が 2 つで、後始末とエラーを返すジェネリックなコンストラクタ
func NewCache[K comparable, V any]() (*Cache[K, V], func(), error) {
	return &Cache[K, V]{m: make(map[K]V)}, func() { fmt.Println("cache closed") }, nil
}

func provideUsers() []User {
	return []User{"a", "b"}
}

func provideItems() []bar.Item {
	return []bar.Item{"x"}
}

type App struct {
	Users *bar.Repo[User]
	Items *bar.Repo[bar.Item]
	Cache *Cache[string, time.Duration]
}

var Set = wire.NewSet(
	// 同じジェネリックな関数を、型引数を変えて 2 回使う
	bar.NewRepo[User],
	bar.NewRepo[bar.Item],
	NewCache[string, time.Duration],
	provideUsers,
	provideItems,
	wire.Struct(new(App), "*"))
