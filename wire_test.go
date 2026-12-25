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
	for typ, size := range map[byte]uint32{1: 256, 3: MaxGossipPayloadSize, 4: 67 + 64*64, 5: MaxHeadersPayloadSize, 6: 64, 7: block.MaxBlockSize, 8: 68 + 12*256, 9: MaxBlockTxsPayloadSize, 10: 1, 11: 48, 12: 64, 13: 48, 14: 48002} {
		if CheckSize(typ, size) != nil || CheckSize(typ, size+1) == nil {
			t.Fatal(typ)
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
	f.Fuzz(func(t *testing.T, b []byte) {
		ReadHeader(bytes.NewReader(b))
		ParseLocator(b, Hash{})
		ParsePage(b, nil)
		ParseHeaders(b, 1000)
		ParseStatus(b)
	})
}
