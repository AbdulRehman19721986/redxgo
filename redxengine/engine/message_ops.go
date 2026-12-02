package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"

	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
)

// EditMessage edits one of this session's previously sent messages.
// Whatsmeow constructs the protocol edit envelope and handles encryption.
func (c *Client) EditMessage(ctx context.Context, jid, messageID, text string) (string, error) {
	client, err := c.protocolClient()
	if err != nil {
		return "", err
	}
	chat, err := types.ParseJID(jid)
	if err != nil {
		return "", fmt.Errorf("invalid chat JID: %w", err)
	}
	messageID = strings.TrimSpace(messageID)
	if messageID == "" {
		return "", errors.New("message id is required")
	}
	if strings.TrimSpace(text) == "" {
		return "", errors.New("edited message text is required")
	}

	edit := client.BuildEdit(chat, types.MessageID(messageID), &waE2E.Message{
		Conversation: optionalString(text),
	})
	response, err := client.SendMessage(ctx, chat, edit)
	if err != nil {
		return "", fmt.Errorf("send message edit: %w", err)
	}
	return string(response.ID), nil
}

// RevokeMessage deletes/revokes a message. Pass sender="" for the bot's own
// message; pass the original sender JID when revoking another group member's
// message as an administrator.
func (c *Client) RevokeMessage(ctx context.Context, jid, sender, messageID string) (string, error) {
	client, err := c.protocolClient()
	if err != nil {
		return "", err
	}
	chat, err := types.ParseJID(jid)
	if err != nil {
		return "", fmt.Errorf("invalid chat JID: %w", err)
	}
	messageID = strings.TrimSpace(messageID)
	if messageID == "" {
		return "", errors.New("message id is required")
	}
	var senderJID types.JID
	if strings.TrimSpace(sender) != "" {
		senderJID, err = types.ParseJID(strings.TrimSpace(sender))
		if err != nil {
			return "", fmt.Errorf("invalid original sender JID: %w", err)
		}
	}
	response, err := client.SendMessage(ctx, chat, client.BuildRevoke(chat, senderJID, types.MessageID(messageID)))
	if err != nil {
		return "", fmt.Errorf("revoke message: %w", err)
	}
	return string(response.ID), nil
}

// SendReaction adds or removes a reaction. Use reaction="" to clear the
// current reaction. Newsletter reactions require the dedicated newsletter API.
func (c *Client) SendReaction(ctx context.Context, jid, sender, messageID, reaction string) (string, error) {
	client, err := c.protocolClient()
	if err != nil {
		return "", err
	}
	chat, err := types.ParseJID(jid)
	if err != nil {
		return "", fmt.Errorf("invalid chat JID: %w", err)
	}
	if chat.Server == types.NewsletterServer {
		return "", errors.New("use the newsletter reaction API for newsletter messages")
	}
	messageID = strings.TrimSpace(messageID)
	if messageID == "" {
		return "", errors.New("message id is required")
	}
	var senderJID types.JID
	if strings.TrimSpace(sender) != "" {
		senderJID, err = types.ParseJID(strings.TrimSpace(sender))
		if err != nil {
			return "", fmt.Errorf("invalid original sender JID: %w", err)
		}
	}
	response, err := client.SendMessage(ctx, chat, client.BuildReaction(chat, senderJID, types.MessageID(messageID), reaction))
	if err != nil {
		return "", fmt.Errorf("send reaction: %w", err)
	}
	return string(response.ID), nil
}
