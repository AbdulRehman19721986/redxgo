# REDXGO WhatsApp integration

## Phone pairing

1. Create a persistent SQL device store.
2. Load or create the device record and create the client.
3. Register event handlers and connect the client.
4. Wait for the QR event before requesting a phone-linking code.
5. Call `whatsapp.PairPhone(ctx, client, phone)` to use `REDXMINI`, or `whatsapp.PairPhoneWithCode(ctx, client, phone, code)` for a custom eight-character code.
6. Keep the same SQL device record and database across restarts.

## Session recovery

The device database must remain durable. On restart, load the existing device record and reconnect with it. Do not create a new device record for every restart. Back up the database before upgrades.

## View Once and media

- Handle incoming message events and inspect their View Once metadata.
- Download media only when the linked device actually receives the media payload.
- Treat an unavailable View Once fanout as unavailable; do not request a resend for an intentional unavailable event.
- Preserve the original message context and message secret when storing messages that may later require secret-encrypted edit decryption.
- Keep authorization, reply behavior, and the `.vv` command in the REDXGO bot layer.

## Encryption and storage

Use the transport's native Signal sessions, media encryption, and SQL-backed device store. Do not copy authentication files from a different runtime into this database; the formats are not compatible and a fresh phone pairing is required.

## Verification

Before production use, test phone pairing, restart recovery, normal messages, View Once events, media download, and encrypted edits with a dedicated account. The adapter does not claim that these live workflows have already passed.
