package p2p

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"

	"galben.org/node/internal/block"
	"galben.org/node/internal/crypto"
	"galben.org/node/internal/protocol"
	"galben.org/node/internal/transaction"
)

type Hash = [block.HashSize]byte
type ID = [MessageIDSize]byte
type Short = [ShortTransactionIDSize]byte

var BE = binary.BigEndian
var ErrInvalid = errors.New("invalid P2P payload")
var ErrLimit = errors.New("P2P protocol limit exceeded")
var ErrBusy = errors.New("P2P resources unavailable")

type Status struct {
	Chain    [protocol.ChainIDSize]byte
	Genesis  Hash
	Height   uint64
	Tip      Hash
	Work     [AccumulatedWorkSize]byte
	Earliest uint64
}

func (s Status) Bytes() []byte { b, _ := binary.Append(nil, BE, s); return b }
func ParseStatus(b []byte) (s Status, err error) {
	if len(b) != StatusPayloadSize {
		return s, ErrInvalid
	}
	_, err = binary.Decode(b, BE, &s)
	genesis := s.Height == 0
	zeroWork := s.Work == [AccumulatedWorkSize]byte{}
	if s.Earliest > s.Height || genesis && s.Tip != s.Genesis || genesis != zeroWork {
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
func ShortID(raw []byte) Short { h := crypto.SHA3Sum384(raw); return Short(h[:ShortTransactionIDSize]) }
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
		low = CompactBlockPrefixSize + 2*ShortTransactionIDSize
		high = MaxGossipPayloadSize
	case MessageGetHeaders:
		low = locatorFixedSize + block.HashSize
		high = locatorFixedSize + block.HashSize*MaxBlockLocatorSize
	case MessageHeaders:
		low = 2
		high = MaxHeadersPayloadSize
	case MessageGetBlock, MessageGetCompactBlock:
		low = block.HashSize
		high = low
	case MessageBlock:
		low = block.FixedSize
		high = block.MaxBlockSize
	case MessageGetBlockTxs:
		low = BlockTxsPrefixSize + requestEntrySize
		high = BlockTxsPrefixSize + requestEntrySize*MaxRequestedTransactions
	case MessageBlockTxs:
		low = BlockTxsPrefixSize + TransactionIndexSize + transaction.GenesisIssuanceSize
		high = MaxBlockTxsPayloadSize
	case MessageError:
		low = 1
		high = 1
	case MessageGetTx:
		low = MessageIDSize
		high = low
	case MessageGetMempool:
		if n == 0 {
			return nil
		}
		low = MessageIDSize
		high = low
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
	var h [MessageHeaderSize]byte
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
	if len(b) < 1 || b[0] == 0 || len(b) != locatorFixedSize+block.HashSize*int(b[0]) {
		return l, ErrInvalid
	}
	if b[0] > MaxBlockLocatorSize {
		return l, ErrLimit
	}
	seen := map[Hash]bool{}
	n := int(b[0])
	b = b[1:]
	for range n {
		h := Hash(b[:block.HashSize])
		if seen[h] {
			return l, ErrInvalid
		}
		seen[h] = true
		l.Hashes = append(l.Hashes, h)
		b = b[block.HashSize:]
	}
	l.Stop = Hash(b[:block.HashSize])
	l.Max = BE.Uint16(b[block.HashSize:])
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
			return nil, errors.Join(ErrInvalid, e)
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
	if len(b) < 2 || len(cursor) != 0 && len(cursor) != MessageIDSize {
		return nil, ErrInvalid
	}
	n := int(BE.Uint16(b))
	b = b[2:]
	if n > MaxMempoolIDsPerMessage || len(b) != n*MessageIDSize {
		return nil, ErrInvalid
	}
	ids := make([]ID, n)
	for i := range ids {
		if bytes.Compare(b[:MessageIDSize], cursor) <= 0 {
			return nil, ErrInvalid
		}
		ids[i] = ID(b[:MessageIDSize])
		cursor = b[:MessageIDSize]
		b = b[MessageIDSize:]
	}
	return ids, nil
}
