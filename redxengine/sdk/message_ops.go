package sdk

import "context"

// EditMessage edits a previously sent message in the specified chat.
func (c *Client) EditMessage(ctx context.Context, jid, messageID, text string) (string, error) {
	return c.core.EditMessage(ctx, jid, messageID, text)
}

// RevokeMessage revokes a message. Leave sender empty for the session's own
// message; provide the original sender JID for an admin deletion in a group.
func (c *Client) RevokeMessage(ctx context.Context, jid, sender, messageID string) (string, error) {
	return c.core.RevokeMessage(ctx, jid, sender, messageID)
}

// SendReaction adds or clears a reaction on a message. Pass an empty reaction
// to clear the current reaction.
func (c *Client) SendReaction(ctx context.Context, jid, sender, messageID, reaction string) (string, error) {
	return c.core.SendReaction(ctx, jid, sender, messageID, reaction)
}
