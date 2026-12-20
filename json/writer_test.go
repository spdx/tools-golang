package json_test

import (
	"bytes"
	jsonenc "encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/spdx/tools-golang/json"
	"github.com/spdx/tools-golang/spdx/common"
	v2common "github.com/spdx/tools-golang/spdx/v2/common"
	"github.com/spdx/tools-golang/spdx/v2/v2_1"
	"github.com/spdx/tools-golang/spdx/v2/v2_2"
	spdx "github.com/spdx/tools-golang/spdx/v2/v2_3"
)

func Test_Write(t *testing.T) {
	tests := []struct {
		name   string
		doc    common.AnyDocument
		option []json.WriteOption
		want   string
	}{
		{
			name: "happy path",
			doc: spdx.Document{
				SPDXVersion:  "2.3",
				DocumentName: "test_doc",
			},
			want: `{"spdxVersion":"2.3","dataLicense":"","SPDXID":"SPDXRef-","name":"test_doc","documentNamespace":"","creationInfo":null}
`,
		},
		{
			name: "happy path with Indent option",
			doc: spdx.Document{
				SPDXVersion:  "2.3",
				DocumentName: "test_doc",
			},
			option: []json.WriteOption{json.Indent(" ")},
			want: `{
 "spdxVersion": "2.3",
 "dataLicense": "",
 "SPDXID": "SPDXRef-",
 "name": "test_doc",
 "documentNamespace": "",
 "creationInfo": null
}
`,
		},
		{
			name: "happy path with EscapeHTML==true option",
			doc: spdx.Document{
				SPDXVersion:  "2.3",
				DocumentName: "test_doc_>",
			},
			option: []json.WriteOption{json.EscapeHTML(true)},
			want:   "{\"spdxVersion\":\"2.3\",\"dataLicense\":\"\",\"SPDXID\":\"SPDXRef-\",\"name\":\"test_doc_\\u003e\",\"documentNamespace\":\"\",\"creationInfo\":null}\n",
		},
		{
			name: "happy path with EscapeHTML==false option",
			doc: spdx.Document{
				SPDXVersion:  "2.3",
				DocumentName: "test_doc_>",
			},
			option: []json.WriteOption{json.EscapeHTML(false)},
			want:   "{\"spdxVersion\":\"2.3\",\"dataLicense\":\"\",\"SPDXID\":\"SPDXRef-\",\"name\":\"test_doc_>\",\"documentNamespace\":\"\",\"creationInfo\":null}\n",
		},
		{
			name: "happy path with EscapeHTML==false option",
			doc: spdx.Document{
				SPDXVersion:  "2.3",
				DocumentName: "test_doc_>",
			},
			option: []json.WriteOption{json.EscapeHTML(false)},
			want:   "{\"spdxVersion\":\"2.3\",\"dataLicense\":\"\",\"SPDXID\":\"SPDXRef-\",\"name\":\"test_doc_>\",\"documentNamespace\":\"\",\"creationInfo\":null}\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			err := json.Write(tt.doc, buf, tt.option...)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, buf.String())
		})
	}
}

var (
	verificationCode = v2common.PackageVerificationCode{
		Value:         "d6a770ba38583ed4bb4525bd96e50461655d2758",
		ExcludedFiles: []string{"./package.spdx"},
	}
	licenseInfoFromFiles = []string{"GPL-2.0-only", "LicenseRef-1"}

	wantVerificationCode = map[string]interface{}{
		"packageVerificationCodeValue":         "d6a770ba38583ed4bb4525bd96e50461655d2758",
		"packageVerificationCodeExcludedFiles": []interface{}{"./package.spdx"},
	}
	wantLicenseInfoFromFiles = []interface{}{"GPL-2.0-only", "LicenseRef-1"}
)

// Packages whose files were not analyzed must be written without
// packageVerificationCode (7.9) and licenseInfoFromFiles (7.14), whichever
// version of the spec the document is for.
func Test_Write_UnanalyzedPackages(t *testing.T) {
	tests := []struct {
		name string
		doc  common.AnyDocument
	}{
		{
			name: "v2.1 document",
			doc: v2_1.Document{Packages: []*v2_1.Package{
				{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				nil,
			}},
		},
		{
			name: "v2.1 document pointer",
			doc: &v2_1.Document{Packages: []*v2_1.Package{
				{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				nil,
			}},
		},
		{
			name: "v2.2 document",
			doc: v2_2.Document{Packages: []*v2_2.Package{
				{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				nil,
			}},
		},
		{
			name: "v2.2 document pointer",
			doc: &v2_2.Document{Packages: []*v2_2.Package{
				{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				nil,
			}},
		},
		{
			name: "v2.3 document",
			doc: spdx.Document{Packages: []*spdx.Package{
				{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: &verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: &verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				nil,
			}},
		},
		{
			name: "v2.3 document pointer",
			doc: &spdx.Document{Packages: []*spdx.Package{
				{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: &verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: &verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
				nil,
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			require.NoError(t, json.Write(tt.doc, buf))

			var got struct {
				Packages []map[string]interface{} `json:"packages"`
			}
			require.NoError(t, jsonenc.Unmarshal(buf.Bytes(), &got))
			require.Len(t, got.Packages, 3)

			unanalyzed := got.Packages[0]
			assert.Equal(t, "unanalyzed", unanalyzed["name"])
			assert.NotContains(t, unanalyzed, "packageVerificationCode")
			assert.NotContains(t, unanalyzed, "licenseInfoFromFiles")

			analyzed := got.Packages[1]
			assert.Equal(t, "analyzed", analyzed["name"])
			assert.Equal(t, wantVerificationCode, analyzed["packageVerificationCode"])
			assert.Equal(t, wantLicenseInfoFromFiles, analyzed["licenseInfoFromFiles"])

			assert.Nil(t, got.Packages[2])
		})
	}
}

// Writing must not change the document that was passed in, so that it can be
// written again, in any format.
func Test_Write_DoesNotModifyDocument(t *testing.T) {
	tests := []struct {
		name   string
		newDoc func() common.AnyDocument
	}{
		{
			name: "v2.1 document pointer",
			newDoc: func() common.AnyDocument {
				return &v2_1.Document{Packages: []*v2_1.Package{
					{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
					{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
					nil,
				}}
			},
		},
		{
			name: "v2.2 document pointer",
			newDoc: func() common.AnyDocument {
				return &v2_2.Document{Packages: []*v2_2.Package{
					{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
					{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
					nil,
				}}
			},
		},
		{
			name: "v2.3 document",
			newDoc: func() common.AnyDocument {
				return spdx.Document{Packages: []*spdx.Package{
					{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: &verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
					{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: &verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
					nil,
				}}
			},
		},
		{
			name: "v2.3 document pointer",
			newDoc: func() common.AnyDocument {
				return &spdx.Document{Packages: []*spdx.Package{
					{PackageName: "unanalyzed", FilesAnalyzed: false, PackageVerificationCode: &verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
					{PackageName: "analyzed", FilesAnalyzed: true, PackageVerificationCode: &verificationCode, PackageLicenseInfoFromFiles: licenseInfoFromFiles},
					nil,
				}}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := tt.newDoc()
			want := tt.newDoc()

			require.NoError(t, json.Write(doc, new(bytes.Buffer)))
			assert.Equal(t, want, doc)
		})
	}
}

func Test_Write_OtherDocuments(t *testing.T) {
	tests := []struct {
		name string
		doc  common.AnyDocument
		want string
	}{
		{
			name: "nil document pointer",
			doc:  (*spdx.Document)(nil),
			want: "null\n",
		},
		{
			name: "document of another type",
			doc:  map[string]interface{}{"packages": []interface{}{map[string]interface{}{"filesAnalyzed": false}}},
			want: "{\"packages\":[{\"filesAnalyzed\":false}]}\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			require.NoError(t, json.Write(tt.doc, buf))
			assert.Equal(t, tt.want, buf.String())
		})
	}
}
