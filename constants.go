package p2p

import (
	"galben.org/node/internal/block"
	"galben.org/node/internal/protocol"
	"galben.org/node/internal/transaction"
)

// Protocol identifiers, codes and limits. PROTOCOL.md describes the messages
// that use them.
const (
	// ProtocolVersion is informational. It is not sent in the frame.
	ProtocolVersion = 1
	// Provisional default TCP and UDP port.
	DefaultPort = 28_444

	// Direct stream protocol IDs.
	StatusProtocol            = "/galben/status/1.0.0"
	HeadersProtocol           = "/galben/headers/1.0.0"
	BlockProtocol             = "/galben/block/1.0.0"
	CompactBlockProtocol      = "/galben/compact-block/1.0.0"
	BlockTransactionsProtocol = "/galben/block-transactions/1.0.0"
	TransactionProtocol       = "/galben/transaction/1.0.0"
	MempoolProtocol           = "/galben/mempool/1.0.0"

	// GossipSub topics formatted with the lowercase hexadecimal chain ID.
	TransactionsTopicFormat = "/galben/%s/transactions/1.0.0"
	BlocksTopicFormat       = "/galben/%s/blocks/1.0.0"

	// Message type codes.
	MessageStatus          = 0x01
	MessageTx              = 0x02
	MessageCompactBlock    = 0x03
	MessageGetHeaders      = 0x04
	MessageHeaders         = 0x05
	MessageGetBlock        = 0x06
	MessageBlock           = 0x07
	MessageGetBlockTxs     = 0x08
	MessageBlockTxs        = 0x09
	MessageError           = 0x0A
	MessageGetTx           = 0x0B
	MessageGetCompactBlock = 0x0C
	MessageGetMempool      = 0x0D
	MessageMempool         = 0x0E

	// Error codes.
	ErrorInvalidRequest         = 0x01
	ErrorNotFound               = 0x02
	ErrorLimitExceeded          = 0x03
	ErrorIncompatibleNetwork    = 0x04
	ErrorUnsupportedMessage     = 0x05
	ErrorTemporarilyUnavailable = 0x06

	// Compact block modes.
	CompactModeMixed = 0x01
	CompactModeShort = 0x02

	// Request and response limits in entries.
	MaxHeadersPerMessage     = 1_000
	MaxBlockLocatorSize      = 64
	MaxRequestedTransactions = 256
	MaxMempoolIDsPerMessage  = 1_000

	// Provisional priority window in seconds.
	BlockReconstructionTimeout = 30

	// Wire sizes in bytes.
	MessageHeaderSize      = 5
	MessageIDSize          = transaction.HashSize
	ShortTransactionIDSize = 8
	AccumulatedWorkSize    = 80
	StatusPayloadSize      = protocol.ChainIDSize + 2*block.HashSize + 2*block.HeightSize + AccumulatedWorkSize
	CompactBlockPrefixSize = 1 + block.FixedSize
	TransactionIndexSize   = 4
	BlockTxsPrefixSize     = block.HashSize + block.TransactionCountSize

	locatorFixedSize = 1 + block.HashSize + 2 // Count, stop hash and maximum.
	requestEntrySize = TransactionIndexSize + ShortTransactionIDSize

	// Payload limits in bytes excluding the direct stream header.
	MaxBlockTxsPayloadSize = 4 * 1_024 * 1_024
	MaxGossipPayloadSize   = 512 * 1_024
	MaxPayloadSize         = block.MaxBlockSize + BlockTxsPrefixSize + TransactionIndexSize*block.MaxTransactionsPerBlock
	MaxHeadersPayloadSize  = 2 + block.HeaderSize*MaxHeadersPerMessage
	MaxMempoolPayloadSize  = 2 + MessageIDSize*MaxMempoolIDsPerMessage
)
