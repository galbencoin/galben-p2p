# galben-p2p

Defines the shared wire protocol for Galben peer-to-peer communication.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/p2p`).

## Features

- Message framing, type codes and size checks
- Peer status and block locator encoding
- Header parsing, transaction identifiers and pagination

See [Wire protocol](PROTOCOL.md) for message layouts, limits and versioning.

## Contents

This module encodes and checks messages. It does not open connections or read the ledger.

| Function | Purpose |
| --- | --- |
| `ReadHeader`, `Write` | Read a frame header or write a complete frame, checking type and size |
| `CheckSize` | Checks a payload length against the limits of its message type |
| `Lookup` | Returns the stream protocol and response type of a request |
| `Status.Bytes`, `ParseStatus` | Encode or decode a peer status |
| `Locator.Bytes`, `ParseLocator` | Encode or decode a header request |
| `ParseHeaders` | Decodes a header response |
| `Page`, `ParsePage` | Encode or decode a page of mempool identifiers |
| `ShortID` | Calculates the 8-byte short ID of a serialized transaction |
| `Individual` | Reports whether a transaction type can travel individually |

The default TCP and UDP port is 28444. The value is provisional, and operators can change it in the node configuration.

Decoders return `ErrInvalid` for malformed data and `ErrLimit` when a protocol limit is exceeded. Check them with `errors.Is`. `ErrBusy` reports that local resources are unavailable.

## Flow

```text
sender:    message value -> Bytes or Page -> Write(type, payload) -> stream
receiver:  ReadHeader -> CheckSize -> read exactly that payload -> ParseStatus, ParseLocator...
```

`CheckSize` runs before allocating the payload, so a peer cannot force a large allocation with a false length.

## Ports and adapters

The functions use `io.Reader` and `io.Writer`, so any transport can carry the messages.

| Port | Adapter in the node |
| --- | --- |
| `io.Reader`, `io.Writer` | `transport.Stream` in `galben-p2p-transport`, over libp2p streams |
| `Exchanges` table | `galben-p2p-service` registers one stream handler for each entry |

| Consumer | Uses |
| --- | --- |
| `galben-p2p-sync` | Locators and headers |
| `galben-p2p-compact` | Compact block modes and short identifiers |
| `galben-p2p-gossip` | Topic names and payload sizes |
| `galben-p2p-peers` | Request types, to apply their limits |
| `galben-config` | `DefaultPort` and `MaxGossipPayloadSize` |
| `galben-mempool`, `galben-ledger` | Short identifiers, page size and `Status` |

## Example

Save this as `example_test.go` in this directory and run `go test -run Example`.

```go
package p2p_test

import (
	"bytes"
	"fmt"

	"galben.org/node/internal/p2p"
)

func Example() {
	var stream bytes.Buffer
	// The first page of the mempool is requested without a cursor.
	if err := p2p.Write(&stream, p2p.MessageGetMempool, nil); err != nil {
		panic(err)
	}
	fmt.Printf("% x\n", stream.Bytes())

	kind, size, err := p2p.ReadHeader(&stream)
	fmt.Println(kind == p2p.MessageGetMempool, size, err)
	fmt.Println(p2p.Lookup(kind).Protocol)
	// Output:
	// 0d 00 00 00 00
	// true 0 <nil>
	// /galben/mempool/1.0.0
}
```

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The Galben module versions pinned in `go.mod`, from the module cache or a configured proxy. To work on several modules together, add their sibling checkouts to a local Go workspace.

## Build

This is a library, so `go build` only checks that it compiles. Build it once for each profile:

```sh
go build ./...
go build -tags=testnet ./...
```

## Testing

Run both build profiles from this repository directory:

```sh
go test ./...
go test -tags=testnet ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
