# Who is there: what a node says of itself, and to whom

Two kinds of node listen on port 7777 ([protocol.md](protocol.md), «The
port»), and they answer differently:

| Asked | When it answers | What it says |
| --- | --- | --- |
| a person's Say, in a call | only once the caller's pass is accepted (§1) | its name, version, free or busy, its card |
| a person's Say, merely asked | never | nothing |
| a service (a phone gateway, a wallet, the relay) | always | who it is, what it can do, its screens |

So nobody can ask when a person is online, in a call or on which version;
until passes are built, a call still tells (§1.1). A service has nothing to hide, and Say has to
know what it can do before using it: that is `WHO` (§2).

| Part | State |
| --- | --- |
| A person's Say answers no question outside a call | done, protocol 25 |
| Passes (§1.2) | decided, not built |
| `WHO`, `IAM`, `CARD` for services (§2–§7) | proposed, in no release; needs a protocol version of its own when built |

The call itself is [protocol.md](protocol.md); a call to a service, saycore's
`docs/services.md`; the wallet, [wallet.md](wallet.md).

## 1. A person's Say

### 1.1. Today (protocol 25)

The first line of a connection is `HELLO` (a call), or it gets no answer
and the connection is closed: `WHO` too. Say asks nobody whether they are
online and shows no such thing. A call goes to every device of the person
at once, and the relay is asked to wake each of them.

In a call the two sides introduce themselves:

| What | Where |
| --- | --- |
| name, version, protocol, codec | the caller's in `HELLO`, the other's in `RING` and `OK` |
| busy | `BUSY` |
| versions that do not fit | `INCOMPATIBLE` |
| the card (vCard) | frame `0x12`, once, after `OK` |

In ghost mode the name is `ghost`, and there is no version and no card.

What is missing: all this is told to **anyone** who calls. Passes close that.

### 1.2. With passes

A pass is what a person gives another to be called by them: one for each
person, good for all the devices of both.

| Pass | Who has it | Good when |
| --- | --- | --- |
| personal | whom it was given to: a contact, someone talked to, someone invited | until it is switched off |
| open | anyone: worked out from the address | only while «Who can call me» is «Everyone» |

The pass is checked before anything is said:

```
caller → HELLO with the call's random number and hash(pass + number)
          caller's address forbidden         → closed, no line
          personal pass, switched on         → go on
          open pass, «Everyone»              → go on
          anything else                      → closed, no line
callee → INCOMPATIBLE, BUSY or RING, as today; then OK and the card
```

- **Refused is silence:** no name, no version, no «busy», nothing on the
  screen and nothing in the history of the one called. To the caller it
  looks like nobody there.
- **A ban is stronger than a pass.**
- **The pass itself never goes over the network** in a call, only the hash
  for that call: overheard, it is of no use again.
- **The card** holds only what this person may see (photo, about, birthday).
- **A phone asleep:** the relay checks a print of the same pass before it
  sends the push. With the print it can wake the phone, not call it. Refused,
  the phone stays asleep.

How passes are given, kept and switched off will be described with their
code.

## 2. Asking a service: the exchange

A connection of its own to the service's port: one line each way, then the
service closes. It begins no call and takes no line.

```
→  WHO <request JSON>\n
←  IAM <answer JSON>\n

→  CARD {}\n
←  CARD <card JSON>\n
```

| Rule | Value |
| --- | --- |
| Who is answered | anyone, alike, contact or not |
| Encoding | UTF-8; each JSON on one line |
| Size | request ≤ 4 KiB, answer ≤ 64 KiB |
| Waits | the service reads the request within 10 s; Say waits 5 s for the answer |
| Unknown keys and APIs | ignored: a newer service may add them |
| Closed with no line | a person's Say, a service older than `WHO`, or not Say at all: Say cannot tell which |

The request:

```json
{"name": "say-gui", "proto": 26, "min": 24, "app": "3.2.0"}
```

| Key | Type | Meaning |
| --- | --- | --- |
| `name` | string | the asker's program: `say-gui` (the window), `say-terminal`, `say-ios`, `say-android` |
| `proto`, `min` | int | the protocol it speaks, the oldest it talks to |
| `app` | string | its version |
| `ui` | bool | optional: `true` asks for the screens too (§4.4); without it, only their revision |

It says nothing of the person: no name, no card, no language. (The version
numbers in the examples are only examples.)

## 3. The answer: `IAM`

```json
{
  "name": "sipway",
  "proto": 26,
  "min": 26,
  "app": "0.4.2",
  "api": {
    "voice": {"v": 1, "state": "ready"},
    "chat":  {"v": 1, "state": "ready"},
    "voip":  {"v": 1, "state": "ready", "ui": {"rev": 3}}
  },
  "card": "9f2c4e1ab07d5538"
}
```

| Key | Type | Meaning |
| --- | --- | --- |
| `name` | string | the program's code name: lowercase letters, digits and `-`, at most 32 characters (`sipway`, `say-wallet`, `say-relay`) |
| `proto` | int | the protocol it speaks |
| `min` | int | the oldest it talks to. The two can talk if `asker.proto ≥ min` and `proto ≥ asker.min` |
| `app` | string | the program's version |
| `api` | object | what it can do: its APIs, each with its version and state (§4) |
| `card` | string | the hash of its card (§5): Say asks `CARD` only when it has no card of that hash |

All are required.

## 4. `api`: what it can do

Each key is an API the service has; one it does not have is not there.

| Key | Type | Meaning |
| --- | --- | --- |
| `v` | int | the API's version. Each API changes apart from the others and from the call's protocol |
| `state` | string | whether it can be used now (§4.2) |
| `ui` | object | optional: its screens (§4.4) |
| `work` | object | optional: the work its requests carry (§7) |

An API may add keys of its own (`buy` and `unit` of `wallet`: `wallet.md` §4).

### 4.1. The APIs

| API | What it is | How it is used |
| --- | --- | --- |
| `voice` | voice calls to it | `HELLO video=0` |
| `video` | video calls to it | `HELLO` |
| `ghost` | it takes calls in ghost mode | `HELLO ghost=1` |
| `chat` | messages outside a call | saycore's `docs/services-tz.md` |
| `voip` | calls to numbers through it | `HELLO dial=<number>` |
| `wallet` | a wallet: balance, top-ups, paying services | `wallet.md` |
| `wake` | waking phones asleep: the relay's | the relay's `docs/protocol.md` |

### 4.2. The states

| State | Means | For example |
| --- | --- | --- |
| `ready` | can be used now | |
| `busy` | taken now | `voip`: all its lines are taken |
| `off` | has it, but not now | `voip`: outside its hours |
| `down` | broken, or what is behind it cannot be reached | `voip`: its trunk is down; `wallet`: its accounts; `wake`: Apple's or Google's push |

### 4.3. Examples

| Service | `api` |
| --- | --- |
| a phone gateway, all lines taken | `voice` `busy`, `chat` `ready`, `voip` `busy` |
| a phone gateway, its trunk down | `voice` `off`, `chat` `ready`, `voip` `down` |
| a wallet | `chat` `ready`, `wallet` `ready` |
| the relay | `wake` `ready` |

### 4.4. `ui`: the API's screens

An API that needs screens of its own describes them in `ui`: a service's
dial pad, its tariffs, its settings. Say draws them with its own menu, in
every look (the window, the terminal, the system's on a Mac, iPhone,
Android, Windows, Linux), as it draws its own menus: lines, fields,
choices, switches. The APIs Say knows itself (`voice`, `video`, `ghost`,
`chat`) have no `ui`.

The screens are asked only when needed: `WHO` with `"ui": true` (when a
service is added or opened, or its `rev` changed). Without it each API
with screens gives only `{"rev": n}`.

```json
"voip": {
  "v": 1, "state": "ready",
  "ui": {
    "rev": 3,
    "place": ["calls", "settings"],
    "start": "main",
    "screens": {
      "main": {"title": "Телефон", "items": [
        {"id": "number", "kind": "field", "name": "Номер", "format": "e164", "history": true},
        {"id": "call", "kind": "call", "name": "Позвонить", "dial": "$number", "video": false},
        {"id": "rate", "kind": "text", "name": "Цена", "value": {"op": "RATES", "args": {"dial": "$number"}, "key": "per_min"}},
        {"id": "rates", "kind": "open", "name": "Тарифы", "screen": "rates"}
      ]},
      "rates": {"title": "Тарифы", "items": [
        {"kind": "list", "value": {"op": "RATES", "key": "rates"}, "row": ["$prefix", "$per_min"]}
      ]},
      "settings": {"title": "Телефон", "items": [
        {"id": "callerid", "kind": "choice", "name": "Мой номер", "choices": [{"value": "hide", "name": "Скрыть"}, {"value": "show", "name": "Показать"}], "set": {"op": "SET", "args": {"key": "callerid", "value": "$callerid"}}}
      ]},
      "incall": {"items": [
        {"kind": "keypad", "send": "DTMF"},
        {"id": "hold", "kind": "switch", "name": "Удержание", "send": "HOLD"}
      ]}
    }
  }
}
```

| Key | Type | Meaning |
| --- | --- | --- |
| `rev` | int | the screens' revision: a new one, and Say asks for them again |
| `place` | string[] | where the API shows: `calls` (a line in the first column's calls), `contacts` (its card), `settings` (Settings → Services, its `settings` screen) |
| `start` | string | the screen its line opens |
| `screens` | object | the screens by name. Names with a meaning: `settings` (in Settings), `incall` (the call's menu while a call to it is on) |
| `title` | string or object | a screen's title; in several languages as `{"ru": "…", "en": "…"}`, Say showing its own |
| `items` | object[] | its lines, in order |

An item's `kind` (each is a kind of line Say's menu has):

| `kind` | Say's line | Keys |
| --- | --- | --- |
| `text` | a line that only tells | `name`, `value` |
| `field` | a field to type in | `id`, `name`, `format` (`text`, `e164`, `digits`), `history` (offer what was typed before) |
| `choice` | a line opening ticked choices | `id`, `name`, `choices` [{`value`, `name`}], `set` |
| `switch` | a line with ✓ / x | `id`, `name`, `set` or `send` |
| `open` | a line opening another screen | `name`, `screen` |
| `list` | lines from an answer | `value` (an array), `row` (what each line shows) |
| `button` | a line that does something | `name`, `do` |
| `call` | the call line (📞) | `name`, `dial`, `video` |
| `keypad` | the digits, in a call | `send` |

Values:

| Form | Means |
| --- | --- |
| `"…"` | the text as is |
| `"$id"` | what the item `id` holds now (a field typed, a choice made); in a `list` row, the row's key |
| `{"op": …, "args": {…}, "key": …}` | asked of the API: a request line `<API> <op> args…` (`docs/services-tz.md`), the answer's `key` |

Doing:

| Key | Does |
| --- | --- |
| `set`, `do` | a request to the API: `{"op": …, "args": {…}}`; its answer refreshes the screen |
| `send` | a service message in the call (frame `0x14`): `DTMF d=…`, `HOLD on=1/0` |
| `dial` | the call: `HELLO dial=<value>`, a voice call unless `video` is true |

A screen may hold at most 64 items; all of `ui` must fit the answer's
64 KiB, pictures excepted (none: icons are the card's).

## 5. `card`: how to show it

A service's card is JSON, at most 64 KiB; each look of Say draws it its own
way. It is not a person's card: that one is a vCard and goes only in a call
(§1).

```json
{"kind": "service", "name": {"ru": "Телефон", "en": "Phone"}, "photo": "<JPEG, base64>",
 "note": {"ru": "Звонки на обычные номера", "en": "Calls to ordinary numbers"}, "api": "voip"}
```

| Key | Meaning |
| --- | --- |
| `kind` | `service` |
| `name` | the name shown: a string, or several languages by code |
| `photo` | its icon, JPEG, at most 32 KiB |
| `note` | a line about it, in one language or several |
| `api` | the API it is for (`voip`, `wallet`, `wake`…) |

Unknown keys are ignored. The hash in `IAM` is the first 16 hex digits of
SHA-256 of the card's JSON as sent.

## 6. When Say asks, and what it does with the answer

| When | Asked |
| --- | --- |
| The person adds a service by its address or link | `WHO` with `ui`, then `CARD` |
| The person opens an added service | `WHO`; with `ui` if `rev` is new; `CARD` if the hash is new |
| Before a call through a service | `WHO`: whether it can take it now |

Say asks only by the person's own act: no rounds, and a link opened asks
nothing by itself. A contact is never asked. An address in «Call an
address» is called at once, as today; that it is a service shows in the
call (`svc=` in `RING`).

| Answer | Say |
| --- | --- |
| `proto`, `min` do not fit | says which side to update; no call |
| `card` | shows the service's name and icon, «Add service» |
| `api` | shows what the service has; what is `busy`, `off` or `down` is shown so and cannot be chosen |
| `ui` | draws its screens |
| no line | adding: says that no service answers at this address. An added one: shown as not answering |

## 7. The relay

The relay is a service. It would answer `WHO` on the port all nodes have, 7777: a
first line beginning `WHO ` or `CARD ` is answered as above, anything else is
its own protocol. The two do not mix: its frames begin with the byte 0 or 1.

```
IAM {"name":"say-relay","proto":26,"min":26,"app":"1.4.0","api":{"wake":{"v":1,"state":"ready","work":{"bits":20,"ops":["wake"]}}},"card":"4e1a90c2d7736bf5"}
```

`work` says which of the relay's requests carry work and how much, so that
the relay can raise it with no new Say. `state` goes to Settings →
Diagnostics.

`WHO` tells of the relay alone. The relay does not say who is registered
with it: `wake` gets the same answer for a phone and for a computer.
Phones are not knocked on with `WHO`: a phone woken is called with `HELLO`,
as any device.

## 8. What this guards, and what not

| Threat | What stops it |
| --- | --- |
| Watching when a person is online or talking | a person's Say answers no question; after passes, a caller refused gets silence |
| Asking many addresses to find people and their versions | the same. Until passes, a call still tells |
| A link or an address given to us to learn who we are | nothing is asked without the person's act, and `WHO` carries only the program and its version |
| A service passing for another | the address is proven by Yggdrasil. The name and icon are only what the service says |

What it does not hide:

- **Our address from a service we ask:** any connection shows it.
- **That a device is on:** Say still accepts a connection on its port before
  it closes it, so a program made for it can see that something listens
  there.

## 9. In the code

Packages `who`, `card` and `work` of this module were written to the draft
before this one, where a person's Say answered `WHO` as well: contacts in
full, strangers for work. Say uses only `work` so far, for the relay's
`wake`. To match this page `who.Node` keeps only its service side, and the
work for `WHO`, the contacts, the ghost mode and the strangers' limits go.

## 10. Where this comes from

| Here | Before |
| --- | --- |
| `WHO` / `IAM`: what a service is and can do | XMPP Service Discovery (XEP-0030) |
| The card's hash, the card asked when it changed | XMPP Entity Capabilities (XEP-0115), vCard avatars (XEP-0153) |
| Passes | the tickets of Reticulum's LXMF |
| Silence to those without one | Tor onion services with client authorisation |
