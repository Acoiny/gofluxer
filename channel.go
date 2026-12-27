package gofluxer

import "encoding/json"

// TODO: channel cache

// Get the channel object
func (b *Bot) GetChannel(channelID string) (*Channel, error) {
	ch, err := b.requests.DoGetRequest("channels", channelID)

	if err != nil {
		return nil, err
	}

	var channel Channel

	err = json.NewDecoder(ch.Body).Decode(&channel)

	return &channel, err
}

// Convenience method
func (c *Channel) IsDm() bool {
	return c.Type == ChannelTypeDM
}

// Channel Types
const (
	// Guild text channel
	ChannelTypeGuildText = 0
	// Direct message between two users
	ChannelTypeDM = 1
	// Guild voice channel, which also has messages
	ChannelTypeGuildVoice = 2
	// Stage channel with speakers and an audience, which also has messages
	ChannelTypeGuildStage_voice = 13
	// Group direct message
	ChannelTypeGroupDm = 3
	// Guild category
	ChannelTypeGuildCategory = 4
	// Text channel that other channels can follow
	ChannelTypeGuildAnnouncement = 5
	// Thread in an announcement channel
	ChannelTypeAnnouncementThread = 10
	// Thread anyone who can view the parent can see
	ChannelTypePublicThread = 11
	// Thread only its members and thread moderators can see
	ChannelTypePrivateThread = 12
	// Channel of posts, with no messages of its own
	ChannelTypeGuildForum = 15
	// Forum channel that can hide media download options
	ChannelTypeGuildMedia = 16
	// Channel with a destination URL and no messages
	ChannelTypeGuildLink = 998
	// Your personal notes, whose ID is your user ID
	ChannelTypeDmPersonalNotes = 999
)
