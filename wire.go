package p2p

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"

	"galben.org/node/internal/block"
	"galben.org/node/internal/crypto"
	"galben.org/node/internal/transaction"
)

type Hash = [64]byte
type ID = [48]byte
type Short = [8]byte

var BE = binary.BigEndian
var ErrInvalid = errors.New("invalid P2P payload")
var ErrLimit = errors.New("P2P protocol limit exceeded")
var ErrBusy = errors.New("P2P resources unavailable")

type Status struct {
	Chain    [32]byte
	Genesis  Hash
	Height   uint64
	Tip      Hash
	Work     [80]byte
	Earliest uint64
}

func (s Status) Bytes() []byte { b, _ := binary.Append(nil, BE, s); return b }
func ParseStatus(b []byte) (s Status, err error) {
	if len(b) != StatusPayloadSize {
		return s, ErrInvalid
	}
	_, err = binary.Decode(b, BE, &s)
	if s.Earliest > s.Height || s.Height == 0 && (s.Tip != s.Genesis || s.Work != [80]byte{}) {
		err = ErrInvalid
	}
	return
}

type Exchange struct {
	Request, Response byte
	Protocol          string
}

var Exchanges = []Exchange{
	{MessageStatus, MessageStatus, StatusProtocol}, {MessageGetHeaders, MessageHeaders, HeadersProtocol},
	{MessageGetBlock, MessageBlock, BlockProtocol}, {MessageGetCompactBlock, MessageCompactBlock, CompactBlockProtocol},
	{MessageGetBlockTxs, MessageBlockTxs, BlockTransactionsProtocol}, {MessageGetTx, MessageTx, TransactionProtocol},
	{MessageGetMempool, MessageMempool, MempoolProtocol},
}

func Lookup(t byte) Exchange {
	for _, x := range Exchanges {
		if x.Request == t {
			return x
		}
	}
	return Exchange{}
}
func ShortID(raw []byte) Short { h := crypto.SHA3Sum384(raw); return Short(h[:8]) }
func Individual(t byte) bool {
	return t == transaction.TypeTransfer || t == transaction.TypeBatchTransfer || t == transaction.TypeGenesisWithdrawal
}
func CheckSize(t byte, n uint32) error {
	var low, high uint32
	switch t {
	case MessageStatus:
		low = StatusPayloadSize
		high = low
	case MessageTx:
		low = transaction.GenesisWithdrawalSize
		high = transaction.BatchTransferBaseSize + transaction.MaxRecipientsPerTransaction*transaction.RecipientSize
	case MessageCompactBlock:
		low = CompactBlockPrefixSize + 16
		high = MaxGossipPayloadSize
	case MessageGetHeaders:
		low = 131
		high = 67 + 64*MaxBlockLocatorSize
	case MessageHeaders:
		low = 2
		high = MaxHeadersPayloadSize
	case MessageGetBlock, MessageGetCompactBlock:
		low = 64
		high = 64
	case MessageBlock:
		low = block.FixedSize
		high = block.MaxBlockSize
	case MessageGetBlockTxs:
		low = 80
		high = 68 + 12*MaxRequestedTransactions
	case MessageBlockTxs:
		low = 68 + 4 + transaction.GenesisIssuanceSize
		high = MaxBlockTxsPayloadSize
	case MessageError:
		low = 1
		high = 1
	case MessageGetTx:
		low = 48
		high = 48
	case MessageGetMempool:
		if n == 0 {
			return nil
		}
		low = 48
		high = 48
	case MessageMempool:
		low = 2
		high = MaxMempoolPayloadSize
	default:
		return ErrInvalid
	}
	if n > high {
		return ErrLimit
	}
	if n < low {
		return ErrInvalid
	}
	return nil
}
func ReadHeader(r io.Reader) (byte, int, error) {
	var h [5]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return 0, 0, e
	}
	n := BE.Uint32(h[1:])
	if e := CheckSize(h[0], n); e != nil {
		return h[0], 0, e
	}
	return h[0], int(n), nil
}
func Write(w io.Writer, t byte, p []byte) error {
	if len(p) > MaxPayloadSize {
		return ErrLimit
	}
	if err := CheckSize(t, uint32(len(p))); err != nil {
		return err
	}
	for _, b := range [][]byte{BE.AppendUint32([]byte{t}, uint32(len(p))), p} {
		if len(b) == 0 {
			continue
		}
		n, e := w.Write(b)
		if e != nil {
			return e
		}
		if n != len(b) {
			return io.ErrShortWrite
		}
	}
	return nil
}

type Locator struct {
	Hashes []Hash
	Stop   Hash
	Max    uint16
}

func (l Locator) Bytes() []byte {
	b := []byte{byte(len(l.Hashes))}
	for _, h := range l.Hashes {
		b = append(b, h[:]...)
	}
	return BE.AppendUint16(append(b, l.Stop[:]...), l.Max)
}
func ParseLocator(b []byte, g Hash) (l Locator, err error) {
	if len(b) < 1 || b[0] == 0 || len(b) != 67+64*int(b[0]) {
		return l, ErrInvalid
	}
	if b[0] > MaxBlockLocatorSize {
		return l, ErrLimit
	}
	seen := map[Hash]bool{}
	n := int(b[0])
	b = b[1:]
	for range n {
		h := Hash(b[:64])
		if seen[h] {
			return l, ErrInvalid
		}
		seen[h] = true
		l.Hashes = append(l.Hashes, h)
		b = b[64:]
	}
	l.Stop = Hash(b[:64])
	l.Max = BE.Uint16(b[64:])
	if l.Hashes[n-1] != g || l.Max == 0 {
		return l, ErrInvalid
	}
	if l.Max > MaxHeadersPerMessage {
		return l, ErrLimit
	}
	return l, nil
}
func ParseHeaders(b []byte, max uint16) ([]block.Header, error) {
	if len(b) < 2 {
		return nil, ErrInvalid
	}
	n := int(BE.Uint16(b))
	b = b[2:]
	if n > int(max) || n > MaxHeadersPerMessage || len(b) != n*block.HeaderSize {
		return nil, ErrInvalid
	}
	out := make([]block.Header, n)
	for i := range out {
		if e := out[i].UnmarshalBinary(b[:block.HeaderSize]); e != nil {
			return nil, e
		}
		b = b[block.HeaderSize:]
	}
	return out, nil
}
func Page(ids []ID) []byte {
	b := BE.AppendUint16(nil, uint16(len(ids)))
	for _, id := range ids {
		b = append(b, id[:]...)
	}
	return b
}
func ParsePage(b, cursor []byte) ([]ID, error) {
	if len(b) < 2 || len(cursor) != 0 && len(cursor) != 48 {
		return nil, ErrInvalid
	}
	n := int(BE.Uint16(b))
	b = b[2:]
	if n > MaxMempoolIDsPerMessage || len(b) != n*48 {
		return nil, ErrInvalid
	}
	ids := make([]ID, n)
	for i := range ids {
		if bytes.Compare(b[:48], cursor) <= 0 {
			return nil, ErrInvalid
		}
		ids[i] = ID(b[:48])
		cursor = b[:48]
		b = b[48:]
	}
	return ids, nil
}
