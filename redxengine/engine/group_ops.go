package engine

import (
	"context"
	"errors"
	"fmt"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

func (c *Client) GetGroupInviteInfo(ctx context.Context, code string) (any, error) {
	client, err := c.protocolClient()
	if err != nil { return nil, err }
	if code == "" { return nil, errors.New("group invite code or URL is required") }
	return client.GetGroupInfoFromLink(ctx, code)
}

func (c *Client) GetGroupInviteLink(ctx context.Context, jid string, reset bool) (string, error) {
	client, err := c.protocolClient()
	if err != nil { return "", err }
	group, err := types.ParseJID(jid)
	if err != nil { return "", fmt.Errorf("invalid group JID: %w", err) }
	return client.GetGroupInviteLink(ctx, group, reset)
}

func (c *Client) RevokeGroupInvite(ctx context.Context, jid string) (string, error) {
	return c.GetGroupInviteLink(ctx, jid, true)
}

func (c *Client) JoinGroupWithInvite(ctx context.Context, code string) (string, error) {
	client, err := c.protocolClient()
	if err != nil { return "", err }
	if code == "" { return "", errors.New("group invite code or URL is required") }
	jid, err := client.JoinGroupWithLink(ctx, code)
	if err != nil { return "", err }
	return jid.String(), nil
}

func (c *Client) SetGroupLocked(ctx context.Context, jid string, locked bool) error {
	client, err := c.protocolClient()
	if err != nil { return err }
	group, err := types.ParseJID(jid)
	if err != nil { return fmt.Errorf("invalid group JID: %w", err) }
	return client.SetGroupLocked(ctx, group, locked)
}

func (c *Client) SetGroupAnnounce(ctx context.Context, jid string, announce bool) error {
	client, err := c.protocolClient()
	if err != nil { return err }
	group, err := types.ParseJID(jid)
	if err != nil { return fmt.Errorf("invalid group JID: %w", err) }
	return client.SetGroupAnnounce(ctx, group, announce)
}

func (c *Client) SetGroupJoinApprovalMode(ctx context.Context, jid string, enabled bool) error {
	client, err := c.protocolClient()
	if err != nil { return err }
	group, err := types.ParseJID(jid)
	if err != nil { return fmt.Errorf("invalid group JID: %w", err) }
	return client.SetGroupJoinApprovalMode(ctx, group, enabled)
}

func (c *Client) SetGroupMemberAddMode(ctx context.Context, jid, mode string) error {
	client, err := c.protocolClient()
	if err != nil { return err }
	group, err := types.ParseJID(jid)
	if err != nil { return fmt.Errorf("invalid group JID: %w", err) }
	memberMode := types.GroupMemberAddMode(mode)
	if memberMode != types.GroupMemberAddModeAdmin && memberMode != types.GroupMemberAddModeAllMember {
		return fmt.Errorf("invalid member add mode %q", mode)
	}
	return client.SetGroupMemberAddMode(ctx, group, memberMode)
}

func (c *Client) SetGroupDescription(ctx context.Context, jid, description string) error {
	client, err := c.protocolClient()
	if err != nil { return err }
	group, err := types.ParseJID(jid)
	if err != nil { return fmt.Errorf("invalid group JID: %w", err) }
	return client.SetGroupTopic(ctx, group, "", "", description)
}

func (c *Client) GetGroupRequestParticipants(ctx context.Context, jid string) (any, error) {
	client, err := c.protocolClient()
	if err != nil { return nil, err }
	group, err := types.ParseJID(jid)
	if err != nil { return nil, fmt.Errorf("invalid group JID: %w", err) }
	return client.GetGroupRequestParticipants(ctx, group)
}

func (c *Client) UpdateGroupRequestParticipants(ctx context.Context, jid string, participants []string, action string) (any, error) {
	client, err := c.protocolClient()
	if err != nil { return nil, err }
	group, err := types.ParseJID(jid)
	if err != nil { return nil, fmt.Errorf("invalid group JID: %w", err) }
	members := make([]types.JID, 0, len(participants))
	for _, raw := range participants {
		member, parseErr := types.ParseJID(raw)
		if parseErr != nil { return nil, fmt.Errorf("invalid participant %q: %w", raw, parseErr) }
		members = append(members, member)
	}
	var change whatsmeow.ParticipantRequestChange
	switch action {
	case string(whatsmeow.ParticipantChangeApprove):
		change = whatsmeow.ParticipantChangeApprove
	case string(whatsmeow.ParticipantChangeReject):
		change = whatsmeow.ParticipantChangeReject
	default:
		return nil, fmt.Errorf("unsupported group request action %q", action)
	}
	return client.UpdateGroupRequestParticipants(ctx, group, members, change)
}

func (c *Client) GetSubGroups(ctx context.Context, community string) (any, error) {
	client, err := c.protocolClient()
	if err != nil { return nil, err }
	jid, err := types.ParseJID(community)
	if err != nil { return nil, fmt.Errorf("invalid community JID: %w", err) }
	return client.GetSubGroups(ctx, jid)
}

func (c *Client) GetLinkedGroupsParticipants(ctx context.Context, community string) (any, error) {
	client, err := c.protocolClient()
	if err != nil { return nil, err }
	jid, err := types.ParseJID(community)
	if err != nil { return nil, fmt.Errorf("invalid community JID: %w", err) }
	return client.GetLinkedGroupsParticipants(ctx, jid)
}

func (c *Client) LinkGroup(ctx context.Context, parent, child string) error {
	client, err := c.protocolClient()
	if err != nil { return err }
	parentJID, err := types.ParseJID(parent)
	if err != nil { return fmt.Errorf("invalid community JID: %w", err) }
	childJID, err := types.ParseJID(child)
	if err != nil { return fmt.Errorf("invalid group JID: %w", err) }
	return client.LinkGroup(ctx, parentJID, childJID)
}

func (c *Client) UnlinkGroup(ctx context.Context, parent, child string) error {
	client, err := c.protocolClient()
	if err != nil { return err }
	parentJID, err := types.ParseJID(parent)
	if err != nil { return fmt.Errorf("invalid community JID: %w", err) }
	childJID, err := types.ParseJID(child)
	if err != nil { return fmt.Errorf("invalid group JID: %w", err) }
	return client.UnlinkGroup(ctx, parentJID, childJID)
}
