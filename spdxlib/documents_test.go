// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package spdxlib

import (
	"strings"
	"testing"

	"github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/spdx/v2/common"
)

func TestDocumentDuplicateElementIDs(t *testing.T) {
	sharedFile := &spdx.File{FileName: "shared.txt", FileSPDXIdentifier: "file"}
	tests := []struct {
		name          string
		doc           *spdx.Document
		wantDuplicate common.ElementID
	}{
		{
			name: "duplicate packages",
			doc: &spdx.Document{Packages: []*spdx.Package{
				{PackageName: "first", PackageSPDXIdentifier: "shared"},
				{PackageName: "second", PackageSPDXIdentifier: "shared"},
			}},
			wantDuplicate: "shared",
		},
		{
			name: "duplicate files",
			doc: &spdx.Document{Files: []*spdx.File{
				{FileName: "first.txt", FileSPDXIdentifier: "shared"},
				{FileName: "second.txt", FileSPDXIdentifier: "shared"},
			}},
			wantDuplicate: "shared",
		},
		{
			name: "package and file collision",
			doc: &spdx.Document{
				Packages: []*spdx.Package{{PackageSPDXIdentifier: "shared"}},
				Files:    []*spdx.File{{FileSPDXIdentifier: "shared"}},
			},
			wantDuplicate: "shared",
		},
		{
			name:          "package and document collision",
			doc:           &spdx.Document{Packages: []*spdx.Package{{PackageSPDXIdentifier: "DOCUMENT"}}},
			wantDuplicate: "DOCUMENT",
		},
		{
			name:          "file and document collision",
			doc:           &spdx.Document{Files: []*spdx.File{{FileSPDXIdentifier: "DOCUMENT"}}},
			wantDuplicate: "DOCUMENT",
		},
		{
			name: "duplicate packages around nil entry",
			doc: &spdx.Document{Packages: []*spdx.Package{
				{PackageSPDXIdentifier: "shared"}, nil, {PackageSPDXIdentifier: "shared"},
			}},
			wantDuplicate: "shared",
		},
		{
			name: "duplicate files around nil entry",
			doc: &spdx.Document{Files: []*spdx.File{
				{FileSPDXIdentifier: "shared"}, nil, {FileSPDXIdentifier: "shared"},
			}},
			wantDuplicate: "shared",
		},
		{
			name: "unique identifiers with repeated names",
			doc: &spdx.Document{
				Packages: []*spdx.Package{
					{PackageName: "same", PackageSPDXIdentifier: "pkg1"},
					{PackageName: "same", PackageSPDXIdentifier: "pkg2"},
				},
				Files: []*spdx.File{
					{FileName: "same.txt", FileSPDXIdentifier: "file1"},
					{FileName: "same.txt", FileSPDXIdentifier: "file2"},
				},
			},
		},
		{
			name: "repeated relationship references",
			doc: &spdx.Document{
				Packages: []*spdx.Package{{PackageSPDXIdentifier: "pkg"}},
				Relationships: []*spdx.Relationship{
					{RefA: common.MakeDocElementID("", "DOCUMENT"), RefB: common.MakeDocElementID("", "pkg"), Relationship: "DESCRIBES"},
					{RefA: common.MakeDocElementID("", "pkg"), RefB: common.MakeDocElementID("", "DOCUMENT"), Relationship: "DESCRIBED_BY"},
				},
			},
		},
		{
			name: "shared file referenced by packages",
			doc: &spdx.Document{
				Packages: []*spdx.Package{
					{PackageSPDXIdentifier: "pkg1", Files: []*spdx.File{sharedFile}},
					{PackageSPDXIdentifier: "pkg2", Files: []*spdx.File{sharedFile}},
				},
				Files: []*spdx.File{sharedFile},
				Relationships: []*spdx.Relationship{
					{RefA: common.MakeDocElementID("", "pkg1"), RefB: common.MakeDocElementID("", "file"), Relationship: "CONTAINS"},
					{RefA: common.MakeDocElementID("", "pkg2"), RefB: common.MakeDocElementID("", "file"), Relationship: "CONTAINS"},
				},
			},
		},
		{
			name: "nil entries with unique identifiers",
			doc: &spdx.Document{
				Packages: []*spdx.Package{nil, {PackageSPDXIdentifier: "pkg"}, nil},
				Files:    []*spdx.File{nil, {FileSPDXIdentifier: "file"}, nil},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.doc.SPDXIdentifier = "DOCUMENT"
			err := ValidateDocument(tt.doc)
			if tt.wantDuplicate == "" {
				if err != nil {
					t.Fatalf("expected valid identifiers, got: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), string(tt.wantDuplicate)) {
				t.Fatalf("expected an error identifying duplicate %q, got: %v", tt.wantDuplicate, err)
			}
		})
	}
}

func TestValidDocumentPassesValidation(t *testing.T) {
	// set up document and some packages and relationships
	doc := &spdx.Document{
		SPDXVersion:    spdx.Version,
		DataLicense:    spdx.DataLicense,
		SPDXIdentifier: common.ElementID("DOCUMENT"),
		CreationInfo:   &spdx.CreationInfo{},
		Packages: []*spdx.Package{
			{PackageName: "pkg1", PackageSPDXIdentifier: "p1"},
			{PackageName: "pkg2", PackageSPDXIdentifier: "p2"},
			{PackageName: "pkg3", PackageSPDXIdentifier: "p3"},
			{PackageName: "pkg4", PackageSPDXIdentifier: "p4"},
			{PackageName: "pkg5", PackageSPDXIdentifier: "p5"},
		},
		Files: []*spdx.File{
			{FileName: "file1", FileSPDXIdentifier: "f1"},
		},
		Relationships: []*spdx.Relationship{
			{
				RefA:         common.MakeDocElementID("", "DOCUMENT"),
				RefB:         common.MakeDocElementID("", "p1"),
				Relationship: "DESCRIBES",
			},
			{
				RefA:         common.MakeDocElementID("", "DOCUMENT"),
				RefB:         common.MakeDocElementID("", "p5"),
				Relationship: "DESCRIBES",
			},
			// inverse relationship -- should also get detected
			{
				RefA:         common.MakeDocElementID("", "p4"),
				RefB:         common.MakeDocElementID("", "DOCUMENT"),
				Relationship: "DESCRIBED_BY",
			},
			// different relationship
			{
				RefA:         common.MakeDocElementID("", "p1"),
				RefB:         common.MakeDocElementID("", "p2"),
				Relationship: "DEPENDS_ON",
			},
		},
	}

	err := ValidateDocument(doc)
	if err != nil {
		t.Fatalf("expected nil error, got: %s", err.Error())
	}
}

func TestInvalidDocumentFailsValidation(t *testing.T) {
	// set up document and some packages and relationships
	doc := &spdx.Document{
		SPDXVersion:    spdx.Version,
		DataLicense:    spdx.DataLicense,
		SPDXIdentifier: common.ElementID("DOCUMENT"),
		CreationInfo:   &spdx.CreationInfo{},
		Packages: []*spdx.Package{
			{PackageName: "pkg1", PackageSPDXIdentifier: "p1"},
			{PackageName: "pkg2", PackageSPDXIdentifier: "p2"},
			{PackageName: "pkg3", PackageSPDXIdentifier: "p3"},
		},
		Relationships: []*spdx.Relationship{
			{
				RefA:         common.MakeDocElementID("", "DOCUMENT"),
				RefB:         common.MakeDocElementID("", "p1"),
				Relationship: "DESCRIBES",
			},
			{
				RefA:         common.MakeDocElementID("", "DOCUMENT"),
				RefB:         common.MakeDocElementID("", "p5"),
				Relationship: "DESCRIBES",
			},
			// invalid ID p99
			{
				RefA:         common.MakeDocElementID("", "p1"),
				RefB:         common.MakeDocElementID("", "p99"),
				Relationship: "DEPENDS_ON",
			},
		},
	}

	err := ValidateDocument(doc)
	if err == nil {
		t.Fatalf("expected non-nil error, got nil")
	}

	doc = &spdx.Document{
		SPDXVersion:    spdx.Version,
		DataLicense:    spdx.DataLicense,
		SPDXIdentifier: common.ElementID("DOCUMENT"),
		CreationInfo:   &spdx.CreationInfo{},

		Relationships: []*spdx.Relationship{
			{
				RefA:         common.MakeDocElementID("", "p1"),
				RefB:         common.MakeDocElementID("", "p99"),
				Relationship: "DEPENDS_ON",
			},
		},
	}

	err = ValidateDocument(doc)
	if err == nil {
		t.Fatalf("expected non-nil error, got nil")
	}
}

func TestDocumentWithSpecialRelationshipPassesValidation(t *testing.T) {
	// per SPDX 2.3 section 11.1, NONE and NOASSERTION are permitted on the
	// right-hand side of a relationship, and should not be checked against
	// the set of element identifiers defined in the document.
	for _, specialID := range []string{"NONE", "NOASSERTION"} {
		doc := &spdx.Document{
			SPDXVersion:    spdx.Version,
			DataLicense:    spdx.DataLicense,
			SPDXIdentifier: common.ElementID("DOCUMENT"),
			CreationInfo:   &spdx.CreationInfo{},
			Packages: []*spdx.Package{
				{PackageName: "pkg1", PackageSPDXIdentifier: "p1"},
			},
			Relationships: []*spdx.Relationship{
				{
					RefA:         common.MakeDocElementID("", "DOCUMENT"),
					RefB:         common.MakeDocElementID("", "p1"),
					Relationship: "DESCRIBES",
				},
				// special value on the right-hand side; valid per the spec
				{
					RefA:         common.MakeDocElementID("", "p1"),
					RefB:         common.MakeDocElementSpecial(specialID),
					Relationship: "CONTAINS",
				},
			},
		}

		if err := ValidateDocument(doc); err != nil {
			t.Fatalf("expected nil error for RefB %s, got: %s", specialID, err.Error())
		}
	}
}

func TestDocumentWithSpecialRelationshipFailsValidation(t *testing.T) {
	newDoc := func(refA, refB common.DocElementID) *spdx.Document {
		return &spdx.Document{
			SPDXVersion:    spdx.Version,
			DataLicense:    spdx.DataLicense,
			SPDXIdentifier: common.ElementID("DOCUMENT"),
			CreationInfo:   &spdx.CreationInfo{},
			Packages: []*spdx.Package{
				{PackageName: "pkg1", PackageSPDXIdentifier: "p1"},
			},
			Relationships: []*spdx.Relationship{
				{RefA: refA, RefB: refB, Relationship: "CONTAINS"},
			},
		}
	}

	tests := map[string]*spdx.Document{
		// a special value is not permitted on the left-hand side
		"NONE on left side": newDoc(
			common.MakeDocElementSpecial("NONE"),
			common.MakeDocElementID("", "p1"),
		),
		"NOASSERTION on left side": newDoc(
			common.MakeDocElementSpecial("NOASSERTION"),
			common.MakeDocElementID("", "p1"),
		),
		// only NONE and NOASSERTION are valid special values
		"unknown special value on right side": newDoc(
			common.MakeDocElementID("", "p1"),
			common.MakeDocElementSpecial("SOMETHINGELSE"),
		),
	}

	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			if err := ValidateDocument(doc); err == nil {
				t.Fatalf("expected non-nil error, got nil")
			}
		})
	}
}

// A null entry in packages, files or relationships reaches ValidateDocument.
// The JSON reader already tolerates one (see json/test_fixtures/
// spdx2_3_null_package.json), so a document that parses can still arrive here
// with a nil element and used to dereference it.
func TestDocumentWithNilEntriesPassesValidation(t *testing.T) {
	doc := &spdx.Document{
		SPDXVersion:    spdx.Version,
		DataLicense:    spdx.DataLicense,
		SPDXIdentifier: common.ElementID("DOCUMENT"),
		CreationInfo:   &spdx.CreationInfo{},
		Packages: []*spdx.Package{
			nil,
			{PackageName: "pkg1", PackageSPDXIdentifier: "p1"},
		},
		Files: []*spdx.File{
			nil,
			{FileName: "file1", FileSPDXIdentifier: "f1"},
		},
		Relationships: []*spdx.Relationship{
			nil,
			{
				RefA:         common.MakeDocElementID("", "DOCUMENT"),
				RefB:         common.MakeDocElementID("", "p1"),
				Relationship: "DESCRIBES",
			},
		},
	}

	if err := ValidateDocument(doc); err != nil {
		t.Fatalf("expected nil error, got: %s", err.Error())
	}
}

// The nil entries must not hide a genuinely dangling reference either.
func TestDocumentWithNilEntriesStillCatchesBadReference(t *testing.T) {
	doc := &spdx.Document{
		SPDXVersion:    spdx.Version,
		DataLicense:    spdx.DataLicense,
		SPDXIdentifier: common.ElementID("DOCUMENT"),
		CreationInfo:   &spdx.CreationInfo{},
		Packages:       []*spdx.Package{nil},
		Relationships: []*spdx.Relationship{
			nil,
			{
				RefA:         common.MakeDocElementID("", "DOCUMENT"),
				RefB:         common.MakeDocElementID("", "p404"),
				Relationship: "DESCRIBES",
			},
		},
	}

	if err := ValidateDocument(doc); err == nil {
		t.Fatal("expected an error for a relationship pointing at a missing element")
	}
}
