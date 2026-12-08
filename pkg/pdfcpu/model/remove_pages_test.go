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

package model

import (
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// TestRemovePagesUpdatesNestedPageTree removes pages in place, updating each ancestor's count and dropping a node left empty.
func TestRemovePagesUpdatesNestedPageTree(t *testing.T) {
	xRefTable := emptyPageTestXRefTable()
	ref := func(n int) types.IndirectRef { return *types.NewIndirectRef(n, 0) }
	page := func(n, parent int) {
		if _, err := xRefTable.IndRefForObject(n, types.Dict{"Type": types.Name("Page"), "Parent": ref(parent)}); err != nil {
			t.Fatal(err)
		}
	}
	pages := func(n int, count int, kids ...types.Object) {
		if _, err := xRefTable.IndRefForObject(n, types.Dict{"Type": types.Name("Pages"), "Count": types.Integer(count), "Kids": types.Array(kids)}); err != nil {
			t.Fatal(err)
		}
	}
	// Root 10 holds page 1, node 11 (pages 2 and 3), node 12 (page 4) and page 5.
	page(1, 10)
	page(2, 11)
	page(3, 11)
	page(4, 12)
	page(5, 10)
	pages(11, 2, ref(2), ref(3))
	pages(12, 1, ref(4))
	pages(10, 5, ref(1), ref(11), ref(12), ref(5))
	xRefTable.RootDict = types.Dict{"Pages": ref(10)}
	xRefTable.PageCount = 5

	if err := xRefTable.RemovePages(t.Context(), types.IntSet{2: true, 4: true}); err != nil {
		t.Fatal(err)
	}

	if xRefTable.PageCount != 3 {
		t.Fatalf("got page count %d, want 3", xRefTable.PageCount)
	}
	for objNr, want := range map[int]types.Dict{
		10: {"Count": types.Integer(3), "Kids": types.Array{ref(1), ref(11), ref(5)}},
		11: {"Count": types.Integer(1), "Kids": types.Array{ref(3)}},
	} {
		d, err := xRefTable.DereferenceDict(ref(objNr))
		if err != nil {
			t.Fatal(err)
		}
		if got := d["Count"]; got != want["Count"] {
			t.Fatalf("obj#%d: got Count %v, want %v", objNr, got, want["Count"])
		}
		if got, wantKids := d["Kids"].(types.Array).String(), want["Kids"].(types.Array).String(); got != wantKids {
			t.Fatalf("obj#%d: got Kids %s, want %s", objNr, got, wantKids)
		}
	}
	// The removed page object stays in the file for whatever still refers to it.
	if d, err := xRefTable.DereferenceDict(ref(2)); err != nil || d == nil {
		t.Fatalf("removed page object: got %v, %v", d, err)
	}
}

// TestRemovePagesRejectsRemovingEveryPage keeps a document from ending up without pages.
func TestRemovePagesRejectsRemovingEveryPage(t *testing.T) {
	xRefTable := emptyPageTestXRefTable()
	pageRef, err := xRefTable.IndRefForObject(1, types.Dict{"Type": types.Name("Page"), "Parent": *types.NewIndirectRef(2, 0)})
	if err != nil {
		t.Fatal(err)
	}
	pagesRef, err := xRefTable.IndRefForObject(2, types.Dict{"Type": types.Name("Pages"), "Count": types.Integer(1), "Kids": types.Array{*pageRef}})
	if err != nil {
		t.Fatal(err)
	}
	xRefTable.RootDict = types.Dict{"Pages": *pagesRef}
	xRefTable.PageCount = 1

	if err := xRefTable.RemovePages(t.Context(), types.IntSet{1: true}); err == nil {
		t.Fatal("expected an error when no pages remain")
	}
}
