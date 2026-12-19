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

type Config struct{}

// ポインタを返すので、値の Config は提供されない
func provideConfigPtr() *Config {
	return &Config{}
}

type Server struct{}

func provideServer(c Config) *Server {
	return &Server{}
}

type Store interface {
	Name() string
}

type PgStore struct{}

func (*PgStore) Name() string { return "pg" }

func providePgStore() *PgStore {
	return &PgStore{}
}

type MemStore struct{}

func (MemStore) Name() string { return "mem" }

func provideMemStore() MemStore {
	return MemStore{}
}

type Handler struct{}

func provideHandler(s Store) *Handler {
	return &Handler{}
}

// Store を必要とする型自身が Store を実装している。
// これを束縛先に勧めると循環するので、修正案に含めない
type Cache struct {
	Inner Store
}

func (*Cache) Name() string { return "cache" }

func provideCache(s Store) *Cache {
	return &Cache{Inner: s}
}

// Cache を経由して間接的に Store を必要とする型も、修正案に含めない
type Audit struct{}

func (*Audit) Name() string { return "audit" }

func provideAudit(c *Cache) *Audit {
	return &Audit{}
}

// どの型でも満たせる空のインターフェースには修正案を出さない
func provideAny(v interface{}) string {
	return ""
}
