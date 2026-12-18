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

package wire

// このファイルは testdata/ 以下のゴールデンファイルテストのランナー。
// 各ケースを一時ディレクトリ上のモジュール(example.com)として展開し、
// Generate を実行して結果を want/ 以下の期待値と比較する。
//
// testdata/<case>/ の構成:
//
//	pkg                  injector を含むパッケージ(例: example.com/foo)
//	header               (任意)生成コードの先頭に付けるヘッダ
//	<dir>/*.go           example.com/<dir> として展開される Go ファイル
//	want/wire_errs.txt   期待されるエラー(エラーケースのみ)。
//	                     エラーは空行区切りで、行・桁は ":x:y" に置換済み。
//	want/wire_gen.go     期待される生成コード(成功ケースのみ)
//	want/program_out.txt 生成コードをビルド・実行した際の期待出力(成功ケースのみ)
//
// 期待値の更新は `go test ./internal/wire -run TestGolden -record` で行う。

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/pmezard/go-difflib/difflib"
)

var record = flag.Bool("record", false, "testdata の want/ 以下のゴールデンファイルを実際の出力で更新する")

// goldenCase は testdata 内の 1 ケースを表す。
type goldenCase struct {
	name    string
	dir     string
	pkg     string
	header  []byte
	goFiles map[string][]byte // モジュールルートからの相対パス(スラッシュ区切り) -> 内容
}

// loadGoldenCase は dir からケースを読み込む。want/ 以下は goFiles に含めない。
func loadGoldenCase(dir string) (*goldenCase, error) {
	name := filepath.Base(dir)
	pkg, err := os.ReadFile(filepath.Join(dir, "pkg"))
	if err != nil {
		return nil, fmt.Errorf("load %s: %v", name, err)
	}
	header, _ := os.ReadFile(filepath.Join(dir, "header"))
	c := &goldenCase{
		name:    name,
		dir:     dir,
		pkg:     string(bytes.TrimSpace(pkg)),
		header:  header,
		goFiles: make(map[string][]byte),
	}
	err = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if info.IsDir() && rel == "want" {
			return filepath.SkipDir
		}
		if !info.Mode().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		c.goFiles[filepath.ToSlash(rel)] = data
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("load %s: %v", name, err)
	}
	return c, nil
}

// materialize は root/src/example.com をモジュールルートとしてケースを展開する。
// エラーメッセージ中のパスを scrubError で正規化できるよう、
// 旧ハーネスと同じ <root>/src/ 配下のレイアウトにしている。
// 戻り値はモジュールルートのパス。
func (c *goldenCase) materialize(root string) (string, error) {
	modDir := filepath.Join(root, "src", "example.com")
	for name, content := range c.goFiles {
		dst := filepath.Join(modDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o777); err != nil {
			return "", err
		}
		if err := os.WriteFile(dst, content, 0o666); err != nil {
			return "", err
		}
	}
	// replace 先はチェックアウト中のリポジトリルート(ネットワーク不要)。
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		return "", err
	}
	goMod := "module example.com\n\n" +
		"go 1.26.0\n\n" +
		"require github.com/almondoo/wire v0.0.0-00010101000000-000000000000\n\n" +
		"replace github.com/almondoo/wire => " + repoRoot + "\n"
	if err := os.WriteFile(filepath.Join(modDir, "go.mod"), []byte(goMod), 0o666); err != nil {
		return "", err
	}
	return modDir, nil
}

// goldenDiff は want と got の unified diff を返す。
func goldenDiff(want, got string) string {
	d, err := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{
		A:        difflib.SplitLines(want),
		B:        difflib.SplitLines(got),
		FromFile: "want",
		ToFile:   "got",
		Context:  3,
	})
	if err != nil {
		return fmt.Sprintf("(diff failed: %v)", err)
	}
	return d
}

// goldenBuildAndRun は生成済みモジュールをビルドして実行し、標準出力を返す。
func goldenBuildAndRun(modDir, pkg string) ([]byte, error) {
	exe := filepath.Join(modDir, "testprog")
	// Windows では拡張子が無いと exec が実行ファイルとして見つけられない
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	build := exec.Command("go", "build", "-o", exe, pkg)
	build.Dir = modDir
	build.Env = append(os.Environ(), "GOPROXY=off", "GOFLAGS=-mod=mod")
	if out, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("build: %v; output:\n%s", err, out)
	}
	out, err := exec.Command(exe).Output()
	if err != nil {
		return nil, fmt.Errorf("run compiled program: %v", err)
	}
	return out, nil
}

func TestGolden(t *testing.T) {
	const testRoot = "testdata"

	entries, err := os.ReadDir(testRoot)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		c, err := loadGoldenCase(filepath.Join(testRoot, e.Name()))
		if err != nil {
			t.Errorf("%v", err)
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			runGoldenCase(ctx, t, c)
		})
	}
}

func runGoldenCase(ctx context.Context, t *testing.T, c *goldenCase) {
	root, err := os.MkdirTemp("", "wire_golden")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	modDir, err := c.materialize(root)
	if err != nil {
		t.Fatalf("materialize: %v", err)
	}

	gens, errs := Generate(ctx, modDir, append(os.Environ(), "GOPROXY=off"), []string{c.pkg}, &GenerateOptions{Header: c.header})
	if len(gens) > 1 {
		t.Fatalf("got %d generated files, want 0 or 1", len(gens))
	}
	var gen GenerateResult
	if len(gens) == 1 {
		gen = gens[0]
		errs = append(errs, gen.Errs...)
	}

	wantDir := filepath.Join(c.dir, "want")
	errsPath := filepath.Join(wantDir, "wire_errs.txt")
	genPath := filepath.Join(wantDir, "wire_gen.go")
	progPath := filepath.Join(wantDir, "program_out.txt")

	if len(errs) > 0 {
		got := make([]string, len(errs))
		for i, e := range errs {
			t.Log(e.Error())
			got[i] = scrubError(root, e.Error())
		}
		gotText := strings.Join(got, "\n\n")
		if *record {
			if err := os.MkdirAll(wantDir, 0o777); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(errsPath, []byte(gotText), 0o666); err != nil {
				t.Fatalf("record wire_errs.txt: %v", err)
			}
			return
		}
		wantb, err := os.ReadFile(errsPath)
		if err != nil {
			t.Fatalf("unexpected errors and no want/wire_errs.txt (-record で記録できる): %v", err)
		}
		// 末尾の改行はエディタで除去しにくいので許容する。
		var want []string
		for _, s := range strings.Split(string(wantb), "\n\n") {
			want = append(want, strings.TrimRight(s, "\n\r"))
		}
		if d := goldenDiff(strings.Join(want, "\n\n"), gotText); d != "" {
			t.Errorf("errors differ from want/wire_errs.txt (-record で更新):\n%s", d)
		}
		return
	}

	if _, err := os.Stat(errsPath); err == nil && !*record {
		t.Fatal("wire succeeded; want error (want/wire_errs.txt exists)")
	}
	if prefix := root + string(os.PathSeparator) + "src" + string(os.PathSeparator); !strings.HasPrefix(gen.OutputPath, prefix) {
		t.Errorf("suggested output path = %q; want prefix %q", gen.OutputPath, prefix)
	}

	if *record {
		if err := os.MkdirAll(wantDir, 0o777); err != nil {
			t.Fatal(err)
		}
		if err := gen.Commit(); err != nil {
			t.Fatalf("write wire_gen.go to temp module: %v", err)
		}
		out, err := goldenBuildAndRun(modDir, c.pkg)
		if err != nil {
			t.Fatalf("go build check failed: %v", err)
		}
		if err := os.WriteFile(genPath, gen.Content, 0o666); err != nil {
			t.Fatalf("record wire_gen.go: %v", err)
		}
		if err := os.WriteFile(progPath, out, 0o666); err != nil {
			t.Fatalf("record program_out.txt: %v", err)
		}
		// 以前の記録(エラーケース)が残っていれば除去する。
		_ = os.Remove(errsPath)
		return
	}

	wantGen, err := os.ReadFile(genPath)
	if err != nil {
		t.Fatalf("read want/wire_gen.go (新規ケースは -record で生成): %v", err)
	}
	if !bytes.Equal(gen.Content, wantGen) {
		t.Fatalf("wire output differs from want/wire_gen.go (-record で更新):\n%s", goldenDiff(string(wantGen), string(gen.Content)))
	}

	// 生成コードがビルド・実行でき、期待出力と一致すること。
	wantProg, err := os.ReadFile(progPath)
	if err != nil {
		t.Fatalf("read want/program_out.txt: %v", err)
	}
	if err := gen.Commit(); err != nil {
		t.Fatalf("write wire_gen.go to temp module: %v", err)
	}
	out, err := goldenBuildAndRun(modDir, c.pkg)
	if err != nil {
		t.Fatalf("go build check failed: %v", err)
	}
	if !bytes.Equal(out, wantProg) {
		t.Errorf("compiled program output differs from want/program_out.txt:\n%s", goldenDiff(string(wantProg), string(out)))
	}
}
