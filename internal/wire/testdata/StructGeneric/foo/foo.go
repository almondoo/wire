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

	"github.com/almondoo/wire"
)

func main() {
	b := injectBox()
	pb := injectBoxPointer()
	p := injectPair()
	fmt.Println(b.Value, pb.Value, p.Key, p.Value)
}

type Name string

// 型引数が 1 つのジェネリックな構造体
type Box[T any] struct {
	Value T
}

// 型引数が 2 つで、片方が別パッケージの型になるジェネリックな構造体
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func provideName() Name {
	return "wire"
}

func provideTimeout() time.Duration {
	return 3 * time.Second
}

var Set = wire.NewSet(
	wire.Struct(new(Box[Name]), "*"),
	// 括弧で囲んだ形も受け付ける
	wire.Struct((new(Pair[Name, time.Duration])), "Key", "Value"),
	provideName,
	provideTimeout)
