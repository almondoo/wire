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

type Foo struct {
	N int
}

var fooValue Foo

var fooPtr *Foo

var fooList []Foo

func newFoo() *Foo {
	return &Foo{}
}

func ptrTo(f Foo) *Foo {
	return &f
}

func provideN() int {
	return 1
}
