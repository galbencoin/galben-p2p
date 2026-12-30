// Decoding of messages and their size limits.

package p2p

import (
	"bytes"
	"galben.org/node/internal/block"
	"testing"
)

func TestWireStatus(t *testing.T) {
	s := Status{Height: 5, Tip: Hash{8}, Genesis: Hash{1}, Earliest: 3}
	s.Work[79] = 9
	var b bytes.Buffer
	if Write(&b, MessageStatus, s.Bytes()) != nil || b.Len() != 261 || !bytes.Equal(b.Bytes()[:5], []byte{1, 0, 0, 1, 0}) || b.Bytes()[252] != 9 || b.Bytes()[260] != 3 {
		t.Fatal("wire layout")
	}
	k, n, e := ReadHeader(&b)
	if e != nil || k != 1 || n != 256 {
		t.Fatal(k, n, e)
	}
	if got, e := ParseStatus(b.Bytes()); e != nil || got != s {
		t.Fatal(e)
	}
	if _, e := ParseStatus(b.Bytes()[:248]); e == nil {
		t.Fatal("accepted old layout")
	}
	s.Earliest = 6
	if _, e := ParseStatus(s.Bytes()); e == nil {
		t.Fatal("invalid retention range")
	}
}
func TestBounds(t *testing.T) {
	bounds := map[byte][2]uint32{
		1: {256, 256}, 2: {130, 13655}, 3: {7649, 524288}, 4: {131, 4163},
		5: {2, 2941002}, 6: {64, 64}, 7: {7632, 285212672}, 8: {80, 3140},
		9: {106, 4194304}, 10: {1, 1}, 11: {48, 48}, 12: {64, 64}, 13: {48, 48}, 14: {2, 48002},
	}
	for typ, sizes := range bounds {
		low, high := sizes[0], sizes[1]
		if CheckSize(typ, low) != nil || CheckSize(typ, high) != nil || CheckSize(typ, low-1) != ErrInvalid || CheckSize(typ, high+1) != ErrLimit {
			t.Fatal("size bounds", typ)
		}
	}
	if CheckSize(13, 0) != nil {
		t.Fatal("empty cursor")
	}
	for n := uint32(1); n < 48; n++ {
		if CheckSize(13, n) != ErrInvalid {
			t.Fatal("cursor length", n)
		}
	}
	if _, _, e := ReadHeader(bytes.NewReader([]byte{7, 255, 255, 255, 255})); e != ErrLimit {
		t.Fatal(e)
	}
	if _, _, e := ReadHeader(bytes.NewReader([]byte{7, 1})); e == nil {
		t.Fatal("truncation")
	}
}
func TestLists(t *testing.T) {
	g := Hash{1}
	l := Locator{Hashes: []Hash{{3}, g}, Max: 1000}
	if _, e := ParseLocator(l.Bytes(), g); e != nil {
		t.Fatal(e)
	}
	for _, hashes := range [][]Hash{{g, g}, {{2}}, nil} {
		l.Hashes = hashes
		if _, e := ParseLocator(l.Bytes(), g); e == nil {
			t.Fatal(hashes)
		}
	}
	a, b := ID{1}, ID{2}
	if _, e := ParsePage(Page([]ID{b}), a[:]); e != nil {
		t.Fatal(e)
	}
	for _, bad := range [][]byte{Page([]ID{a}), Page([]ID{b, b}), {0, 0, 0}, {255, 255}} {
		if _, e := ParsePage(bad, a[:]); e == nil {
			t.Fatal(bad)
		}
	}
}
func FuzzPayloads(f *testing.F) {
	f.Add([]byte{1, 0, 0, 1, 0})
	f.Add(Status{}.Bytes())
	f.Add(Locator{Hashes: []Hash{{}}, Max: 1}.Bytes())
	f.Add(Page([]ID{{1}}))
	h := block.Header{Version: block.Version}
	raw, err := h.MarshalBinary()
	if err != nil {
		f.Fatal(err)
	}
	f.Add(append([]byte{0, 1}, raw...))
	f.Fuzz(func(t *testing.T, b []byte) {
		if k, n, err := ReadHeader(bytes.NewReader(b)); err == nil && !bytes.Equal(BE.AppendUint32([]byte{k}, uint32(n)), b[:5]) {
			t.Fatal("frame header")
		}
		if l, err := ParseLocator(b, Hash{}); err == nil && !bytes.Equal(l.Bytes(), b) {
			t.Fatal("locator")
		}
		if ids, err := ParsePage(b, nil); err == nil && !bytes.Equal(Page(ids), b) {
			t.Fatal("page")
		}
		if headers, err := ParseHeaders(b, 1000); err == nil {
			out := BE.AppendUint16(nil, uint16(len(headers)))
			for i := range headers {
				raw, err := headers[i].MarshalBinary()
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, raw...)
			}
			if !bytes.Equal(out, b) {
				t.Fatal("headers")
			}
		}
		if s, err := ParseStatus(b); err == nil && !bytes.Equal(s.Bytes(), b) {
			t.Fatal("status")
		}
	})
}
