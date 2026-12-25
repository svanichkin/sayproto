# sayproto

What Say nodes say to each other, as a Go module of its own: the
protocol's documents and the code both sides need. Pure Go, no cgo, no
dependencies beyond the standard library.

```
go get github.com/svanichkin/sayproto
```

| Package | What it is |
| --- | --- |
| `who` | `WHO` / `IAM` / `CARD`: asking a node whether it is there, what program it runs and what it can do. `Node` answers by the asker's address (contacts get everything, strangers the program alone, for work); `Asker` asks, does the work when asked, and keeps it while it may be used again |
| `card` | a node's card: JSON (kind, name in one language or several, picture, note, devices, a service's API), its hash as `IAM` gives it, its limits |
| `work` | proof of work, Hashcash's stamp: `SHA-256(asker "|" subject "|" minute "|" nonce)` with enough zero bits; finding, checking, and remembering works spent. The relay's `wake` uses it too |

Every node, a person's Say or a service, listens on one port: **7777**. The
one exception is in [docs/protocol.md](docs/protocol.md), «The port».

| Document | What it is |
| --- | --- |
| [docs/asking.md](docs/asking.md) | `WHO` (protocol 25): the exchange, request, answer, APIs and their states, the card, who gets what, older nodes, the relay as a node |
| [docs/protocol.md](docs/protocol.md) | the call between two Says (protocol 25): layers, `HELLO`, frames |
| [docs/wallet.md](docs/wallet.md) | the wallet (draft): stars, ours and others' wallets, selling through the stores, for USDT on TON and Solana, for Monero changed to USDT; spending by vouchers |

The relay's own protocol (registering phones, waking them, signing pushes
in two parts) is in the relay's `docs/protocol.md`.

## Answering

```go
node := &who.Node{
	Self:    myAddress,
	Answer:  func() who.Answer { return current() },  // states now
	Card:    func() card.Card { return myCard },
	Contact: contacts.Has,
	Bits:    work.Bits,
}
// The first line of a connection, read by the listener that also takes PING and HELLO:
verb, rest, _ := who.ReadLine(conn, who.MaxRequest+8)
if reply, ok := node.Reply(peerAddress, verb, rest, time.Now()); ok {
	conn.Write(reply)
}
conn.Close()
```

## Asking

```go
a := &who.Asker{Self: who.Request{Name: "say-gui", Proto: 25, Min: 24, App: "3.1.0"}, Me: myAddress, Dial: dial}
ans, err := a.Ask(ctx, address, !contacts.Has(address), false)
if err == nil && who.Can(myAnswer, ans) && ans.Ready("voice") { /* call */ }
```

## Tests

```
go test -race -cover ./...
```

Every package is covered in full.

## License

MIT
