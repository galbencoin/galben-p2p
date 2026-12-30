// Protocol values, list limits and frame writing.

package p2p

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"

	"galben.org/node/internal/block"
)

func TestStatusWork(t *testing.T) {
	s := Status{Genesis: Hash{1}, Tip: Hash{1}}
	if got, err := ParseStatus(s.Bytes()); err != nil || got != s {
		t.Fatal("genesis", err)
	}
	s.Work[71] = 1
	if _, err := ParseStatus(s.Bytes()); err != ErrInvalid {
		t.Fatal("genesis work", err)
	}
	s.Work[71] = 0
	s.Tip = Hash{2}
	if _, err := ParseStatus(s.Bytes()); err != ErrInvalid {
		t.Fatal("genesis tip", err)
	}
	s.Height, s.Earliest = 1, 1
	if _, err := ParseStatus(s.Bytes()); err != ErrInvalid {
		t.Fatal("zero work above genesis", err)
	}
	s.Work[71] = 1
	if got, err := ParseStatus(s.Bytes()); err != nil || got != s {
		t.Fatal("first block", err)
	}
}

func TestHeaderPages(t *testing.T) {
	for _, n := range []int{0, 1, 1000, 1001} {
		want := make([]block.Header, n)
		b := BE.AppendUint16(nil, uint16(n))
		for i := range want {
			want[i] = block.Header{Version: block.Version, Height: uint64(i + 1)}
			raw, err := want[i].MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			b = append(b, raw...)
		}
		got, err := ParseHeaders(b, uint16(n))
		if n > 1000 {
			if err != ErrInvalid {
				t.Fatal("protocol maximum", err)
			}
			continue
		}
		if err != nil || !slices.Equal(got, want) {
			t.Fatal("header round trip", n, err)
		}
		if n == 1 {
			if _, err := ParseHeaders(b, 0); err != ErrInvalid {
				t.Fatal("requested maximum", err)
			}
			b[2] ^= 0xff
			if _, err := ParseHeaders(b, 1); !errors.Is(err, ErrInvalid) || !errors.Is(err, block.ErrFormat) {
				t.Fatal("header version", err)
			}
		}
	}
	for _, b := range [][]byte{nil, {0}, {0, 1}, {0, 0, 0}} {
		if _, err := ParseHeaders(b, 1000); err != ErrInvalid {
			t.Fatal("header length", b, err)
		}
	}
}

func TestProtocolValues(t *testing.T) {
	want := map[byte]Exchange{
		1:  {1, 1, "/galben/status/1.0.0"},
		4:  {4, 5, "/galben/headers/1.0.0"},
		6:  {6, 7, "/galben/block/1.0.0"},
		12: {12, 3, "/galben/compact-block/1.0.0"},
		8:  {8, 9, "/galben/block-transactions/1.0.0"},
		11: {11, 2, "/galben/transaction/1.0.0"},
		13: {13, 14, "/galben/mempool/1.0.0"},
	}
	if len(Exchanges) != len(want) || MessageError != 10 {
		t.Fatal("exchange table or error type")
	}
	for i := range 256 {
		k := byte(i)
		if got := Lookup(k); got != want[k] {
			t.Fatal("exchange", k, got)
		}
		if Individual(k) != (k == 1 || k == 6 || k == 8) {
			t.Fatal("transaction type", k)
		}
		if (i == 0 || i > 14) && CheckSize(k, 0) != ErrInvalid {
			t.Fatal("unknown message", k)
		}
	}
	codes := [...]byte{ErrorInvalidRequest, ErrorNotFound, ErrorLimitExceeded, ErrorIncompatibleNetwork, ErrorUnsupportedMessage, ErrorTemporarilyUnavailable}
	if codes != [6]byte{1, 2, 3, 4, 5, 6} || CompactModeMixed != 1 || CompactModeShort != 2 {
		t.Fatal("error codes or compact modes")
	}
	if TransactionsTopicFormat != "/galben/%s/transactions/1.0.0" || BlocksTopicFormat != "/galben/%s/blocks/1.0.0" {
		t.Fatal("gossip topics")
	}
	if got := ShortID([]byte("abc")); got != (Short{0xec, 0x01, 0x49, 0x82, 0x88, 0x51, 0x6f, 0xc9}) {
		t.Fatal("short ID", got)
	}
}

func TestListBounds(t *testing.T) {
	for _, n := range []int{1, 64, 65} {
		l := Locator{Hashes: make([]Hash, n), Stop: Hash{99}, Max: 1000}
		for i := range l.Hashes {
			l.Hashes[i][0] = byte(i + 1)
		}
		g := l.Hashes[n-1]
		got, err := ParseLocator(l.Bytes(), g)
		if n == 65 {
			if err != ErrLimit {
				t.Fatal("locator count", err)
			}
			continue
		}
		if err != nil || !slices.Equal(got.Hashes, l.Hashes) || got.Max != l.Max || got.Stop != l.Stop {
			t.Fatal("locator round trip", n, err)
		}
		l.Max = 0
		if _, err := ParseLocator(l.Bytes(), g); err != ErrInvalid {
			t.Fatal("zero maximum", err)
		}
		l.Max = 1001
		if _, err := ParseLocator(l.Bytes(), g); err != ErrLimit {
			t.Fatal("header limit", err)
		}
	}
	ids := make([]ID, 1001)
	for i := range ids {
		BE.PutUint16(ids[i][:], uint16(i))
	}
	for _, n := range []int{0, 1000} {
		if got, err := ParsePage(Page(ids[:n]), nil); err != nil || !slices.Equal(got, ids[:n]) {
			t.Fatal("page round trip", n, err)
		}
	}
	for _, b := range [][]byte{nil, {0}, Page(ids), Page([]ID{{2}, {1}})} {
		if _, err := ParsePage(b, nil); err != ErrInvalid {
			t.Fatal("page", len(b), err)
		}
	}
	for _, n := range []int{1, 47, 49} {
		if _, err := ParsePage(Page(nil), make([]byte, n)); err != ErrInvalid {
			t.Fatal("cursor", n, err)
		}
	}
}

type failingWriter struct {
	skip int
	err  error
}

func (w *failingWriter) Write(b []byte) (int, error) {
	if w.skip > 0 {
		w.skip--
		return len(b), nil
	}
	return len(b) - 1, w.err
}

func TestWriteFrame(t *testing.T) {
	var b bytes.Buffer
	if err := Write(&b, MessageGetMempool, nil); err != nil || !bytes.Equal(b.Bytes(), []byte{13, 0, 0, 0, 0}) {
		t.Fatal("empty request", err)
	}
	b.Reset()
	if err := Write(&b, MessageStatus, []byte{1}); err != ErrInvalid || b.Len() != 0 {
		t.Fatal("invalid request", err)
	}
	for _, skip := range []int{0, 1} {
		if err := Write(&failingWriter{skip, nil}, MessageError, []byte{1}); err != io.ErrShortWrite {
			t.Fatal("short write", skip, err)
		}
		if err := Write(&failingWriter{skip, io.ErrClosedPipe}, MessageError, []byte{1}); err != io.ErrClosedPipe {
			t.Fatal("write error", skip, err)
		}
	}
}
