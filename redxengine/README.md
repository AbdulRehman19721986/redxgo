# REDX Go Engine

This directory contains the native Go port of the experimental REDX Universal Engine from
[RedxBaileys](https://github.com/AbdulRehman19721986/RedxBaileys/tree/main/universal).
It is built directly against this repository's REDX whatsmeow fork. It is a Go SDK and
JSON-lines sidecar, not a complete bot command/plugin runtime.

## Build and test

Requires Go 1.27.4 and CGO enabled (the SQLite driver is CGO-backed).

```sh
go test ./redxengine/...
go build -o ./bin/redx-engine ./redxengine/cmd/redx-engine
```

## Native Go SDK

Import `go.mau.fi/whatsmeow/redxengine/sdk`. The SDK owns a persistent SQLite device
store, supports reconnect/keepalive, emits typed-name event envelopes, and provides
methods for pairing, sending, group operations, presence, receipts, and media download.
Advanced callers can use `Client.WhatsmeowClient()` to access the full public whatsmeow
protocol API while keeping the REDX SDK responsible for the session lifecycle.
See [examples/native-go](examples/native-go/main.go).

Use a separate SQLite database path for every WhatsApp account. Existing Baileys auth
files are not compatible with whatsmeow's device/Signal store. The first Go connection
must be paired as a new linked device; keep the old Baileys auth directory untouched
until the new session has been verified.

## Implemented in this initial Go port

- Persistent SQLite session storage and Whatsmeow device reuse.
- REDX Android-phone companion profile and Android 15 identity.
- QR events and phone-link pairing, including the REDX eight-character custom code
  through the REDX whatsmeow fork.
- Text, image, video, audio, document, legacy buttons, polls, locations, and contacts.
- Group metadata/list/create/leave, participant management, invite-link lookup/revoke/join, join-request approvals, group lock/announce/member-add settings, description, and community group linking queries.
- Online/offline presence, composing/paused chat presence, presence subscription.
- Read/played receipts and encrypted media download.
- Message edit, revoke/delete, and reaction operations through the native SDK and JSONL sidecar.
- Incoming connection, pair, message, receipt, presence, group, joined-group and
  history-sync event envelopes, including the REDX `CIPHERTEXT` stub for an unavailable
  View Once fanout (`view_once_unavailable`).
- Versioned JSONL IPC, request timeouts on the client side, bounded event queue,
  graceful close, and deterministic CLI tests.

## Not yet full Baileys parity

The following RedxBaileys behaviors are not implemented by this Go adapter yet, even
where the underlying whatsmeow protocol library has related primitives:

- Full Baileys `makeWASocket` compatibility and exact event/message payload snapshots.
- Forward/retry/ACK, media-update events, and complete Baileys message-update semantics.
- The bot-side `.vv` command and Chrome Ubuntu → Android handoff. The Go transport maps
  the unavailable View Once stub; the complete bot-side handoff is still outside this SDK.
- Communities, business catalog/order APIs, newsletter operations, calls, labels,
  privacy/blocklist/profile/status APIs, and the full chat-modification surface.
- Group photo operations, remaining community creation/settings, and exact Baileys group-event payload parity.
- Full history/app-state sync and all PN/LID migration and reconnect edge cases.
- Binary streaming IPC for large media; the initial JSONL path uses a local file for
  downloaded data and limits in-memory media payloads.
- Migration of Baileys auth into a whatsmeow SQL store.

The authoritative source inventory is in
[RedxBaileys API parity checklist](https://github.com/AbdulRehman19721986/RedxBaileys/blob/main/docs/BAILEYS-API-PARITY.md).
Do not switch production bots to this Go adapter until each required feature has
fixture-based tests and a live test-account validation.

## Licensing

The Whatsmeow protocol core remains under its upstream MPL-2.0 terms and notices.
Keep the REDX Go adapter in this separate directory and preserve the notices in
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). Review the combined distribution
and MPL-2.0 source obligations before publishing binaries.
