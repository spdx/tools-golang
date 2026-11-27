package json

import (
	"bytes"
	"os"
	"testing"

	"github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/spdx/v2/common"
	"github.com/spdx/tools-golang/spdx/v3/v3_0"
)

// TestRead tests that the SPDX Reader can still parse json documents correctly
// this protects against any of the custom unmarshalling code breaking given a new change set
func TestRead(t *testing.T) {
	tt := []struct {
		filename string
	}{
		{"test_fixtures/spdx2_3.json"},
	}

	for _, tc := range tt {
		t.Run(tc.filename, func(t *testing.T) {
			file, err := os.Open(tc.filename)
			if err != nil {
				t.Errorf("error opening %s: %v", tc.filename, err)
			}
			defer file.Close()
			_, err = Read(file)
			if err != nil {
				t.Errorf("error reading %s: %v", tc.filename, err)
			}
		})
	}
}

// TestReadV3 tests that the SPDX Reader can read json documents into the SPDX 3 model,
// including older 3.0.x documents, without altering their content
func TestReadV3(t *testing.T) {
	tt := []struct {
		filename        string
		wantID          string
		wantElements    int
		wantSpecVersion string
	}{
		{
			filename: "test_fixtures/spdx2_3.json",
		},
		{
			filename:        "../spdx/v3/v3_0/testdata/test.json",
			wantID:          "http://spdx.example.com/Document1",
			wantElements:    5,
			wantSpecVersion: "3.0.1",
		},
		{
			filename:        "test_fixtures/spdx3_0_0.json",
			wantID:          "http://spdx.example.com/Document1",
			wantElements:    5,
			wantSpecVersion: "3.0.0",
		},
		{
			filename:        "test_fixtures/spdx3_0_0_graph_first.json",
			wantID:          "http://spdx.example.com/Document1",
			wantElements:    5,
			wantSpecVersion: "3.0.0",
		},
	}

	for _, tc := range tt {
		t.Run(tc.filename, func(t *testing.T) {
			file, err := os.Open(tc.filename)
			if err != nil {
				t.Fatalf("error opening %s: %v", tc.filename, err)
			}
			defer file.Close()
			doc := v3_0.Document{}
			err = ReadInto(file, &doc)
			if err != nil {
				t.Fatalf("error reading %s: %v", tc.filename, err)
			}
			if tc.wantID != "" && doc.ID != tc.wantID {
				t.Errorf("document ID: got %q, want %q", doc.ID, tc.wantID)
			}
			if tc.wantElements != 0 && len(doc.Elements) != tc.wantElements {
				t.Errorf("elements: got %d, want %d", len(doc.Elements), tc.wantElements)
			}
			if tc.wantSpecVersion != "" && doc.CreationInfo.GetSpecVersion() != tc.wantSpecVersion {
				t.Errorf("specVersion: got %q, want %q", doc.CreationInfo.GetSpecVersion(), tc.wantSpecVersion)
			}
		})
	}
}

// TestReadNullPackage makes sure a document with a null entry in the packages
// array doesn't panic. The custom unmarshaller walks d.Packages to build
// hasFiles relationships, and a null element decodes to a nil *Package that
// used to be dereferenced. This mirrors the null-relationships handling added
// for #238.
func TestReadNullPackage(t *testing.T) {
	fixtures := []string{
		"test_fixtures/spdx2_2_null_package.json",
		"test_fixtures/spdx2_3_null_package.json",
	}

	for _, filename := range fixtures {
		t.Run(filename, func(t *testing.T) {
			file, err := os.Open(filename)
			if err != nil {
				t.Fatalf("error opening %s: %v", filename, err)
			}
			defer file.Close()

			// Read must return cleanly here; before the nil guard it panicked.
			if _, err = Read(file); err != nil {
				t.Errorf("error reading %s: %v", filename, err)
			}
		})
	}
}

// TestReadWriteRoundTripAgents tests that agent names written by Write, with its default
// HTML escaping, are read back unchanged
func TestReadWriteRoundTripAgents(t *testing.T) {
	name := `AT&T <info@att.example> "JJ"`
	doc := &spdx.Document{
		SPDXVersion:       spdx.Version,
		DataLicense:       spdx.DataLicense,
		SPDXIdentifier:    "DOCUMENT",
		DocumentName:      "agents",
		DocumentNamespace: "https://example.com/agents",
		CreationInfo: &spdx.CreationInfo{
			Creators: []common.Creator{{CreatorType: "Organization", Creator: name}},
			Created:  "2026-01-01T00:00:00Z",
		},
		Packages: []*spdx.Package{{
			PackageName:           "p",
			PackageSPDXIdentifier: "p",
			PackageSupplier:       &common.Supplier{SupplierType: "Organization", Supplier: name},
			PackageOriginator:     &common.Originator{OriginatorType: "Organization", Originator: name},
		}},
		Annotations: []*spdx.Annotation{{
			Annotator:         common.Annotator{AnnotatorType: "Organization", Annotator: name},
			AnnotationDate:    "2026-01-01T00:00:00Z",
			AnnotationType:    "OTHER",
			AnnotationComment: "c",
		}},
	}

	var buf bytes.Buffer
	if err := Write(doc, &buf); err != nil {
		t.Fatalf("error writing document: %v", err)
	}
	got, err := Read(&buf)
	if err != nil {
		t.Fatalf("error reading document: %v", err)
	}

	for field, value := range map[string]string{
		"creator":    got.CreationInfo.Creators[0].Creator,
		"supplier":   got.Packages[0].PackageSupplier.Supplier,
		"originator": got.Packages[0].PackageOriginator.Originator,
		"annotator":  got.Annotations[0].Annotator.Annotator,
	} {
		if value != name {
			t.Errorf("%s = %q, want %q", field, value, name)
		}
	}
}
