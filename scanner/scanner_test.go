package scanner

import (
	"testing"
)

func TestPortRange(t *testing.T) {
	tests := []struct {
		name    string
		from    int
		to      int
		want    []int
		wantErr bool
	}{
		{
			name: "normal range",
			from: 80,
			to:   83,
			want: []int{80, 81, 82, 83},
		},
		{
			name: "single port",
			from: 443,
			to:   443,
			want: []int{443},
		},
		{
			name:    "reversed range",
			from:    100,
			to:      80,
			wantErr: true,
		},
		{
			name:    "from out of bounds (zero)",
			from:    0,
			to:      80,
			wantErr: true,
		},
		{
			name:    "to out of bounds (too large)",
			from:    80,
			to:      65536,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PortRange(tc.from, tc.to)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("PortRange(%d, %d) expected error, got nil", tc.from, tc.to)
				}
				return
			}
			if err != nil {
				t.Fatalf("PortRange(%d, %d) unexpected error: %v", tc.from, tc.to, err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("PortRange(%d, %d) = %v, want %v", tc.from, tc.to, got, tc.want)
			}
			for i, p := range got {
				if p != tc.want[i] {
					t.Errorf("PortRange(%d, %d)[%d] = %d, want %d", tc.from, tc.to, i, p, tc.want[i])
				}
			}
		})
	}
}
