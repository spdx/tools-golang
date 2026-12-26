// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package writer

import (
	"fmt"
	"io"

	"github.com/spdx/tools-golang/spdx/v2/common"
	spdx "github.com/spdx/tools-golang/spdx/v2/v2_1"
)

func renderAnnotation(ann *spdx.Annotation, w io.Writer) error {
	if ann.Annotator.Annotator != "" && ann.Annotator.AnnotatorType != "" {
		fmt.Fprintf(w, "Annotator: %s: %s\n", ann.Annotator.AnnotatorType, ann.Annotator.Annotator)
	}
	if ann.AnnotationDate != "" {
		fmt.Fprintf(w, "AnnotationDate: %s\n", ann.AnnotationDate)
	}
	if ann.AnnotationType != "" {
		fmt.Fprintf(w, "AnnotationType: %s\n", ann.AnnotationType)
	}
	annIDStr := common.RenderDocElementID(ann.AnnotationSPDXIdentifier)
	if annIDStr != "SPDXRef-" {
		fmt.Fprintf(w, "SPDXREF: %s\n", annIDStr)
	}
	if ann.AnnotationComment != "" {
		fmt.Fprintf(w, "AnnotationComment: %s\n", textify(ann.AnnotationComment))
	}

	return nil
}

// allAnnotations returns the document's annotations followed by those held by its
// files and packages. Tag-value has no nesting, so each of the latter names the
// element it belongs to.
func allAnnotations(doc *spdx.Document) []*spdx.Annotation {
	anns := append([]*spdx.Annotation(nil), doc.Annotations...)
	add := func(id common.ElementID, elementAnns []spdx.Annotation) {
		for _, ann := range elementAnns {
			ann.AnnotationSPDXIdentifier = common.DocElementID{ElementRefID: id}
			anns = append(anns, &ann)
		}
	}
	addFiles := func(files []*spdx.File) {
		for _, fi := range files {
			if fi != nil {
				add(fi.FileSPDXIdentifier, fi.Annotations)
			}
		}
	}

	addFiles(doc.Files)
	for _, pkg := range doc.Packages {
		if pkg != nil {
			add(pkg.PackageSPDXIdentifier, pkg.Annotations)
			addFiles(pkg.Files)
		}
	}
	return anns
}
