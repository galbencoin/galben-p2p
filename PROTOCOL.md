# Galben P2P wire protocol v1

## Direct streams and versioning

Each side writes one frame and closes its write side. A frame contains a type
(u8), payload length (u32), then exactly that many payload bytes. Integers
are unsigned and big-endian. Bracketed numbers denote fixed byte lengths.
There is no padding. For example, the first mempool request is
`0d 00 00 00 00` in hexadecimal.

The stream ID selects the request and its expected reply. Any request can
receive an Error reply instead. Codes in the tables are decimal.

| Stream ID | Request | Reply |
| --- | --- | --- |
| /galben/status/1.0.0 | 1 | 1 |
| /galben/headers/1.0.0 | 4 | 5 |
| /galben/block/1.0.0 | 6 | 7 |
| /galben/compact-block/1.0.0 | 12 | 3 |
| /galben/block-transactions/1.0.0 | 8 | 9 |
| /galben/transaction/1.0.0 | 11 | 2 |
| /galben/mempool/1.0.0 | 13 | 14 |

GossipSub carries the raw Tx or CompactBlock payload on
`/galben/<chain>/transactions/1.0.0` or `/galben/<chain>/blocks/1.0.0`
respectively. Replace `<chain>` with the 32-byte chain ID in lowercase
hexadecimal without a prefix.

An incompatible format change requires a new ID for every affected stream
and a new topic for every affected gossip format. The local ProtocolVersion
constant is informational. Changing it alone does not change negotiation.
Status uses 256 bytes. A 248-byte status is rejected.

## Payloads

The last column gives the inclusive size filter before decoding, excluding
the five frame bytes. A size inside the range can still fail structural or
network validation. Lists contain exactly the indicated number of entries
without padding or trailing data.

| Code | Message | Fields in transmission order | Payload bytes |
| --- | --- | --- | --- |
| 1 | Status | chain[32], genesis[64], height u64, tip[64], cumulative work[80], earliest retained height u64 | 256 |
| 2 | Tx | One individual transaction | 130–13655 |
| 3 | CompactBlock | mode u8, block hash[64], header[2941], signature[4627], mode data | 7649–524288 |
| 4 | GetHeaders | count u8, count hashes[64], stop hash[64], maximum u16 | 131–4163 |
| 5 | Headers | count u16, count headers[2941] | 2–2941002 |
| 6 | GetBlock | block hash[64] | 64 |
| 7 | Block | block hash[64], header[2941], transactions in inclusion order, signature[4627] | 7632–285212672 |
| 8 | GetBlockTxs | block hash[64], count u32, count pairs of index u32 and short ID[8] | 80–3140 |
| 9 | BlockTxs | block hash[64], count u32, count pairs of index u32 and transaction | 106–4194304 |
| 10 | Error | error code u8 | 1 |
| 11 | GetTx | transaction ID[48] | 48 |
| 12 | GetCompactBlock | block hash[64] | 64 |
| 13 | GetMempool | empty or exclusive cursor[48] | 0 or 48 |
| 14 | Mempool | count u16, count transaction IDs[48] | 2–48002 |

Status work is an unsigned big-endian integer. Earliest cannot exceed height.
At height zero the tip must equal genesis and work must be zero. At positive
heights work must be nonzero. The service checks chain and genesis against
the local network. Advertised work helps rank peers. Chain selection still
requires local verification.

A locator supplies 1–64 distinct hashes, newest first, ending in genesis.
Maximum is 1–1000. Start after the first common hash and include at most
the requested maximum, ending at the stop hash if reached. A zero stop
selects the active tip. An empty header reply is valid. Send one if the stop
hash is active but does not come after the first common hash, since the
requester may have advanced past its target.

Mempool pages contain 0–1000 IDs in strictly increasing byte order. Every
ID must exceed the supplied cursor. Start with an empty request. After a
full page, request the next page using its last ID. A short page ends the scan.

## Embedded records

A header contains version u8 (1), height u64, previous hash[64], timestamp
u64, activation timestamp u64, public key[2592], first block hash[64],
activity proof[48], Merkle root[64], transaction count u32, PoW target[64]
and nonce[16]. The block hash is SHA3-512 of these 2941 bytes. The header
count determines the number of transactions in a full block (up to 20000).
Network rules may impose tighter limits.

Each transaction starts with version u8 (1) and operation u8. Append the
fields below without a length prefix. Time and expiry height are u64.
Keys occupy 2592 bytes, addresses and IDs 48, amounts and fees 16, and
signatures 4627. A payment contains an address followed by an amount.

| Operation | Fields after version and operation |
| --- | --- |
| 1 Transfer | time, expiry height, sender key, payment, fee, signature |
| 2 Fee payment | payment |
| 3 Block subsidy | payment |
| 4 Stake deposit | sender key, amount, fee, signature |
| 5 Genesis issuance | salt[16], amount |
| 6 Genesis withdrawal | time, expiry height, genesis transaction ID, payment |
| 8 Batch transfer | time, expiry height, sender key, count u16 (2–100), count payments, fee, signature |

Every payment in operations 1, 6 and 8 carries at least 10,000 minimum units
(0.0001 GLB). A transaction or block with a smaller one is invalid.

Only operations 1, 6 and 8 travel individually. Their full ID is SHA3-384
of the chain ID followed by the transaction bytes excluding any trailing
signature. A short ID is the first eight bytes of SHA3-384 of the complete
serialized transaction, including any signature and without the chain ID.

## Compact blocks and missing transactions

Compact blocks and missing-transaction requests exclude genesis. The compact
prefix occupies 7633 bytes. Indices start at zero.

- Mode 1 (mixed) appends a u32 count of embedded transactions, followed by
  that many pairs of index u32 and complete transaction, in increasing index
  order. Include subsidy at index 0, fee payment at index 1 and every stake
  deposit at its original index. Append one short ID for each remaining
  position in block order. The header count minus the embedded count gives
  the number of short IDs.
- Mode 2 (short) applies only when the mixed encoding exceeds 524288 bytes.
  Append one short ID per transaction in block order, without another count.

GetBlockTxs requests 1–256 strictly increasing in-range indices with matching
short IDs. BlockTxs echoes the hash and returns an ordered, nonempty subset
of the requested entries within the size cap. Its count covers only returned
entries. Check each index and short ID against the request.

The producer signature covers the block hash, not the mode or the mode data.
Any relay can alter them, so they stay untrusted until the rebuilt block
passes the Merkle root and signature checks. Each block has one valid compact
encoding. Do not relay an announcement that differs from the encoding of the
accepted block. Announce that encoding instead.

A well-formed GetBlockTxs whose short ID does not match the transaction at
that index receives error 2. The requester may have received an altered
announcement, so this is not a fault. An empty list, an incorrect length,
unordered indices or an index out of range receive error 1.

## Errors

| Code | Meaning |
| --- | --- |
| 1 | Invalid request |
| 2 | Requested object or chain anchor not found, or short ID mismatch |
| 3 | Protocol limit exceeded |
| 4 | Incompatible network |
| 5 | Unsupported message |
| 6 | Temporarily unavailable |

Local decoder errors are separate from these byte codes. Use `errors.Is`
to check for `ErrInvalid` or `ErrLimit`. A malformed embedded header also
preserves the underlying block decoder error.
