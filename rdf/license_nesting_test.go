// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package rdf

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// nestedLicenseDoc has one file whose concluded license is an AND of two OR sets.
func nestedLicenseDoc(version string) string {
	set := func(a, b string) string {
		return fmt.Sprintf(`<spdx:member><spdx:DisjunctiveLicenseSet>
            <spdx:member rdf:resource="http://spdx.org/licenses/%s"/>
            <spdx:member rdf:resource="http://spdx.org/licenses/%s"/>
          </spdx:DisjunctiveLicenseSet></spdx:member>`, a, b)
	}
	return fmt.Sprintf(`<rdf:RDF
    xmlns:spdx="http://spdx.org/rdf/terms#"
    xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"
    xmlns="http://example.com/doc#">
  <spdx:SpdxDocument rdf:about="http://example.com/doc#SPDXRef-DOCUMENT">
    <spdx:specVersion>SPDX-%s</spdx:specVersion>
    <spdx:name>nested</spdx:name>
    <spdx:dataLicense rdf:resource="http://spdx.org/licenses/CC0-1.0"/>
    <spdx:creationInfo>
      <spdx:CreationInfo>
        <spdx:created>2026-01-01T00:00:00Z</spdx:created>
        <spdx:creator>Tool: test</spdx:creator>
      </spdx:CreationInfo>
    </spdx:creationInfo>
    <spdx:relationship>
      <spdx:Relationship>
        <spdx:relationshipType rdf:resource="http://spdx.org/rdf/terms#relationshipType_describes"/>
        <spdx:relatedSpdxElement>
          <spdx:File rdf:about="http://example.com/doc#SPDXRef-File">
            <spdx:fileName>./a.c</spdx:fileName>
            <spdx:copyrightText>NONE</spdx:copyrightText>
            <spdx:licenseInfoInFile rdf:resource="http://spdx.org/rdf/terms#noassertion"/>
            <spdx:checksum>
              <spdx:Checksum>
                <spdx:checksumValue>2fd4e1c67a2d28fced849ee1bb76e7391b93eb12</spdx:checksumValue>
                <spdx:algorithm rdf:resource="http://spdx.org/rdf/terms#checksumAlgorithm_sha1"/>
              </spdx:Checksum>
            </spdx:checksum>
            <spdx:licenseConcluded>
              <spdx:ConjunctiveLicenseSet>
                %s
                %s
              </spdx:ConjunctiveLicenseSet>
            </spdx:licenseConcluded>
          </spdx:File>
        </spdx:relatedSpdxElement>
      </spdx:Relationship>
    </spdx:relationship>
  </spdx:SpdxDocument>
</rdf:RDF>`, version, set("MIT", "Apache-2.0"), set("BSD-3-Clause", "ISC"))
}

// groups splits "(A OR B) AND (C OR D)" into {{A,B},{C,D}}, ignoring the order of
// the groups and of the members within them, which RDF does not define.
func groups(t *testing.T, license string) [][]string {
	t.Helper()
	var out [][]string
	for _, group := range strings.Split(license, " AND ") {
		require.True(t, strings.HasPrefix(group, "(") && strings.HasSuffix(group, ")"),
			"group %q is not bracketed in %q", group, license)
		members := strings.Split(strings.Trim(group, "()"), " OR ")
		sort.Strings(members)
		out = append(out, members)
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	return out
}

func Test_ReadNestedLicenseSets(t *testing.T) {
	want := [][]string{{"Apache-2.0", "MIT"}, {"BSD-3-Clause", "ISC"}}
	for _, version := range []string{"2.2", "2.3"} {
		t.Run(version, func(t *testing.T) {
			// Triples are unordered, so read repeatedly to see more than one ordering.
			for i := 0; i < 50; i++ {
				doc, err := Read(strings.NewReader(nestedLicenseDoc(version)))
				require.NoError(t, err)
				require.Len(t, doc.Files, 1)
				require.Equal(t, want, groups(t, doc.Files[0].LicenseConcluded))
			}
		})
	}
}
