// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package spdxlib

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/spdx/tools-golang/json"
	"github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/spdx/v2/common"
	"github.com/spdx/tools-golang/tagvalue"
)

func TestValidateDocumentExternalExamples(t *testing.T) {
	// Both sample documents refer to ToolsElement in another SPDX document.
	for _, version := range []string{"2.2", "2.3"} {
		t.Run(version, func(t *testing.T) {
			f, err := os.Open("../examples/sample-docs/json/SPDXJSONExample-v" + version + ".spdx.json")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			doc, err := json.Read(f)
			if err != nil {
				t.Fatal(err)
			}
			if err := ValidateDocument(doc); err != nil {
				t.Fatal(err)
			}
			doc.ExternalDocumentReferences = nil
			if err := ValidateDocument(doc); err == nil {
				t.Fatal("accepted a relationship after removing the external document reference")
			}
		})
	}
}

func TestExternalRelationshipRoundTrip(t *testing.T) {
	for _, version := range []string{"2.2", "2.3"} {
		sample, err := os.ReadFile("../examples/sample-docs/json/SPDXJSONExample-v" + version + ".spdx.json")
		require.NoError(t, err)

		for _, id := range []string{"spdx-tool-1.2", "tool+1.2"} {
			t.Run(version+"/"+id, func(t *testing.T) {
				input := bytes.ReplaceAll(sample, []byte("DocumentRef-spdx-tool-1.2"), []byte("DocumentRef-"+id))
				doc, err := json.Read(bytes.NewReader(input))
				require.NoError(t, err)
				checkExternalRelationship(t, doc, id)

				var tv bytes.Buffer
				require.NoError(t, tagvalue.Write(doc, &tv))
				doc, err = tagvalue.Read(&tv)
				require.NoError(t, err)
				checkExternalRelationship(t, doc, id)

				var out bytes.Buffer
				require.NoError(t, json.Write(doc, &out))
				doc, err = json.Read(&out)
				require.NoError(t, err)
				checkExternalRelationship(t, doc, id)

				doc.ExternalDocumentReferences[0].DocumentRefID = "other"
				require.ErrorContains(t, ValidateDocument(doc), "undeclared")
			})
		}
	}
}

func checkExternalRelationship(t *testing.T, doc *spdx.Document, id string) {
	t.Helper()
	require.NoError(t, ValidateDocument(doc))

	// Validation alone would miss a reader changing both IDs in the same way.
	require.Len(t, doc.ExternalDocumentReferences, 1)
	require.Equal(t, common.DocumentID(id), doc.ExternalDocumentReferences[0].DocumentRefID)
	want := common.MakeDocElementID(id, "ToolsElement")
	for _, rel := range doc.Relationships {
		if rel.Relationship == "COPY_OF" && rel.RefB == want {
			return
		}
	}
	t.Fatalf("missing COPY_OF relationship to %s", common.RenderDocElementID(want))
}

func TestValidateDocumentExternalRelationships(t *testing.T) {
	local := common.MakeDocElementID("", "pkg")
	external := common.MakeDocElementID("tool+1.2", "library-1")
	unknown := common.MakeDocElementID("undeclared", "pkg")
	tests := []struct {
		name        string
		left, right common.DocElementID
		wantErr     string
	}{
		{"external source", external, local, ""},
		{"external target", local, external, ""},
		{"two external endpoints", external, common.MakeDocElementID("other", "pkg"), ""},
		{"external source and special target", external, common.MakeDocElementSpecial("NONE"), ""},
		{"unknown source with local name", unknown, local, "undeclared"},
		{"unknown target with local name", local, unknown, "undeclared"},
		{"ambiguous target", local, common.MakeDocElementID("repeated", "pkg"), "multiple"},
		{"missing element", local, common.MakeDocElementID("tool+1.2", ""), "invalid"},
		{"invalid element", local, common.MakeDocElementID("tool+1.2", "bad+id"), "invalid"},
		{"invalid document", common.MakeDocElementID("bad:id", "pkg"), local, "invalid"},
		{"unknown local element", local, common.MakeDocElementID("", "library-1"), "no such package"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			doc := &spdx.Document{
				SPDXIdentifier: "DOCUMENT",
				Packages:       []*spdx.Package{{PackageSPDXIdentifier: "pkg"}},
				ExternalDocumentReferences: []spdx.ExternalDocumentRef{
					{DocumentRefID: "tool+1.2"}, {DocumentRefID: "other"},
					{DocumentRefID: "repeated", URI: "https://example.org/one"},
					{DocumentRefID: "repeated", URI: "https://example.org/two"},
				},
				Relationships: []*spdx.Relationship{
					{RefA: test.left, RefB: test.right, Relationship: "DEPENDS_ON"},
				},
			}
			err := ValidateDocument(doc)
			if test.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if test.wantErr != "" && (err == nil || !strings.Contains(err.Error(), test.wantErr)) {
				t.Errorf("ValidateDocument() error = %v, want error containing %q", err, test.wantErr)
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
