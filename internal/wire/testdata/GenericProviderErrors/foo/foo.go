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

func main() {}

type Repo[T any] struct {
	Items []T
}

func NewRepo[T any](seed []T) *Repo[T] {
	return &Repo[T]{Items: seed}
}

type Svc struct{}

// 型引数によらず同じ型を返すので、2 回使うと束縛が重複する
func NewSvc[T any]() *Svc {
	return &Svc{}
}

func provideInts() []int {
	return []int{1}
}

func provideStrings() []string {
	return []string{"a"}
}
