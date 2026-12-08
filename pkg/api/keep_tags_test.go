/*
Copyright 2026 The pdfcpu Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package api

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// TestKeepTagsOnPageRemoval verifies trim and page removal keep a tagged PDF's structure tree only when asked to.
func TestKeepTagsOnPageRemoval(t *testing.T) {
	// TaggedTable.pdf has three pages, each holding tagged table rows.
	in, err := os.ReadFile(filepath.Join("..", "testdata", "TaggedTable.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	operations := map[string]func(*bytes.Buffer, *model.Configuration) error{
		"trim": func(w *bytes.Buffer, conf *model.Configuration) error {
			return Trim(t.Context(), bytes.NewReader(in), w, []string{"1-2"}, conf)
		},
		"remove pages": func(w *bytes.Buffer, conf *model.Configuration) error {
			return RemovePages(t.Context(), bytes.NewReader(in), w, []string{"3"}, conf)
		},
	}
	for name, operation := range operations {
		for _, keepTags := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				conf := model.NewDefaultConfiguration()
				conf.KeepTags = keepTags
				var out bytes.Buffer
				if err := operation(&out, conf); err != nil {
					t.Fatal(err)
				}
				ctx, err := ReadValidateAndOptimize(t.Context(), bytes.NewReader(out.Bytes()), model.NewDefaultConfiguration(), nil)
				if err != nil {
					t.Fatal(err)
				}
				if ctx.PageCount != 2 {
					t.Fatalf("keepTags=%t: got %d pages, want 2", keepTags, ctx.PageCount)
				}
				if ctx.Tagged != keepTags {
					t.Fatalf("keepTags=%t: got tagged=%t", keepTags, ctx.Tagged)
				}
			})
		}
	}
}
