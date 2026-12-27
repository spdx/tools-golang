// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later
package spdxlib

import (
	"fmt"
	"regexp"

	"github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/spdx/v2/common"
)

// SPDX 2.3 sections 6.6 and 11.1 allow '+' in a document reference
// identifier but not in an element identifier.
var (
	documentRefIDPattern = regexp.MustCompile(`^[a-zA-Z0-9.+-]+$`)
	elementRefIDPattern  = regexp.MustCompile(`^[a-zA-Z0-9.-]+$`)
)

// ValidateDocument checks that local relationship endpoints refer to the
// document, a package or an unpackaged file. For external endpoints, it checks
// the identifiers and the local declaration without loading the other document.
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

	// add the Document element ID
	validElementIDs[common.MakeDocElementID("", "DOCUMENT").ElementRefID] = true

	externalDocs := make(map[common.DocumentID]int, len(doc.ExternalDocumentReferences))
	for _, ref := range doc.ExternalDocumentReferences {
		externalDocs[ref.DocumentRefID]++
	}

	checkElement := func(ref common.DocElementID) error {
		if ref.DocumentRefID == "" {
			if !validElementIDs[ref.ElementRefID] {
				return fmt.Errorf("%s used in relationship but no such package exists", ref.ElementRefID)
			}
			return nil
		}
		if !documentRefIDPattern.MatchString(string(ref.DocumentRefID)) ||
			!elementRefIDPattern.MatchString(string(ref.ElementRefID)) {
			return fmt.Errorf("invalid external relationship reference %q", common.RenderDocElementID(ref))
		}
		switch externalDocs[ref.DocumentRefID] {
		case 0:
			return fmt.Errorf("%s refers to an undeclared external document", common.RenderDocElementID(ref))
		case 1:
			return nil
		default:
			return fmt.Errorf("%s matches multiple external document declarations", common.RenderDocElementID(ref))
		}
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
		if err := checkElement(relationship.RefA); err != nil {
			return err
		}

		// The right side may be a defined element or one of the permitted
		// special values NONE or NOASSERTION.
		if relationship.RefB.SpecialID != "" {
			if relationship.RefB.SpecialID != "NONE" && relationship.RefB.SpecialID != "NOASSERTION" {
				return fmt.Errorf("%s is not a valid relationship reference", relationship.RefB.SpecialID)
			}
		} else if err := checkElement(relationship.RefB); err != nil {
			return err
		}
	}

	return nil
}
