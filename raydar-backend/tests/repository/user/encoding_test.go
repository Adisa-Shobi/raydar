package user_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// repository/user.UpdateSettings depends on pgx encoding a typed nil
// []string as SQL NULL so COALESCE preserves the existing value. If pgx
// ever changes this, every settings PATCH that omits countries_of_banking
// would silently clear the field. These cases pin the contract.
func TestPgxStringSliceEncoding(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []byte // nil means SQL NULL on the wire
	}{
		{"nil slice encodes as SQL NULL", nil, nil},
		{"empty non-nil slice encodes as '{}'", []string{}, []byte("{}")},
		{"populated slice encodes as '{US,NG}'", []string{"US", "NG"}, []byte("{US,NG}")},
	}

	m := pgtype.NewMap()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := m.Encode(pgtype.TextArrayOID, pgtype.TextFormatCode, tc.in, nil)
			if err != nil {
				t.Fatalf("encode failed: %v", err)
			}
			if tc.want == nil {
				if got != nil {
					t.Errorf("got %q, want nil byte slice (SQL NULL)", string(got))
				}
				return
			}
			if string(got) != string(tc.want) {
				t.Errorf("got %q, want %q", string(got), string(tc.want))
			}
		})
	}
}
