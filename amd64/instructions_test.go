package amd64

import (
	"bytes"
	"strings"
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

func TestDefineModeComments(t *testing.T) {
	var buf bytes.Buffer
	a := NewAmd64(&buf)

	a.StartDefine()
	a.ADDQ(AX, BX, "first add")
	a.ADDQ(CX, DX)
	a.Comment("a group")
	a.VZEROUPPER("clear upper halves")
	a.WriteLn("    MOVQ $1, R11 // raw caller comment")
	a.EndDefine()

	got := buf.String()
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if len(lines) != 5 {
		t.Fatalf("want 5 define body lines, got %d: %q", len(lines), got)
	}
	for _, line := range lines {
		if strings.Contains(line, "//") {
			t.Errorf("define body must not carry a comment before the continuation backslash: %q", line)
		}
		if !strings.HasSuffix(line, "\\") {
			t.Errorf("define body line must end with the continuation backslash: %q", line)
		}
	}
	if lines[0] != "    ADDQ AX, BX\\" {
		t.Errorf("commented op lost its instruction or kept padding: %q", lines[0])
	}
	if lines[1] != "    ADDQ CX, DX\\" {
		t.Errorf("uncommented op changed: %q", lines[1])
	}

	// Outside a define the comments are kept as before.
	buf.Reset()
	a.ADDQ(AX, BX, "first add")
	a.Comment("a group")
	if got := buf.String(); !strings.Contains(got, "// first add\n") || !strings.Contains(got, "    // a group\n") {
		t.Errorf("non-define output lost a comment: %q", got)
	}
}
