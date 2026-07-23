package env

import "testing"

func TestParseBool(t *testing.T) {
	tests := map[string]struct {
		raw     string
		set     bool
		want    bool
		wantErr bool
	}{
		"unset":   {want: false},
		"empty":   {raw: "", set: true, want: false},
		"false":   {raw: "false", set: true, want: false},
		"true":    {raw: "true", set: true, want: true},
		"invalid": {raw: "sometimes", set: true, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			lookup := func(string) (string, bool) { return tt.raw, tt.set }
			got, gotSet, err := ParseBool(lookup, "TEST_VALUE")
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseBool() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want || gotSet != tt.set {
				t.Errorf("ParseBool() = (%v, %v), want (%v, %v)", got, gotSet, tt.want, tt.set)
			}
		})
	}
}
