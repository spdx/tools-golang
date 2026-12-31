// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package reporter

import (
	"bytes"
	"strings"
	"testing"

	spdxjson "github.com/spdx/tools-golang/json"
	"github.com/spdx/tools-golang/spdx"
)

func TestReporterCanMakeReportFromPackage(t *testing.T) {
	pkg := &spdx.Package{
		FilesAnalyzed: true,
		Files: []*spdx.File{
			{FileSPDXIdentifier: "File0", LicenseConcluded: "MIT"},
			{FileSPDXIdentifier: "File1", LicenseConcluded: "NOASSERTION"},
			{FileSPDXIdentifier: "File2", LicenseConcluded: "MIT"},
			{FileSPDXIdentifier: "File3", LicenseConcluded: "MIT"},
			{FileSPDXIdentifier: "File4", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File5", LicenseConcluded: "NOASSERTION"},
			{FileSPDXIdentifier: "File6", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File7", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File8", LicenseConcluded: "MIT"},
			{FileSPDXIdentifier: "File9", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File10", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File11", LicenseConcluded: "NOASSERTION"},
		},
	}

	// what we want to get, as a buffer of bytes
	want := bytes.NewBufferString(`   9  License found
   3  License not found
  12  TOTAL

  5  GPL-2.0-only
  4  MIT
  9  TOTAL FOUND
`)

	// render as buffer of bytes
	var got bytes.Buffer
	err := Generate(pkg, &got)
	if err != nil {
		t.Errorf("Expected nil error, got %v", err)
	}

	// check that they match
	c := bytes.Compare(want.Bytes(), got.Bytes())
	if c != 0 {
		t.Errorf("Expected %v, got %v", want.String(), got.String())
	}
}

func TestReporterReturnsErrorIfPackageFilesNotAnalyzed(t *testing.T) {
	pkg := &spdx.Package{
		FilesAnalyzed: false,
	}

	// render as buffer of bytes
	var got bytes.Buffer
	err := Generate(pkg, &got)
	if err == nil {
		t.Errorf("Expected non-nil error, got nil")
	}
}

// ===== 2.3 Utility functions =====

func TestCanGetCountsOfLicenses(t *testing.T) {
	pkg := &spdx.Package{
		FilesAnalyzed: true,
		Files: []*spdx.File{
			{FileSPDXIdentifier: "File0", LicenseConcluded: "MIT"},
			{FileSPDXIdentifier: "File1", LicenseConcluded: "NOASSERTION"},
			{FileSPDXIdentifier: "File2", LicenseConcluded: "MIT"},
			{FileSPDXIdentifier: "File3", LicenseConcluded: "MIT"},
			{FileSPDXIdentifier: "File4", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File5", LicenseConcluded: "NOASSERTION"},
			{FileSPDXIdentifier: "File6", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File7", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File8", LicenseConcluded: "MIT"},
			{FileSPDXIdentifier: "File9", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File10", LicenseConcluded: "GPL-2.0-only"},
			{FileSPDXIdentifier: "File11", LicenseConcluded: "NOASSERTION"},
		},
	}

	totalFound, totalNotFound, foundCounts := countLicenses(pkg)
	if totalFound != 9 {
		t.Errorf("expected %v, got %v", 9, totalFound)
	}
	if totalNotFound != 3 {
		t.Errorf("expected %v, got %v", 3, totalNotFound)
	}
	if len(foundCounts) != 2 {
		t.Fatalf("expected %v, got %v", 2, len(foundCounts))
	}

	// foundCounts is a map of license ID to count of licenses
	// confirm that the results are as expected
	if foundCounts["GPL-2.0-only"] != 5 {
		t.Errorf("expected %v, got %v", 5, foundCounts["GPL-2.0-only"])
	}
	if foundCounts["MIT"] != 4 {
		t.Errorf("expected %v, got %v", 4, foundCounts["MIT"])
	}
}

func TestNilPackageReturnsZeroCountsOfLicenses(t *testing.T) {
	totalFound, totalNotFound, foundCounts := countLicenses(nil)
	if totalFound != 0 {
		t.Errorf("expected %v, got %v", 0, totalFound)
	}
	if totalNotFound != 0 {
		t.Errorf("expected %v, got %v", 0, totalNotFound)
	}
	if len(foundCounts) != 0 {
		t.Fatalf("expected %v, got %v", 0, len(foundCounts))
	}

	pkg := &spdx.Package{}
	totalFound, totalNotFound, foundCounts = countLicenses(pkg)
	if totalFound != 0 {
		t.Errorf("expected %v, got %v", 0, totalFound)
	}
	if totalNotFound != 0 {
		t.Errorf("expected %v, got %v", 0, totalNotFound)
	}
	if len(foundCounts) != 0 {
		t.Fatalf("expected %v, got %v", 0, len(foundCounts))
	}
}

// A Package whose Files slice contains a nil element (as json.Read produces
// for a `null` entry in a 2.3 document's "files" array) must not panic the
// reporter. Nil files are treated as absent, matching the handling in
// spdxlib and licensediff.
func TestReporterSkipsNilFilesFromParsedDocument(t *testing.T) {
	const docWithNullFile = `{
 "spdxVersion": "SPDX-2.3",
 "dataLicense": "CC0-1.0",
 "SPDXID": "SPDXRef-DOCUMENT",
 "name": "nil-file-report",
 "documentNamespace": "https://example.com/nil-file-report",
 "creationInfo": {"created": "2020-01-01T00:00:00Z", "creators": ["Tool: test"]},
 "packages": [
  {
   "name": "p",
   "SPDXID": "SPDXRef-Package",
   "downloadLocation": "NOASSERTION",
   "filesAnalyzed": true,
   "files": [
     null,
     {"fileName": "a", "SPDXID": "SPDXRef-File0", "licenseConcluded": "MIT"},
     {"fileName": "b", "SPDXID": "SPDXRef-File1", "licenseConcluded": "NOASSERTION"}
   ]
  }
 ]
}`

	doc, err := spdxjson.Read(strings.NewReader(docWithNullFile))
	if err != nil {
		t.Fatalf("json.Read returned an unexpected error: %v", err)
	}
	pkg := doc.Packages[0]
	if len(pkg.Files) != 3 || pkg.Files[0] != nil {
		t.Fatalf("expected a nil element in parsed Files, got %#v", pkg.Files)
	}

	// Count directly: one real license found, one NOASSERTION, nil ignored.
	totalFound, totalNotFound, foundCounts := countLicenses(pkg)
	if totalFound != 1 || totalNotFound != 1 {
		t.Fatalf("expected found=1 notFound=1, got found=%d notFound=%d", totalFound, totalNotFound)
	}
	if foundCounts["MIT"] != 1 {
		t.Fatalf("expected one MIT file, got %d", foundCounts["MIT"])
	}

	// Generate must not panic and must succeed.
	var b bytes.Buffer
	if err := Generate(pkg, &b); err != nil {
		t.Fatalf("Generate returned an unexpected error: %v", err)
	}
}
