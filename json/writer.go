// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package json

import (
	"encoding/json"
	"io"

	"github.com/spdx/tools-golang/spdx/common"
	v2common "github.com/spdx/tools-golang/spdx/v2/common"
	"github.com/spdx/tools-golang/spdx/v2/v2_1"
	"github.com/spdx/tools-golang/spdx/v2/v2_2"
	"github.com/spdx/tools-golang/spdx/v2/v2_3"
)

type WriteOption func(*json.Encoder)

func Indent(indent string) WriteOption {
	return func(e *json.Encoder) {
		e.SetIndent("", indent)
	}
}

func EscapeHTML(escape bool) WriteOption {
	return func(e *json.Encoder) {
		e.SetEscapeHTML(escape)
	}
}

// Write takes an SPDX Document and an io.Writer, and writes the document to the writer in JSON format.
func Write(doc common.AnyDocument, w io.Writer, opts ...WriteOption) error {
	e := json.NewEncoder(w)
	for _, opt := range opts {
		opt(e)
	}
	return e.Encode(omitUnanalyzedPackageFields(doc))
}

// omitUnanalyzedPackageFields returns a shallow copy of an SPDX 2.x document in which every
// package whose files were not analyzed has its PackageVerificationCode and
// PackageLicenseInfoFromFiles cleared, so that neither is written. Sections 7.9 and 7.14 of the
// spec give both fields a cardinality of zero when filesAnalyzed is false, which the struct tags
// cannot express on their own; the tag-value writers apply the same rule. The document that was
// passed in is not modified, and documents of any other type are returned as they are.
func omitUnanalyzedPackageFields(doc common.AnyDocument) common.AnyDocument {
	switch d := doc.(type) {
	case v2_1.Document:
		d.Packages = clearUnanalyzed(d.Packages, clearUnanalyzedV21)
		return d
	case *v2_1.Document:
		if d == nil {
			return doc
		}
		c := *d
		c.Packages = clearUnanalyzed(c.Packages, clearUnanalyzedV21)
		return &c
	case v2_2.Document:
		d.Packages = clearUnanalyzed(d.Packages, clearUnanalyzedV22)
		return d
	case *v2_2.Document:
		if d == nil {
			return doc
		}
		c := *d
		c.Packages = clearUnanalyzed(c.Packages, clearUnanalyzedV22)
		return &c
	case v2_3.Document:
		d.Packages = clearUnanalyzed(d.Packages, clearUnanalyzedV23)
		return d
	case *v2_3.Document:
		if d == nil {
			return doc
		}
		c := *d
		c.Packages = clearUnanalyzed(c.Packages, clearUnanalyzedV23)
		return &c
	}
	return doc
}

// clearUnanalyzed returns pkgs with every package that clear reports as unanalyzed replaced by
// the cleared copy that clear returns for it. nil packages are kept as they are, and pkgs itself
// is returned untouched when there is nothing to clear.
func clearUnanalyzed[T any](pkgs []*T, clear func(*T) *T) []*T {
	var out []*T
	for i, pkg := range pkgs {
		if pkg != nil {
			if c := clear(pkg); c != nil {
				if out == nil {
					// first package to clear: start a new slice, leaving pkgs alone
					out = append(make([]*T, 0, len(pkgs)), pkgs[:i]...)
				}
				pkg = c
			}
		}
		if out != nil {
			out = append(out, pkg)
		}
	}
	if out == nil {
		return pkgs
	}
	return out
}

// clearUnanalyzedV21 returns a copy of pkg without the fields that must be omitted when its files
// were not analyzed, or nil if pkg was analyzed and can be written as it is.
func clearUnanalyzedV21(pkg *v2_1.Package) *v2_1.Package {
	if pkg.FilesAnalyzed {
		return nil
	}
	c := *pkg
	c.PackageVerificationCode = v2common.PackageVerificationCode{}
	c.PackageLicenseInfoFromFiles = nil
	return &c
}

// clearUnanalyzedV22 returns a copy of pkg without the fields that must be omitted when its files
// were not analyzed, or nil if pkg was analyzed and can be written as it is.
func clearUnanalyzedV22(pkg *v2_2.Package) *v2_2.Package {
	if pkg.FilesAnalyzed {
		return nil
	}
	c := *pkg
	c.PackageVerificationCode = v2common.PackageVerificationCode{}
	c.PackageLicenseInfoFromFiles = nil
	return &c
}

// clearUnanalyzedV23 returns a copy of pkg without the fields that must be omitted when its files
// were not analyzed, or nil if pkg was analyzed and can be written as it is.
func clearUnanalyzedV23(pkg *v2_3.Package) *v2_3.Package {
	if pkg.FilesAnalyzed {
		return nil
	}
	c := *pkg
	c.PackageVerificationCode = nil
	c.PackageLicenseInfoFromFiles = nil
	return &c
}
