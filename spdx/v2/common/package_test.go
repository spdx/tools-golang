package common

import (
	"strings"
	"testing"
)

func TestOriginator_UnmarshalJSON(t *testing.T) {
	tt := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{
			name:    "valid originator",
			data:    []byte("\"Person: John Doe\""),
			wantErr: false,
		},
		{
			name:    "valid originator with no space",
			data:    []byte("\"Person:John Doe\""),
			wantErr: false,
		},
		{
			name:    "valid originator with no space - organization",
			data:    []byte("\"Organization:SPDX\""),
			wantErr: false,
		},
		{
			name:    "valid originator with email",
			data:    []byte("\"Organization: ExampleCodeInspect (contact@example.com)\""),
			wantErr: false,
		},
		{
			name:    "invalid originator with no type",
			data:    []byte("\"John Doe\""),
			wantErr: true,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			var o Originator
			err := o.UnmarshalJSON(tc.data)
			if (err != nil) != tc.wantErr {
				t.Errorf("Originator.UnmarshalJSON() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestOriginator_MarshalJSON(t *testing.T) {
	type mock struct {
		*Originator
	}
	tt := []struct {
		name    string
		data    Originator
		wantErr bool
	}{
		{
			name: "valid originator",
			data: Originator{
				Originator:     "John Doe",
				OriginatorType: "Person",
			},
			wantErr: false,
		},
		{
			name: "originator with no type",
			data: Originator{
				Originator: "John Doe",
			},
			wantErr: true,
		},
		{
			name: "invalid originator with type but no entity",
			data: Originator{
				OriginatorType: "Person",
			},
			wantErr: true,
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.data.MarshalJSON()
			if (err != nil) != tc.wantErr {
				t.Errorf("Originator.MarshalJSON() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestAgentUnmarshalJSONDecodesEscapes(t *testing.T) {
	tt := []struct {
		name string
		data string
		want string
	}{
		{"html escapes from json.Write", `"Organization: AT\u0026T \u003cinfo@att.example\u003e"`, "AT&T <info@att.example>"},
		{"escaped quotes", `"Person: Jane Doe \"JJ\""`, `Jane Doe "JJ"`},
		{"escaped non-ASCII", `"Person: Jos\u00e9 Garc\u00eda"`, "José García"},
		{"surrogate pair and escaped slash", `"Organization: ACME \ud83d\ude80 (https:\/\/acme.example)"`, "ACME \U0001F680 (https://acme.example)"},
		{"escaped backslash is decoded once", `"Organization: Foo\\u0026Bar"`, `Foo\u0026Bar`},
		{"no escapes", `"Organization: SPDX"`, "SPDX"},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			var s Supplier
			var o Originator
			var c Creator
			var a Annotator
			for _, u := range []interface{ UnmarshalJSON([]byte) error }{&s, &o, &c, &a} {
				if err := u.UnmarshalJSON([]byte(tc.data)); err != nil {
					t.Fatalf("%T.UnmarshalJSON(%s) error = %v", u, tc.data, err)
				}
			}
			got := map[string]string{"Supplier": s.Supplier, "Originator": o.Originator, "Creator": c.Creator, "Annotator": a.Annotator}
			for typ, value := range got {
				if value != tc.want {
					t.Errorf("%s.UnmarshalJSON(%s) = %q, want %q", typ, tc.data, value, tc.want)
				}
			}
		})
	}
}

func TestAgentUnmarshalJSONNonString(t *testing.T) {
	var c Creator
	err := c.UnmarshalJSON([]byte("123"))
	if err == nil || !strings.Contains(err.Error(), "'123'") {
		t.Errorf("Creator.UnmarshalJSON(123) error = %v, want one naming '123'", err)
	}
}
