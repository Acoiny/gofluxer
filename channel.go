package gofluxer

import "encoding/json"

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
	return c.Type == CHANNEL_DM
}

// Channel Types
const (
	// Guild text channel
	CHANNEL_GUILD_TEXT = 0
	// Direct message between two users
	CHANNEL_DM = 1
	// Guild voice channel, which also has messages
	CHANNEL_GUILD_VOICE = 2
	// Stage channel with speakers and an audience, which also has messages
	CHANNEL_GUILD_STAGE_VOICE = 13
	// Group direct message
	CHANNEL_GROUP_DM = 3
	// Guild category
	CHANNEL_GUILD_CATEGORY = 4
	// Text channel that other channels can follow
	CHANNEL_GUILD_ANNOUNCEMENT = 5
	// Thread in an announcement channel
	CHANNEL_ANNOUNCEMENT_THREAD = 10
	// Thread anyone who can view the parent can see
	CHANNEL_PUBLIC_THREAD = 11
	// Thread only its members and thread moderators can see
	CHANNEL_PRIVATE_THREAD = 12
	// Channel of posts, with no messages of its own
	CHANNEL_GUILD_FORUM = 15
	// Forum channel that can hide media download options
	CHANNEL_GUILD_MEDIA = 16
	// Channel with a destination URL and no messages
	CHANNEL_GUILD_LINK = 998
	// Your personal notes, whose ID is your user ID
	CHANNEL_DM_PERSONAL_NOTES = 999
)
