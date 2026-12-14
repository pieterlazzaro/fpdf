// Copyright ©2026 The go-pdf Authors. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package fpdf

import (
	"bytes"
	"testing"
)

func TestCompressRoundTripWithReusedWriters(t *testing.T) {
	inputs := [][]byte{
		bytes.Repeat([]byte("page content stream "), 5000),
		{},
		[]byte("short"),
		bytes.Repeat([]byte{0, 1, 2, 3}, 70000),
	}
	// Twice, so the second pass reuses writers from the first.
	for pass := 0; pass < 2; pass++ {
		for i, in := range inputs {
			mem := xmem.compress(in)
			compressed := mem.copy()
			mem.release()

			out, err := xmem.uncompress(compressed)
			if err != nil {
				t.Fatalf("pass %d input %d: %v", pass, i, err)
			}
			if !bytes.Equal(out.bytes(), in) {
				t.Errorf("pass %d input %d: round trip changed the data", pass, i)
			}
			out.release()
		}
	}
}

func BenchmarkCompress(b *testing.B) {
	data := bytes.Repeat([]byte("BT /F1 12 Tf 72 712 Td (Hello) Tj ET\n"), 2000)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		xmem.compress(data).release()
	}
}
