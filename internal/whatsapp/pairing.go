// Package whatsapp provides the REDXGO adapter for WhatsApp phone pairing.
package whatsapp

import (
	"context"

	"go.mau.fi/whatsmeow"
)

const DefaultPairingCode = whatsmeow.DefaultREDXPairingCode

// PairPhone starts phone linking with REDXGO's default pairing code.
func PairPhone(ctx context.Context, client *whatsmeow.Client, phone string) (string, error) {
	return PairPhoneWithCode(ctx, client, phone, DefaultPairingCode)
}

// PairPhoneWithCode starts phone linking with an eight-character pairing code.
// An empty code uses REDXGO's default code. The client must already be connected
// and its QR event must have arrived before this function is called.
func PairPhoneWithCode(ctx context.Context, client *whatsmeow.Client, phone, code string) (string, error) {
	return client.PairPhoneWithCode(
		ctx,
		phone,
		code,
		true,
		whatsmeow.PairClientChrome,
		"Chrome (Android)",
	)
}
