// SPDX-License-Identifier: Apache-2.0 OR GPL-2.0-or-later

package v2_1

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/spdx/tools-golang/spdx/v2/common"
)

// A package must marshal zero values the way v2_2.Package does: an empty PackageVerificationCode
// and an empty PackageLicenseInfoFromFiles are omitted. Anything that was provided is written as
// it is.
func TestPackage_MarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		pkg  Package
		// the expected value of the property, or nil if the property must be omitted
		wantVerificationCode     interface{}
		wantLicenseInfoFromFiles interface{}
	}{
		{
			name: "omit empty packageVerificationCode and licenseInfoFromFiles",
			pkg:  Package{},
		},
		{
			name: "include packageVerificationCode value",
			pkg: Package{
				PackageVerificationCode: common.PackageVerificationCode{
					Value: "d6a770ba38583ed4bb4525bd96e50461655d2758",
				},
			},
			wantVerificationCode: map[string]interface{}{
				"packageVerificationCodeValue": "d6a770ba38583ed4bb4525bd96e50461655d2758",
			},
		},
		{
			name: "include packageVerificationCode exclusions",
			pkg: Package{
				PackageVerificationCode: common.PackageVerificationCode{
					ExcludedFiles: []string{"./package.spdx"},
				},
			},
			wantVerificationCode: map[string]interface{}{
				"packageVerificationCodeValue":         "",
				"packageVerificationCodeExcludedFiles": []interface{}{"./package.spdx"},
			},
		},
		{
			// the exclusions were provided, so the property is kept; the empty list itself is
			// omitted by the omitempty on PackageVerificationCode.ExcludedFiles
			name: "include packageVerificationCode with empty exclusions",
			pkg: Package{
				PackageVerificationCode: common.PackageVerificationCode{
					ExcludedFiles: []string{},
				},
			},
			wantVerificationCode: map[string]interface{}{
				"packageVerificationCodeValue": "",
			},
		},
		{
			name: "include licenseInfoFromFiles",
			pkg: Package{
				PackageLicenseInfoFromFiles: []string{"GPL-2.0-only", "LicenseRef-1"},
			},
			wantLicenseInfoFromFiles: []interface{}{"GPL-2.0-only", "LicenseRef-1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.pkg)
			require.NoError(t, err)

			var got map[string]interface{}
			require.NoError(t, json.Unmarshal(data, &got))

			if tt.wantVerificationCode == nil {
				require.NotContains(t, got, "packageVerificationCode")
			} else {
				require.Equal(t, tt.wantVerificationCode, got["packageVerificationCode"])
			}

			if tt.wantLicenseInfoFromFiles == nil {
				require.NotContains(t, got, "licenseInfoFromFiles")
			} else {
				require.Equal(t, tt.wantLicenseInfoFromFiles, got["licenseInfoFromFiles"])
			}
		})
	}
}
