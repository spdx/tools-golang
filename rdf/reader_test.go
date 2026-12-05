// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package rdf

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/spdx/tools-golang/json"
	"github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/tagvalue"
)

func Test_Read(t *testing.T) {
	fileName := "../examples/sample-docs/rdf/SPDXRdfExample-v2.2.spdx.rdf"

	file, err := os.Open(fileName)
	if err != nil {
		panic(fmt.Errorf("error opening File: %s", err))
	}

	got, err := Read(file)
	if err != nil {
		t.Errorf("rdf.Read() error = %v", err)
		return
	}

	assert.IsType(t, &spdx.Document{}, got)
}

func TestReadFileTypesUsesCanonicalSpecValues(t *testing.T) {
	fileTypes := []string{
		"APPLICATION",
		"ARCHIVE",
		"AUDIO",
		"BINARY",
		"DOCUMENTATION",
		"IMAGE",
		"OTHER",
		"SOURCE",
		"SPDX",
		"TEXT",
		"VIDEO",
	}

	for _, version := range []string{"SPDX-2.2", "SPDX-2.3"} {
		t.Run(version, func(t *testing.T) {
			var typeElements strings.Builder
			for _, fileType := range fileTypes {
				fmt.Fprintf(
					&typeElements,
					"\n\t\t\t\t\t\t\t<spdx:fileType rdf:resource=\"http://spdx.org/rdf/terms#fileType_%s\"/>",
					strings.ToLower(fileType),
				)
			}

			input := fmt.Sprintf(`<rdf:RDF
	xmlns:spdx="http://spdx.org/rdf/terms#"
	xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
	<spdx:SpdxDocument rdf:about="http://example.com/file-types#SPDXRef-DOCUMENT">
		<spdx:specVersion>%s</spdx:specVersion>
		<spdx:dataLicense rdf:resource="http://spdx.org/licenses/CC0-1.0"/>
		<spdx:name>file types</spdx:name>
		<spdx:creationInfo>
			<spdx:CreationInfo>
				<spdx:creator>Tool: file-types-test</spdx:creator>
				<spdx:created>2026-01-02T03:04:05Z</spdx:created>
			</spdx:CreationInfo>
		</spdx:creationInfo>
		<spdx:relationship>
			<spdx:Relationship>
				<spdx:relationshipType rdf:resource="http://spdx.org/rdf/terms#relationshipType_describes"/>
				<spdx:relatedSpdxElement>
					<spdx:File rdf:about="http://example.com/file-types#SPDXRef-File">
						<spdx:fileName>file.txt</spdx:fileName>%s
						<spdx:checksum>
							<spdx:Checksum>
								<spdx:algorithm rdf:resource="http://spdx.org/rdf/terms#checksumAlgorithm_sha1"/>
								<spdx:checksumValue>0a3a0e1ab72b7c132f5021c538a7a3ea6d539bcd</spdx:checksumValue>
							</spdx:Checksum>
						</spdx:checksum>
						<spdx:licenseConcluded rdf:resource="http://spdx.org/rdf/terms#noassertion"/>
						<spdx:licenseInfoInFile rdf:resource="http://spdx.org/rdf/terms#noassertion"/>
						<spdx:copyrightText>NONE</spdx:copyrightText>
					</spdx:File>
				</spdx:relatedSpdxElement>
			</spdx:Relationship>
		</spdx:relationship>
		<spdx:relationship>
			<spdx:Relationship>
				<spdx:relationshipType rdf:resource="http://spdx.org/rdf/terms#relationshipType_describes"/>
				<spdx:relatedSpdxElement>
					<spdx:File rdf:about="http://example.com/file-types#SPDXRef-FileWithoutType">
						<spdx:fileName>without-type.txt</spdx:fileName>
						<spdx:checksum>
							<spdx:Checksum>
								<spdx:algorithm rdf:resource="http://spdx.org/rdf/terms#checksumAlgorithm_sha1"/>
								<spdx:checksumValue>0a3a0e1ab72b7c132f5021c538a7a3ea6d539bcd</spdx:checksumValue>
							</spdx:Checksum>
						</spdx:checksum>
						<spdx:licenseConcluded rdf:resource="http://spdx.org/rdf/terms#noassertion"/>
						<spdx:licenseInfoInFile rdf:resource="http://spdx.org/rdf/terms#noassertion"/>
						<spdx:copyrightText>NONE</spdx:copyrightText>
					</spdx:File>
				</spdx:relatedSpdxElement>
			</spdx:Relationship>
		</spdx:relationship>
	</spdx:SpdxDocument>
</rdf:RDF>`, version, typeElements.String())

			doc, err := Read(strings.NewReader(input))
			if !assert.NoError(t, err) {
				return
			}
			if !assert.Len(t, doc.Files, 2) {
				return
			}

			filesByName := map[string][]string{}
			for _, file := range doc.Files {
				filesByName[file.FileName] = file.FileTypes
			}
			assert.ElementsMatch(t, fileTypes, filesByName["file.txt"])
			assert.Empty(t, filesByName["without-type.txt"])

			var jsonOutput bytes.Buffer
			if assert.NoError(t, json.Write(doc, &jsonOutput)) {
				for _, fileType := range fileTypes {
					assert.Contains(t, jsonOutput.String(), `"`+fileType+`"`)
				}
			}

			var tagvalueOutput bytes.Buffer
			if assert.NoError(t, tagvalue.Write(doc, &tagvalueOutput)) {
				for _, fileType := range fileTypes {
					assert.Contains(t, tagvalueOutput.String(), "FileType: "+fileType+"\n")
				}
			}
		})
	}
}
