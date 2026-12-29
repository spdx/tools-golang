// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package spdxlib

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/spdx/v2/common"
	"github.com/spdx/tools-golang/spdx/v2/v2_1"
	"github.com/spdx/tools-golang/spdx/v2/v2_2"
	"github.com/spdx/tools-golang/spdx/v2/v2_3"
)

// cpe23Attribute matches one attribute of a CPE 2.3 formatted string, as given in the SPDX annex on external repository identifiers.
const cpe23Attribute = `(((\?*|\*?)([a-zA-Z0-9\-._]|(\\[\\\*?!"#$%&'()+,/:;<=>@\[\]^` + "`" + `{|}~]))+(\?*|\*?))|[\*\-])`

// Locator formats from the SPDX annex on external repository identifiers
// (Appendix VI in SPDX 2.1, Annex F in SPDX 2.2 and 2.3).
var (
	cpe22Locator = regexp.MustCompile(`^[c][pP][eE]:/[AHOaho]?(:[A-Za-z0-9._\-~%]*){0,6}$`)
	cpe23Locator = regexp.MustCompile(`^cpe:2\.3:[aho*\-](:` + cpe23Attribute + `){5}` +
		`(:(([a-zA-Z]{2,3}(-([a-zA-Z]{2}|[0-9]{3}))?)|[*\-]))(:` + cpe23Attribute + `){4}$`)

	// advisory, fix and url locators are URLs as defined by RFC 1738.
	urlLocator = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*:\S+$`)
	// swid locators are URIs using the swid scheme.
	swidLocator = regexp.MustCompile(`^swid:\S+$`)
	// SWHIDs use lowercase hex digits.
	swhLocator = regexp.MustCompile(`^swh:1:(cnt|dir|rev|rel|snp):[0-9a-f]{40}$`)
	// gitoid hash values are lowercase hexadecimal strings.
	gitoidLocator = regexp.MustCompile(`^gitoid:(blob|tree|commit|tag):(sha1:[0-9a-f]{40}|sha256:[0-9a-f]{64})$`)

	mavenLocator = regexp.MustCompile(`^[^:]+:[^:]+(:[^:]+)?$`)
	npmLocator   = regexp.MustCompile(`^[^@]+@[^@]+$`)
	nugetLocator = regexp.MustCompile(`^[^/]+/[^/]+$`)
	bowerLocator = regexp.MustCompile(`^[^#]+#[^#]+$`)
	// The SPDX annex gives the purl format as scheme:type/namespace/name@version?qualifiers#subpath.
	purlLocator = regexp.MustCompile(`^pkg:.+(/.+)?/.+(@.+)?(\?.+)?(#.+)?$`)
)

// externalRefLocators lists, for each SPDX version, the categories that version
// defines and, for each category, the locator format of every type the annex
// lists for it.
var externalRefLocators = map[string]map[string]map[string]*regexp.Regexp{
	v2_1.Version: {
		common.CategorySecurity: {
			common.TypeSecurityCPE22Type: cpe22Locator,
			common.TypeSecurityCPE23Type: cpe23Locator,
		},
		common.CategoryPackageManager: {
			common.TypePackageManagerMavenCentral: mavenLocator,
			common.TypePackageManagerNpm:          npmLocator,
			common.TypePackageManagerNuGet:        nugetLocator,
			common.TypePackageManagerBower:        bowerLocator,
		},
		common.CategoryOther: nil,
	},
	v2_2.Version: {
		common.CategorySecurity: {
			common.TypeSecurityCPE22Type: cpe22Locator,
			common.TypeSecurityCPE23Type: cpe23Locator,
		},
		common.CategoryPackageManager: {
			common.TypePackageManagerMavenCentral: mavenLocator,
			common.TypePackageManagerNpm:          npmLocator,
			common.TypePackageManagerNuGet:        nugetLocator,
			common.TypePackageManagerBower:        bowerLocator,
			common.TypePackageManagerPURL:         purlLocator,
		},
		common.CategoryPersistentId: {
			common.TypePersistentIdSwh: swhLocator,
		},
		common.CategoryOther: nil,
	},
	v2_3.Version: {
		common.CategorySecurity: {
			common.TypeSecurityCPE22Type: cpe22Locator,
			common.TypeSecurityCPE23Type: cpe23Locator,
			common.TypeSecurityAdvisory:  urlLocator,
			common.TypeSecurityFix:       urlLocator,
			common.TypeSecurityUrl:       urlLocator,
			common.TypeSecuritySwid:      swidLocator,
		},
		common.CategoryPackageManager: {
			common.TypePackageManagerMavenCentral: mavenLocator,
			common.TypePackageManagerNpm:          npmLocator,
			common.TypePackageManagerNuGet:        nugetLocator,
			common.TypePackageManagerBower:        bowerLocator,
			common.TypePackageManagerPURL:         purlLocator,
		},
		common.CategoryPersistentId: {
			common.TypePersistentIdSwh:    swhLocator,
			common.TypePersistentIdGitoid: gitoidLocator,
		},
		common.CategoryOther: nil,
	},
}

// ValidateExternalReferences returns an error if a package external reference in
// the Document breaks the rules of the SPDX annex on external repository
// identifiers for the Document's SPDX version (2.1, 2.2 or 2.3): the category
// must be one the version defines, locators of the types the annex lists must
// match the listed format, and locators in category OTHER must not contain
// spaces. Types the annex does not list are not rejected, since new types can
// be added. ValidateDocument does not call this function.
func ValidateExternalReferences(doc *spdx.Document) error {
	if doc == nil {
		return fmt.Errorf("cannot validate external references of a nil document")
	}

	categories, ok := externalRefLocators[doc.SPDXVersion]
	if !ok {
		return fmt.Errorf("cannot validate external references for SPDX version %q", doc.SPDXVersion)
	}

	for _, pkg := range doc.Packages {
		if pkg == nil {
			continue
		}
		for _, ref := range pkg.PackageExternalReferences {
			if ref == nil {
				continue
			}

			// Accept PACKAGE_MANAGER and PERSISTENT_ID as well, as the JSON reader does.
			category := strings.ReplaceAll(ref.Category, "_", "-")
			locators, ok := categories[category]
			if !ok {
				return fmt.Errorf("package %s: invalid external reference category %q for %s", pkg.PackageSPDXIdentifier, ref.Category, doc.SPDXVersion)
			}
			if category == common.CategoryOther && strings.Contains(ref.Locator, " ") {
				return fmt.Errorf("package %s: locator %q in category OTHER must not contain spaces", pkg.PackageSPDXIdentifier, ref.Locator)
			}
			if locator, ok := locators[ref.RefType]; ok && !locator.MatchString(ref.Locator) {
				return fmt.Errorf("package %s: locator %q of type %s does not match the format %s", pkg.PackageSPDXIdentifier, ref.Locator, ref.RefType, locator.String())
			}
		}
	}

	return nil
}
