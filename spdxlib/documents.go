// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later
package spdxlib

import (
	"fmt"

	"github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/spdx/v2/common"
)

// ValidateDocument returns an error if the Document is found to be invalid, or nil if the Document is valid.
// Currently, this verifies that package and unpackaged file IDs are unique and do not reuse the reserved document ID,
// and that all Element IDs mentioned in Relationships exist in the Document as either a Package or an UnpackagedFile.
func ValidateDocument(doc *spdx.Document) error {
	// cache element IDs for quick lookups, reserving the Document element ID
	validElementIDs := map[common.ElementID]bool{
		common.MakeDocElementID("", "DOCUMENT").ElementRefID: true,
	}
	for _, docPackage := range doc.Packages {
		if docPackage == nil {
			continue
		}
		if validElementIDs[docPackage.PackageSPDXIdentifier] {
			return fmt.Errorf("duplicate SPDX identifier %q", docPackage.PackageSPDXIdentifier)
		}
		validElementIDs[docPackage.PackageSPDXIdentifier] = true
	}

	for _, unpackagedFile := range doc.Files {
		if unpackagedFile == nil {
			continue
		}
		if validElementIDs[unpackagedFile.FileSPDXIdentifier] {
			return fmt.Errorf("duplicate SPDX identifier %q", unpackagedFile.FileSPDXIdentifier)
		}
		validElementIDs[unpackagedFile.FileSPDXIdentifier] = true
	}

	for _, relationship := range doc.Relationships {
		if relationship == nil {
			continue
		}

		// The left side must always resolve to a defined element. NONE and
		// NOASSERTION are only permitted on the right side (SPDX 2.3 section
		// 11.1), so a special value here is invalid.
		if relationship.RefA.SpecialID != "" {
			return fmt.Errorf("%s is not allowed on the left side of a relationship", relationship.RefA.SpecialID)
		}
		if !validElementIDs[relationship.RefA.ElementRefID] {
			return fmt.Errorf("%s used in relationship but no such package exists", string(relationship.RefA.ElementRefID))
		}

		// The right side may be a defined element or one of the permitted
		// special values NONE or NOASSERTION.
		if relationship.RefB.SpecialID != "" {
			if relationship.RefB.SpecialID != "NONE" && relationship.RefB.SpecialID != "NOASSERTION" {
				return fmt.Errorf("%s is not a valid relationship reference", relationship.RefB.SpecialID)
			}
		} else if !validElementIDs[relationship.RefB.ElementRefID] {
			return fmt.Errorf("%s used in relationship but no such package exists", string(relationship.RefB.ElementRefID))
		}
	}

	return nil
}
