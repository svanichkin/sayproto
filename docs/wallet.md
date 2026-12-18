# The wallet: stars, who sells them, who spends them

A draft. What is decided is written as decided; what is open is in the
last section. Services, their `IAM` and the `ui` model are `asking.md`
§4; the first sketch of the wallet is saycore's `docs/services-tz.md` §6,
which this page is to replace.

## 1. What a wallet is

A wallet is a node with the API `wallet` in its `IAM` (`asking.md` §4).
It keeps a ledger: how many stars each account has. **The account is
the Say address**: every request to the wallet is signed with the Say
node's key, so nobody can top up, spend or look at an account but its
owner.

| | |
| --- | --- |
| Unit | ★, a star: a wallet's own unit, bought for money and spent on services |
| Price | fixed in dollars by the wallet: 1★ = $X |
| Stars of two wallets | not the same thing: never moved, exchanged or added up between wallets |

## 2. Ours and the others

| | Ours (built in) | Another's |
| --- | --- | --- |
| How Say knows it | its address is in Say, like the relay's | added like any service: an address or a link → `WHO` → `IAM` with `api.wallet` → «Add wallet» |
| Sells stars for | App Store / Google Play, USDT on TON and on Solana, Monero (changed to USDT) | its own ways, shown by its own `ui` screens |
| App Store, Google Play | **only here** | never: the money goes to the app's owner, and the stores forbid selling for another |

Say shows a balance per wallet. A service names the wallets it takes
(`pay.wallets` in its `IAM`); Say pays from one of those it has, and
offers to add one when it has none.

## 3. Selling stars in our wallet

Three ways: the stores, USDT, Monero. Nothing else: no card processor,
no Telegram Stars (both looked at and dropped, §7). Whatever comes in,
the wallet keeps dollars: USDT, or the stores' payouts.

### 3.1. App Store and Google Play

On iPhone, iPad and a Mac from the App Store; on Android from Google
Play. Consumable products `stars.100`, `stars.500`, … The receipt is
tied to the account by the store's own field: StoreKit 2
`appAccountToken`, Google's `obfuscatedAccountId`.

```
say    → wallet  ORDER {product: "stars.500"}               signed by the Say address
wallet → say     {order: "<uuid>"}                          remembered: uuid → account
say    → store   purchase(stars.500, appAccountToken=uuid)
store  → say     transaction, signed by Apple / Google
say    → wallet  TOPUP {jws}                                signed by the Say address
wallet           checks: the store's signature, the bundle id, the uuid is
                 its own order of this account, the transaction id unused
wallet → say     {stars: +500, balance}
say    → store   finish()                                   only now
```

A transaction Say has not finished is offered again by the store at the
next start; Say sends it again; the wallet answers with the balance and
adds nothing, the transaction id being spent. A refund by the store
(App Store Server Notifications, Google's RTDN) takes the stars back,
down to zero.

### 3.2. USDT, on TON and on Solana

For everyone else: Android without Play, Windows, Linux, a Mac not from
the App Store — and anyone who likes it better.

**Only USDT, only two networks: TON and Solana.** One coin keeps the
money in dollars (the price does not move, nothing to change); two
networks with addresses of their own kinds mean a sender cannot pick a
wrong one: an exchange or a wallet will not send to a TON address over
Solana, nor the other way. Networks whose addresses look the same
(Ethereum, BNB, Polygon, Arbitrum: `0x…` on all) are not taken: there a
wrong network is the usual way money is lost.

| | TON | Solana |
| --- | --- | --- |
| Token | USDT (jetton, Tether's) | USDT (SPL, mint `Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB`) |
| Where people have it | Telegram's wallets, Tonkeeper, MyTonWallet, exchanges | Phantom, Solflare, exchanges |
| Fee, paid by the sender | ~$0.05–0.15 | ~$0.001 (+ ~0.002 SOL the first time an address gets USDT) |
| Link that opens a wallet filled in | `ton://transfer/<address>?jetton=<USDT master>` | `solana:<address>?spl-token=<USDT mint>` |
| Final | seconds | seconds |

**Every account gets its own address in each network**, kept for good.
A transfer is the account's by the address it came to: no comment to
forget, no order to make, any amount at any time.

```
say    → wallet  ADDRESS                                    signed by the Say address
wallet → say     {ton: "UQ…", solana: "7x…", rate: "<★ per USDT>"}
                 the next two unused addresses of the pool, now this account's
say              shows per network: the address, its QR, «Copy», «Open wallet»
                 (the link above), and in large letters «USDT only, network TON»
user   → chain   sends USDT from any wallet or exchange
wallet           watches its addresses; a USDT transfer to an account's address,
                 final → +amount × rate stars; the transaction id kept, credited once
say    → wallet  BALANCE                                    → {balance}
```

**The pool of addresses.** TON and Solana keys are ed25519: new
addresses cannot be made from a public key alone, as in Bitcoin's or
Tron's xpub. So the addresses are made ahead, off the server:

- on the owner's machine, from one seed kept in `~/Vault/Secrets/Keys`,
  N addresses per network (10 000 to start), index → address;
- the server gets the list of addresses only. It hands them out and
  watches them; it can spend nothing, and a server taken holds no money;
- when the pool runs low the wallet says so, and more are made the same
  way.

**Gathering.** The money stays on the accounts' addresses until the
owner gathers it, by hand, on the owner's machine, with the seed: one transfer
per address that holds anything, to one address of the owner's. It costs the
network's fee plus, on TON, a little TON to the address first (a jetton
moves only with TON for gas): ~$0.1 an address on TON, less than a cent
on Solana. Gathered seldom, in large sums.

**What goes wrong, and what the wallet does:**

| | |
| --- | --- |
| Another coin to the address (TON, SOL, USDC, …) | not credited; listed for the owner, sent back or credited by hand |
| USDT over a third network | cannot arrive: the address is not of that network; the sender's wallet refuses |
| A transfer not yet final | not credited until it is |
| The same transaction seen twice | credited once: by its id |
| Tether freezes an address | the money on it is lost; one more reason to gather often enough |

No refunds by the wallet: a transfer is final. Stars unspent are not
paid back in USDT (open, §8).

### 3.3. Monero, changed to USDT on its way in

For those who want their payments private. The wallet does not keep
XMR: its price moves, and ★ are priced in dollars. So the XMR is
changed to USDT before it reaches the wallet, by an exchange service
(an instant swap: ChangeNOW, FixedFloat, or Trocador, which asks
several), with a **fixed rate**: the service promises the USDT the
moment the order is made.

```
say       → wallet    XMR {stars: 1000}                       signed by the Say address
wallet    → swap      order: XMR → USDT on TON, fixed rate,
                      to: this account's TON address (§3.2),
                      amount out: the USDT for 1000★
swap      → wallet    {id, deposit: "8…" (XMR address), amount in: 0.0821 XMR, until}
wallet    → say       {deposit, amount, until}
say                   shows: the XMR address, its QR, «Copy»,
                      the link monero:8…?tx_amount=0.0821, time left
user      → Monero    sends 0.0821 XMR
swap                  sees it, sends the USDT
TON       → wallet    USDT to the account's address → credited as in §3.2
```

- The wallet holds no Monero key, runs no Monero software, watches no
  Monero chain: what arrives is USDT, to an address it already watches.
- The swap's id is kept with the order, to answer «where is my
  money» and to ask the service when an order is stuck.
- The swap's fee and spread (≈ 0.5–2%) are in the XMR amount the user
  is shown: the wallet receives the USDT for the stars, whole.

**What goes wrong:**

| | |
| --- | --- |
| Sent less, or after `until` | the swap changes at a floating rate or sends the XMR back (to a refund address, if the order has one; open, §8); the wallet credits whatever USDT arrives |
| The swap holds the money «for a check» | the user's XMR is stuck at the swap, not at the wallet; Say shows the swap's id and where to write |
| The swap is down | the wallet asks another; through Trocador that is done for it |

**Not taken:** keeping a Monero wallet of our own (a view-only
`monero-wallet-rpc`, a subaddress per account) and changing the XMR
later — the price would move on us meanwhile; and changing it on the
server as soon as it comes — that needs the key that spends on the
server.

## 4. The wallet's API

Messages are JSON lines like `WHO`'s, each signed by the Say address
(how: as the relay's, saycore's `network/relay`). Draft names:

| Request | Answer | |
| --- | --- | --- |
| `BALANCE` | `{balance}` | |
| `ORDER {product}` | `{order}` | §3.1 |
| `TOPUP {jws}` | `{stars, balance}` | §3.1 |
| `ADDRESS` | `{ton, solana, rate}` | §3.2 |
| `XMR {stars}` | `{deposit, amount, until, id}` | §3.3 |
| `HISTORY {after}` | `{items: [{at, stars, why}]}` | top-ups and spends |
| `ALLOW {service, max}` / `DENY {service}` / `ALLOWED` | | which services may take stars, how many a minute at most (services-tz §6.2) |

Its `IAM`:

```json
"wallet": {"v": 1, "state": "ready",
  "unit": {"sign": "★", "name": {"en": "stars", "ru": "звёзды"}},
  "buy": ["store", "usdt-ton", "usdt-solana", "xmr"],
  "ui": {"rev": 1, "place": ["settings"], "start": "main", "screens": {}}}
```

`buy` lists the ways the wallet sells: Say draws `store`, `usdt-ton`,
`usdt-solana`, `xmr` itself (money and keys are not left to screens a node
sends); everything else a wallet does is its `ui`. `store` is taken
from our wallet alone.

## 5. Spending: vouchers

A service is paid per minute of work it does — a call through a
gateway, say. The wallet cannot see that the work is done; Say can, so
Say signs for it:

```
say    → wallet   HOLD {service, max}            signed; within ALLOW
wallet → say      {hold}                         max stars frozen on the account
say    → service  HELLO … hold=<hold>
say    → service  every 10 s: {hold, total: N}   signed by the Say address, N growing
service           stops the work when vouchers stop coming
service → wallet  CLAIM {last voucher}           at the end
wallet            checks the signature and the hold → takes N, frees the rest
```

A service can take no more than the last voucher Say signed; Say loses
no more than one interval's work if the service stops. A hold with no
claim is freed after a while (services-tz's 65 s). This replaces
services-tz's `WALLET MINUTE`, where the wallet took the gateway's word.

## 6. Where it is kept

The ledger is written before any answer; a top-up and a claim are each
one transaction with the id that makes it once. The server holds no key
that moves money: the stores' receipts are checked with their public
keys, the chains are only watched.

## 7. Looked at and dropped

| | Why not |
| --- | --- |
| A card processor (Lava.top and the like) | 8% and more, weak documentation, an agreement and a legal entity for most |
| Telegram Stars as a cashier | 30–40% lost between what the buyer pays and what comes out (≈ $13 per 1000 ⭐, 21 days later) |
| Tron, Ethereum and other `0x…` networks | Tron: $1–3 a transfer and to gather; `0x…`: one address on many networks, money sent over a wrong one |
| Smart contracts for spending | the chain cannot see a call; Say's vouchers do the same with no chain |

## 8. Open

- USDC on Solana as well as USDT?
- Can Telegram's custodial @wallet open the `ton://` link, or only «Copy»?
- Paying unspent stars back in USDT: never, or on request by hand?
- Price of ★, and the store products' sizes.
- Which swap: Trocador (several behind one API) or one service; their
  API keys go to `~/Vault/Secrets/Keys`.
- Monero: ask the user for a refund address, or leave refunds to the
  swap's support?
- How a third-party wallet's stars are bought is its own; does Say show
  anything for it but its `ui`?
