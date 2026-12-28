# galben-p2p

Defines the shared wire protocol for Galben peer-to-peer communication.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/p2p`).

## Features

- Message framing, type codes and size checks
- Peer status and block locator encoding
- Header parsing, transaction identifiers and pagination

See [Wire protocol](PROTOCOL.md) for message layouts, limits and versioning.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The related Galben modules in sibling directories, using the shared Go workspace.

## Testing

Run from this repository directory:

```sh
go test ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
