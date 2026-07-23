package interaction

import "testing"

func TestParseBoolEnv(t *testing.T) {
	tests := map[string]struct {
		value   string
		set     bool
		want    bool
		wantErr bool
	}{
		"unset":   {want: false},
		"empty":   {value: "", set: true, want: false},
		"true":    {value: " TrUe ", set: true, want: true},
		"yes":     {value: "yes", set: true, want: true},
		"one":     {value: "1", set: true, want: true},
		"on":      {value: "on", set: true, want: true},
		"false":   {value: "false", set: true, want: false},
		"no":      {value: "no", set: true, want: false},
		"zero":    {value: "0", set: true, want: false},
		"off":     {value: "off", set: true, want: false},
		"invalid": {value: "sometimes", set: true, wantErr: true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			lookup := func(string) (string, bool) { return tt.value, tt.set }
			got, gotSet, err := ParseBoolEnv(lookup, "TEST_VALUE")
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseBoolEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want || gotSet != tt.set {
				t.Errorf("ParseBoolEnv() = (%v, %v), want (%v, %v)", got, gotSet, tt.want, tt.set)
			}
		})
	}
}
