// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package writer

import (
	"fmt"
	"strings"
)

// textify wraps s in a <text> tag if it spans more than one line. The reader
// ends a line at "\n", "\r\n" or a lone "\r".
func textify(s string) string {
	if strings.ContainsAny(s, "\n\r") {
		return fmt.Sprintf("<text>%s</text>", s)
	}

	return s
}
