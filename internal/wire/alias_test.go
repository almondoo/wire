// Copyright 2026 The Wire Authors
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

package wire

// このファイルは型エイリアスと -tags の回帰テストを置く。
// integration_test.go と同様に、一時ディレクトリに実際の Go モジュールを書き出し、
// Generate / Load をインプロセスで呼び出して検証する(GOPROXY=off、ネットワーク不要)。

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeAliasModule は一時ディレクトリに go.mod と files(ファイル名 -> 内容)を書き出す。
// ジェネリックエイリアスを使うため go.mod の go ディレクティブは 1.26.0 とする。
func writeAliasModule(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("resolve repository root: %v", err)
	}
	goMod := "module example.com/wiretest\n\n" +
		"go 1.26.0\n\n" +
		"require github.com/almondoo/wire v0.0.0-00010101000000-000000000000\n\n" +
		"replace github.com/almondoo/wire => " + repoRoot + "\n"
	writeIntegrationFile(t, filepath.Join(dir, "go.mod"), goMod)
	for name, content := range files {
		writeIntegrationFile(t, filepath.Join(dir, name), content)
	}
}

// generateAliasFixture は dir に対して Generate を実行し、エラーがないことを確認したうえで
// 生成されたソースを返す。
func generateAliasFixture(t *testing.T, dir string) string {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), integrationTimeout)
	defer cancel()

	results, errs := Generate(ctx, dir, integrationEnv(), []string{"."}, &GenerateOptions{})
	if len(errs) > 0 {
		t.Fatalf("Generate returned load errors: %v", errs)
	}
	if len(results) != 1 {
		t.Fatalf("got %d GenerateResults, want 1: %+v", len(results), results)
	}
	if len(results[0].Errs) > 0 {
		t.Fatalf("GenerateResult.Errs is non-empty: %v", results[0].Errs)
	}
	return string(results[0].Content)
}

// assertGeneratedBuilds は生成結果を wire_gen.go として書き出し、go build が通ることを確認する。
func assertGeneratedBuilds(t *testing.T, dir, content string) {
	t.Helper()

	writeIntegrationFile(t, filepath.Join(dir, "wire_gen.go"), content)
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOFLAGS=-mod=mod")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated package does not build: %v\n%s\ngenerated:\n%s", err, out, content)
	}
}

// 型エイリアスから生成される変数名は、エイリアス先の型名に基づく(v, v2 にならない)こと。
func TestGenerateAliasVariableNames(t *testing.T) {
	dir := t.TempDir()
	writeAliasModule(t, dir, map[string]string{
		"providers.go": `package wiretest

import "net/http"

type Client = *http.Client

type Conf struct{}
type ConfAlias = Conf

type Cache struct{}
type CacheAlias = Cache

type Pair[T any] struct{ A, B T }
type IntPair = Pair[int]

type Top struct{}

func NewClient() Client { return &http.Client{} }

func NewConf() ConfAlias { return ConfAlias{} }

// *CacheAlias のようにポインタの要素がエイリアスになる場合
func NewCache() *CacheAlias { return &CacheAlias{} }

func NewPair() IntPair { return IntPair{} }

func NewTop(Client, ConfAlias, *CacheAlias, IntPair) *Top { return &Top{} }
`,
		"wire.go": `//go:build wireinject

package wiretest

import "github.com/almondoo/wire"

func InitializeTop() *Top {
	wire.Build(NewClient, NewConf, NewCache, NewPair, NewTop)
	return nil
}
`,
	})

	content := generateAliasFixture(t, dir)
	for _, want := range []string{
		"client := NewClient()",
		"conf := NewConf()",
		"cache := NewCache()",
		"pair := NewPair()",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("generated content missing %q:\n%s", want, content)
		}
	}
	for _, bad := range []string{"v :=", "v2 :=", "v3 :="} {
		if strings.Contains(content, bad) {
			t.Errorf("generated content contains placeholder name %q:\n%s", bad, content)
		}
	}
	assertGeneratedBuilds(t, dir, content)
}

// wire.Struct で作る型が type CP = *Conf のエイリアスとして要求された場合でも、
// ポインタとして &Conf{...} が生成され、生成コードがビルドできること。
func TestGenerateAliasStructPointer(t *testing.T) {
	dir := t.TempDir()
	writeAliasModule(t, dir, map[string]string{
		"providers.go": `package wiretest

type Conf struct {
	Port int
}

type CP = *Conf
`,
		"wire.go": `//go:build wireinject

package wiretest

import "github.com/almondoo/wire"

func InitializeCP() CP {
	wire.Build(wire.Struct(new(Conf), "*"), wire.Value(8080))
	return nil
}
`,
	})

	content := generateAliasFixture(t, dir)
	if !strings.Contains(content, "&Conf{") {
		t.Errorf("generated content missing %q:\n%s", "&Conf{", content)
	}
	assertGeneratedBuilds(t, dir, content)
}

// ジェネリック型エイリアス(type GA[T any] = GPair[T])を使ったプロバイダが
// 読み込め、コード生成できること。
func TestGenerateGenericAlias(t *testing.T) {
	dir := t.TempDir()
	writeAliasModule(t, dir, map[string]string{
		"providers.go": `package wiretest

type GPair[T any] struct{ A, B T }
type GA[T any] = GPair[T]

type User struct{}

func NewGA() GA[int] { return GA[int]{} }

func NewUser(GA[int]) *User { return &User{} }
`,
		"wire.go": `//go:build wireinject

package wiretest

import "github.com/almondoo/wire"

func InitializeUser() *User {
	wire.Build(NewGA, NewUser)
	return nil
}
`,
	})

	content := generateAliasFixture(t, dir)
	if !strings.Contains(content, "gPair := NewGA()") {
		t.Errorf("generated content missing %q:\n%s", "gPair := NewGA()", content)
	}
	assertGeneratedBuilds(t, dir, content)
}

// type PS = wire.ProviderSet で宣言した変数が Load の Info.Sets に含まれること。
func TestLoadProviderSetAlias(t *testing.T) {
	dir := t.TempDir()
	writeAliasModule(t, dir, map[string]string{
		"providers.go": `package wiretest

import "github.com/almondoo/wire"

type Greeter struct{}

func NewGreeter() *Greeter { return &Greeter{} }

type PS = wire.ProviderSet

var AliasSet PS = wire.NewSet(NewGreeter)
`,
	})

	ctx, cancel := context.WithTimeout(context.Background(), integrationTimeout)
	defer cancel()

	info, errs := Load(ctx, dir, integrationEnv(), "", []string{"."})
	if len(errs) > 0 {
		t.Fatalf("Load returned errors: %v", errs)
	}
	id := ProviderSetID{ImportPath: "example.com/wiretest", VarName: "AliasSet"}
	set := info.Sets[id]
	if set == nil {
		t.Fatalf("Info.Sets does not contain %v: %v", id, info.Sets)
	}
	if len(set.Providers) != 1 {
		t.Errorf("got %d providers in %v, want 1", len(set.Providers), id)
	}
	// 型エイリアス PS 自身は ProviderSet として扱われない。
	if bad := (ProviderSetID{ImportPath: "example.com/wiretest", VarName: "PS"}); info.Sets[bad] != nil {
		t.Errorf("Info.Sets unexpectedly contains alias type %v", bad)
	}
}

// -tags にカンマ区切り・スペース区切り・混在のいずれを渡しても
// `//go:build foo && bar` の制約付きファイルが読み込まれること。
func TestLoadTagsFormats(t *testing.T) {
	dir := t.TempDir()
	writeAliasModule(t, dir, map[string]string{
		"tagged.go": `//go:build foo && bar

package wiretest

type Tagged struct{}

func NewTagged() *Tagged { return &Tagged{} }
`,
		"wire.go": `//go:build wireinject

package wiretest

import "github.com/almondoo/wire"

func InitializeTagged() *Tagged {
	wire.Build(NewTagged)
	return nil
}
`,
	})

	// 引用符付きのスペース区切りは修正前から受け付けていた形式なので回帰防止として含める
	for _, tags := range []string{"foo,bar", "foo bar", "foo, bar", `'foo' 'bar'`, `"foo" "bar"`} {
		t.Run(tags, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), integrationTimeout)
			defer cancel()

			info, errs := Load(ctx, dir, integrationEnv(), tags, []string{"."})
			if len(errs) > 0 {
				t.Fatalf("Load(tags=%q) returned errors: %v", tags, errs)
			}
			if len(info.Injectors) != 1 {
				t.Fatalf("Load(tags=%q): got %d injectors, want 1", tags, len(info.Injectors))
			}
		})
	}
}
