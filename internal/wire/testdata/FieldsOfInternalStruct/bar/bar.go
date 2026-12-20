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
	"example.com/bar/internal/conf"
	"github.com/almondoo/wire"
)

func ProvideCfg() conf.Cfg {
	return conf.Cfg{Port: 8080}
}

// internal パッケージの構造体からフィールドを取り出す。
// 生成コードは cfg.Port と書くだけで internal パッケージを import しないので、
// 外のパッケージの injector からも使える
var Set = wire.NewSet(
	ProvideCfg,
	wire.FieldsOf(new(conf.Cfg), "Port"))
