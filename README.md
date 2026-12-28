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

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The Galben module versions pinned in `go.mod`, from the module cache or a configured proxy. To work on several modules together, add their sibling checkouts to a local Go workspace.

## Testing

Run both build profiles from this repository directory:

```sh
go test ./...
go test -tags=testnet ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
