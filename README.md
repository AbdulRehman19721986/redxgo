# REDXGO

**Developer:** Abdul Rehman Rajpoot

REDXGO is a Go-based foundation for a fast, reliable WhatsApp automation bot.

## Included foundation

- Go-native WhatsApp connection and phone pairing.
- Default REDXGO pairing code: `REDXMINI`.
- Custom eight-character pairing codes.
- Persistent device sessions and reconnect support through the Go transport layer.
- Message events, View Once metadata, encrypted media download, and message-secret handling.
- A small adapter package for using the transport from REDXGO bot code.

## Pairing adapter

The REDXGO adapter exposes a simple pairing function:

```go
code, err := whatsapp.PairPhone(ctx, client, "+<country><number>")
if err != nil {
    return err
}
fmt.Println(code)
```

The default code is `REDXMINI`. Use `whatsapp.PairPhoneWithCode` when a different eight-character code is required.

## Build

```bash
go mod tidy
go test ./...
go build ./...
```

## Session safety

Keep the device database persistent between restarts. Back it up before upgrades. A newly created device record is a new login; load the existing device record to resume a linked session.

## Development status

The transport adapter and pairing integration are being prepared. Live account pairing, session recovery, View Once delivery, media decryption, and production bot workflows must be verified with a dedicated test account before production use.

## Developer

**Abdul Rehman Rajpoot**
