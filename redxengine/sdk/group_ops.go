package sdk

import "context"

func (c *Client) GetGroupInviteInfo(ctx context.Context, code string) (any, error) {
	return c.core.GetGroupInviteInfo(ctx, code)
}
func (c *Client) GetGroupInviteLink(ctx context.Context, jid string, reset bool) (string, error) {
	return c.core.GetGroupInviteLink(ctx, jid, reset)
}
func (c *Client) RevokeGroupInvite(ctx context.Context, jid string) (string, error) {
	return c.core.RevokeGroupInvite(ctx, jid)
}
func (c *Client) JoinGroupWithInvite(ctx context.Context, code string) (string, error) {
	return c.core.JoinGroupWithInvite(ctx, code)
}
func (c *Client) SetGroupLocked(ctx context.Context, jid string, locked bool) error {
	return c.core.SetGroupLocked(ctx, jid, locked)
}
func (c *Client) SetGroupAnnounce(ctx context.Context, jid string, announce bool) error {
	return c.core.SetGroupAnnounce(ctx, jid, announce)
}
func (c *Client) SetGroupJoinApprovalMode(ctx context.Context, jid string, enabled bool) error {
	return c.core.SetGroupJoinApprovalMode(ctx, jid, enabled)
}
func (c *Client) SetGroupMemberAddMode(ctx context.Context, jid, mode string) error {
	return c.core.SetGroupMemberAddMode(ctx, jid, mode)
}
func (c *Client) SetGroupDescription(ctx context.Context, jid, description string) error {
	return c.core.SetGroupDescription(ctx, jid, description)
}
func (c *Client) GetGroupRequestParticipants(ctx context.Context, jid string) (any, error) {
	return c.core.GetGroupRequestParticipants(ctx, jid)
}
func (c *Client) UpdateGroupRequestParticipants(ctx context.Context, jid string, participants []string, action string) (any, error) {
	return c.core.UpdateGroupRequestParticipants(ctx, jid, participants, action)
}
func (c *Client) GetSubGroups(ctx context.Context, community string) (any, error) {
	return c.core.GetSubGroups(ctx, community)
}
func (c *Client) GetLinkedGroupsParticipants(ctx context.Context, community string) (any, error) {
	return c.core.GetLinkedGroupsParticipants(ctx, community)
}
func (c *Client) LinkGroup(ctx context.Context, parent, child string) error {
	return c.core.LinkGroup(ctx, parent, child)
}
func (c *Client) UnlinkGroup(ctx context.Context, parent, child string) error {
	return c.core.UnlinkGroup(ctx, parent, child)
}
