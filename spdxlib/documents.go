// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later
package spdxlib

import (
	"fmt"

	"github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/spdx/v2/common"
)

// ValidateDocument returns an error if the Document is found to be invalid, or nil if the Document is valid.
// Currently, this only verifies that all Element IDs mentioned in Relationships exist in the Document as either a
// Package or an UnpackagedFile, or are the Document itself (SPDXRef-DOCUMENT), which is only accepted if the
// Document's own SPDXID is DOCUMENT.
func ValidateDocument(doc *spdx.Document) error {
	// cache a map of package IDs for quick lookups
	validElementIDs := make(map[common.ElementID]bool)
	for _, docPackage := range doc.Packages {
		if docPackage == nil {
			continue
		}
		validElementIDs[docPackage.PackageSPDXIdentifier] = true
	}

	for _, unpackagedFile := range doc.Files {
		if unpackagedFile == nil {
			continue
		}
		validElementIDs[unpackagedFile.FileSPDXIdentifier] = true
	}

	// add the Document element ID, but only if the document actually declares it
	documentID := common.MakeDocElementID("", "DOCUMENT").ElementRefID
	if doc.SPDXIdentifier == documentID {
		validElementIDs[documentID] = true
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
