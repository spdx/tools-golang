// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package spdxlib

import (
	"strings"
	"testing"

	"github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/spdx/v2/v2_1"
	"github.com/spdx/tools-golang/spdx/v2/v2_2"
	"github.com/spdx/tools-golang/spdx/v2/v2_3"
)

func docWithRef(version, category, refType, locator string) *spdx.Document {
	return &spdx.Document{
		SPDXVersion: version,
		Packages: []*spdx.Package{
			{
				PackageSPDXIdentifier: "Package1",
				PackageExternalReferences: []*spdx.PackageExternalReference{
					{Category: category, RefType: refType, Locator: locator},
				},
			},
		},
	}
}

func TestValidateExternalReferences(t *testing.T) {
	const (
		v21 = v2_1.Version
		v22 = v2_2.Version
		v23 = v2_3.Version
	)

	tests := []struct {
		name     string
		version  string
		category string
		refType  string
		locator  string
		wantErr  string // substring of the expected error; empty means valid
	}{
		// SECURITY: cpe22Type
		{"cpe22 example", v23, "SECURITY", "cpe22Type", "cpe:/o:canonical:ubuntu_linux:10.04:-:lts", ""},
		{"cpe22 uppercase cpe and part", v22, "SECURITY", "cpe22Type", "cPE:/A:vendor:product", ""},
		{"cpe22 bare", v21, "SECURITY", "cpe22Type", "cpe:/", ""},
		{"cpe22 uppercase c", v23, "SECURITY", "cpe22Type", "Cpe:/o:canonical:ubuntu_linux", "does not match"},
		{"cpe22 invalid part", v23, "SECURITY", "cpe22Type", "cpe:/x:canonical", "does not match"},
		{"cpe22 too many components", v23, "SECURITY", "cpe22Type", "cpe:/a:1:2:3:4:5:6:7", "does not match"},
		{"cpe22 space", v23, "SECURITY", "cpe22Type", "cpe:/a:foo bar", "does not match"},

		// SECURITY: cpe23Type
		{"cpe23 example", v23, "SECURITY", "cpe23Type", "cpe:2.3:a:pivotal_software:spring_framework:4.1.0:*:*:*:*:*:*:*", ""},
		{"cpe23 annex example", v22, "SECURITY", "cpe23Type", "cpe:2.3:o:canonical:ubuntu_linux:10.04:-:lts:*:*:*:*:*", ""},
		{"cpe23 wildcards in attribute", v23, "SECURITY", "cpe23Type", "cpe:2.3:a:vendor:prod*:1.?:*:*:*:*:*:*:*", ""},
		{"cpe23 escaped characters", v23, "SECURITY", "cpe23Type", `cpe:2.3:a:vendor:prod\!uct:1.0:*:*:*:*:*:*:*`, ""},
		{"cpe23 language with region", v23, "SECURITY", "cpe23Type", "cpe:2.3:a:vendor:product:1.0:*:*:*:en-US:*:*:*", ""},
		{"cpe23 missing components", v23, "SECURITY", "cpe23Type", "cpe:2.3:a:vendor:product", "does not match"},
		{"cpe23 wrong part", v23, "SECURITY", "cpe23Type", "cpe:2.3:x:vendor:product:1.0:*:*:*:*:*:*:*", "does not match"},
		{"cpe23 unescaped special character", v23, "SECURITY", "cpe23Type", "cpe:2.3:a:vendor:pro duct:1.0:*:*:*:*:*:*:*", "does not match"},
		{"cpe23 uri binding form", v21, "SECURITY", "cpe23Type", "cpe:/a:vendor:product:1.0", "does not match"},

		// SECURITY types added in SPDX 2.3
		{"advisory url", v23, "SECURITY", "advisory", "https://nvd.nist.gov/vuln/detail/CVE-2020-28498", ""},
		{"fix url", v23, "SECURITY", "fix", "https://github.com/indutny/elliptic/commit/441b7428", ""},
		{"url", v23, "SECURITY", "url", "http://example.com/security", ""},
		{"advisory without scheme", v23, "SECURITY", "advisory", "nvd.nist.gov/vuln/detail/CVE-2020-28498", "does not match"},
		{"fix with space", v23, "SECURITY", "fix", "https://example.com/a b", "does not match"},
		{"swid", v23, "SECURITY", "swid", "swid:2df9de35-0aff-4a86-ace6-f7dddd1ade4c", ""},
		{"swid wrong scheme", v23, "SECURITY", "swid", "https://example.com/tag", "does not match"},
		{"advisory in 2.2 is not a listed type", v22, "SECURITY", "advisory", "not a url", ""},
		{"swid in 2.1 is not a listed type", v21, "SECURITY", "swid", "not a uri", ""},

		// PACKAGE-MANAGER
		{"maven with version", v23, "PACKAGE-MANAGER", "maven-central", "org.apache.tomcat:tomcat:9.0.0.M4", ""},
		{"maven without version", v21, "PACKAGE-MANAGER", "maven-central", "org.apache.tomcat:tomcat", ""},
		{"maven missing artifact", v23, "PACKAGE-MANAGER", "maven-central", "org.apache.tomcat", "does not match"},
		{"maven too many parts", v22, "PACKAGE-MANAGER", "maven-central", "a:b:c:d", "does not match"},
		{"npm", v23, "PACKAGE-MANAGER", "npm", "http-server@0.3.0", ""},
		{"npm scoped", v22, "PACKAGE-MANAGER", "npm", "@scope/name@1.0.0", "does not match"},
		{"npm missing version", v23, "PACKAGE-MANAGER", "npm", "not-a-valid-npm-locator", "does not match"},
		{"nuget", v23, "PACKAGE-MANAGER", "nuget", "Microsoft.AspNet.MVC/5.0.0", ""},
		{"nuget missing version", v21, "PACKAGE-MANAGER", "nuget", "Microsoft.AspNet.MVC", "does not match"},
		{"bower", v23, "PACKAGE-MANAGER", "bower", "modernizr#2.6.2", ""},
		{"bower missing version", v22, "PACKAGE-MANAGER", "bower", "modernizr", "does not match"},
		{"purl example", v23, "PACKAGE-MANAGER", "purl", "pkg:maven/org.apache.jena/apache-jena@3.12.0", ""},
		{"purl annex example", v22, "PACKAGE-MANAGER", "purl", "pkg:docker/debian@sha256:2f04d3d33b6027bb74ecc81397abe780649ec89f1a2af18d7022737d0482cefe", ""},
		{"purl with qualifiers and subpath", v23, "PACKAGE-MANAGER", "purl", "pkg:deb/debian/curl@7.50.3-1?arch=i386&distro=jessie#src", ""},
		{"purl without namespace", v23, "PACKAGE-MANAGER", "purl", "pkg:npm/foobar@12.3.1", ""},
		{"purl wrong scheme", v23, "PACKAGE-MANAGER", "purl", "purl:npm/foobar@12.3.1", "does not match"},
		{"purl missing name", v22, "PACKAGE-MANAGER", "purl", "pkg:npm", "does not match"},
		{"purl in 2.1 is not a listed type", v21, "PACKAGE-MANAGER", "purl", "not-a-purl", ""},
		{"underscore category spelling", v23, "PACKAGE_MANAGER", "npm", "no-version", "does not match"},

		// PERSISTENT-ID
		{"swh content", v23, "PERSISTENT-ID", "swh", "swh:1:cnt:94a9ed024d3859793618152ea559a168bbcbb5e2", ""},
		{"swh snapshot", v22, "PERSISTENT-ID", "swh", "swh:1:snp:c7c108084bc0bf3d81436bf980b46e98bd338453", ""},
		{"swh underscore category spelling", v22, "PERSISTENT_ID", "swh", "swh:1:dir:d198bc9d7a6bcf6db04f476d29314f157507d505", ""},
		{"swh uppercase hex", v23, "PERSISTENT-ID", "swh", "swh:1:cnt:94A9ED024D3859793618152EA559A168BBCBB5E2", "does not match"},
		{"swh unknown object type", v23, "PERSISTENT-ID", "swh", "swh:1:foo:94a9ed024d3859793618152ea559a168bbcbb5e2", "does not match"},
		{"swh short hash", v22, "PERSISTENT-ID", "swh", "swh:1:rev:94a9ed02", "does not match"},
		{"swh with qualifiers", v23, "PERSISTENT-ID", "swh", "swh:1:cnt:94a9ed024d3859793618152ea559a168bbcbb5e2;origin=https://example.com", "does not match"},
		{"persistent id in 2.1", v21, "PERSISTENT-ID", "swh", "swh:1:cnt:94a9ed024d3859793618152ea559a168bbcbb5e2", "invalid external reference category"},
		{"gitoid sha1", v23, "PERSISTENT-ID", "gitoid", "gitoid:blob:sha1:261eeb9e9f8b2b4b0d119366dda99c6fd7d35c64", ""},
		{"gitoid sha256", v23, "PERSISTENT-ID", "gitoid", "gitoid:blob:sha256:3557f7eb43c621c71483743d4b37059bb80933e7f71277c0c3b3846159d1f61c", ""},
		{"gitoid uppercase hex", v23, "PERSISTENT-ID", "gitoid", "gitoid:commit:sha1:261EEB9E9F8B2B4B0D119366DDA99C6FD7D35C64", "does not match"},
		{"gitoid wrong object type", v23, "PERSISTENT-ID", "gitoid", "gitoid:file:sha1:261eeb9e9f8b2b4b0d119366dda99c6fd7d35c64", "does not match"},
		{"gitoid sha1 with sha256 length", v23, "PERSISTENT-ID", "gitoid", "gitoid:blob:sha1:3557f7eb43c621c71483743d4b37059bb80933e7f71277c0c3b3846159d1f61c", "does not match"},
		{"gitoid in 2.2 is not a listed type", v22, "PERSISTENT-ID", "gitoid", "gitoid:whatever", ""},

		// OTHER
		{"other without spaces", v23, "OTHER", "my-type", "some-locator:value", ""},
		{"other with spaces", v23, "OTHER", "some-type", "locator with spaces", "must not contain spaces"},
		{"other with spaces in 2.1", v21, "OTHER", "some-type", "locator with spaces", "must not contain spaces"},
		{"other with tab", v22, "OTHER", "some-type", "locator\twith-tab", ""},

		// categories and types
		{"unknown category", v23, "SOMETHING", "npm", "a@1", "invalid external reference category"},
		{"lowercase category", v23, "security", "cpe23Type", "bad", "invalid external reference category"},
		{"unlisted type in known category", v23, "PACKAGE-MANAGER", "cargo", "anything goes here", ""},
		{"empty locator for listed type", v23, "PACKAGE-MANAGER", "npm", "", "does not match"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateExternalReferences(docWithRef(tt.version, tt.category, tt.refType, tt.locator))
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got: %v", tt.wantErr, err)
			}
			if !strings.Contains(err.Error(), "Package1") && !strings.Contains(tt.wantErr, "category") {
				t.Errorf("expected error to name the package, got: %v", err)
			}
		})
	}
}

func TestValidateExternalReferencesDocumentLevel(t *testing.T) {
	if err := ValidateExternalReferences(nil); err == nil {
		t.Error("expected error for nil document, got nil")
	}

	if err := ValidateExternalReferences(&spdx.Document{SPDXVersion: "SPDX-3.0"}); err == nil {
		t.Error("expected error for unsupported SPDX version, got nil")
	}

	// nil packages and nil references are skipped
	doc := &spdx.Document{
		SPDXVersion: v2_3.Version,
		Packages: []*spdx.Package{
			nil,
			{PackageSPDXIdentifier: "Package2", PackageExternalReferences: []*spdx.PackageExternalReference{nil}},
		},
	}
	if err := ValidateExternalReferences(doc); err != nil {
		t.Errorf("expected nil entries to be skipped, got: %v", err)
	}

	// the first invalid reference is reported, naming its package
	doc = &spdx.Document{
		SPDXVersion: v2_3.Version,
		Packages: []*spdx.Package{
			{
				PackageSPDXIdentifier: "Good",
				PackageExternalReferences: []*spdx.PackageExternalReference{
					{Category: "PACKAGE-MANAGER", RefType: "npm", Locator: "ok@1.0.0"},
				},
			},
			{
				PackageSPDXIdentifier: "Bad",
				PackageExternalReferences: []*spdx.PackageExternalReference{
					{Category: "PACKAGE-MANAGER", RefType: "bower", Locator: "no-version"},
				},
			},
		},
	}
	err := ValidateExternalReferences(doc)
	if err == nil || !strings.Contains(err.Error(), "package Bad:") {
		t.Errorf("expected error naming package Bad, got: %v", err)
	}

	// ValidateDocument keeps its documented scope and ignores external references
	if err := ValidateDocument(docWithRef(v2_3.Version, "PACKAGE-MANAGER", "npm", "not-a-valid-npm-locator")); err != nil {
		t.Errorf("expected ValidateDocument to ignore external references, got: %v", err)
	}
}
