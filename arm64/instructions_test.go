package arm64

import (
	"bytes"
	"strings"
	"testing"
)

func TestArm64Instructions(t *testing.T) {
	tests := []struct {
		name string
		emit func(a *Arm64)
		want string
	}{
		{
			name: "VUHADD",
			emit: func(a *Arm64) { a.VUHADD(V1.S4(), V2.S4(), V3.S4()) },
			want: "    VUHADD V1.S4, V2.S4, V3.S4\n",
		},
		{
			name: "VUHADD with comment",
			emit: func(a *Arm64) { a.VUHADD(V1.S4(), V2.S4(), V3.S4(), "halving add") },
			want: "    VUHADD V1.S4, V2.S4, V3.S4                               // halving add\n",
		},
		{
			name: "VCMTST",
			emit: func(a *Arm64) { a.VCMTST(V26.S4(), V12.S4(), V1.S4()) },
			want: "    VCMTST V26.S4, V12.S4, V1.S4\n",
		},
		{
			name: "VBIF",
			emit: func(a *Arm64) { a.VBIF(V8.B16(), V29.B16(), V4.B16()) },
			want: "    VBIF V8.B16, V29.B16, V4.B16\n",
		},
		{
			name: "VLD1R",
			emit: func(a *Arm64) { a.VLD1R(R0, V1.S4()) },
			want: "    VLD1R (R0), [V1.S4]\n",
		},
		{
			name: "VLD3_P",
			emit: func(a *Arm64) { a.VLD3_P(48, R0, V0.D2(), V1.D2(), V2.D2()) },
			want: "    VLD3.P 48(R0), [V0.D2, V1.D2, V2.D2]\n",
		},
		{
			name: "VST3_P",
			emit: func(a *Arm64) { a.VST3_P(V0.D2(), V1.D2(), V2.D2(), R0, 48) },
			want: "    VST3.P [V0.D2, V1.D2, V2.D2], 48(R0)\n",
		},
		{
			name: "VZIP1",
			emit: func(a *Arm64) { a.VZIP1(V1.S4(), V2.S4(), V3.S4()) },
			want: "    VZIP1 V1.S4, V2.S4, V3.S4\n",
		},
		{
			name: "VZIP2",
			emit: func(a *Arm64) { a.VZIP2(V1.S4(), V2.S4(), V3.S4()) },
			want: "    VZIP2 V1.S4, V2.S4, V3.S4\n",
		},
		{
			name: "VSSHR",
			emit: func(a *Arm64) { a.VSSHR("$31", V1.S4(), V2.S4()) },
			want: "    VSSHR $31, V1.S4, V2.S4\n",
		},
		{
			name: "LSL",
			emit: func(a *Arm64) { a.LSL("$4", R1, R2) },
			want: "    LSL $4, R1, R2\n",
		},
		{
			name: "LSR",
			emit: func(a *Arm64) { a.LSR("$2", R1, R1) },
			want: "    LSR $2, R1, R1\n",
		},
		{
			name: "BNE",
			emit: func(a *Arm64) { a.BNE(Label("loop")) },
			want: "    BNE loop\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			a := NewArm64(&buf)
			tc.emit(a)
			if got := buf.String(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWriteWordOpDefineMode(t *testing.T) {
	var buf bytes.Buffer
	a := NewArm64(&buf)

	a.StartDefine()
	a.VUZP1(V1, V2, V3, "ignored in define")
	a.VMUL_S4(V1, V2, V3)
	a.EndDefine()

	got := buf.String()
	for _, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
		if strings.Contains(line, "//") {
			t.Errorf("defineMode WORD op must not emit // comment before continuation backslash: %q", line)
		}
		if !strings.HasSuffix(line, "\\") {
			t.Errorf("defineMode WORD op must end with continuation backslash: %q", line)
		}
	}

	buf.Reset()
	a.VUZP1(V1, V2, V3, "keep comment")
	if got := buf.String(); !strings.Contains(got, "// UZP1 V3.4S, V1.4S, V2.4S - keep comment\n") {
		t.Errorf("non-defineMode WORD op lost comment: %q", got)
	}
}
