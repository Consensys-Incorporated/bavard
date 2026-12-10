package amd64

import (
	"bytes"
	"testing"
)

func TestAmd64NewInstructions(t *testing.T) {
	tests := []struct {
		name string
		emit func(a *Amd64)
		want string
	}{
		{
			name: "VZEROUPPER",
			emit: func(a *Amd64) { a.VZEROUPPER() },
			want: "    VZEROUPPER\n",
		},
		{
			name: "VZEROUPPER with comment",
			emit: func(a *Amd64) { a.VZEROUPPER("clear upper halves") },
			want: "    VZEROUPPER // clear upper halves\n",
		},
		{
			name: "VPEXPANDD_Z",
			emit: func(a *Amd64) { a.VPEXPANDD_Z("12(AX)", K2, Z0) },
			want: "    VPEXPANDD.Z 12(AX), K2, Z0\n",
		},
		{
			name: "VPEXPANDQ_Z",
			emit: func(a *Amd64) { a.VPEXPANDQ_Z("16(AX)", K2, Z0) },
			want: "    VPEXPANDQ.Z 16(AX), K2, Z0\n",
		},
		{
			name: "VPMADDUBSW",
			emit: func(a *Amd64) { a.VPMADDUBSW(Z1, Z2, Z3) },
			want: "    VPMADDUBSW Z1, Z2, Z3\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			a := NewAmd64(&buf)
			tc.emit(a)
			if got := buf.String(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
