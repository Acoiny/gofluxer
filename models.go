package gofluxer

import "time"

type Message struct {
	// ID of the Message
	ID string `json:"id"`
	// ID of the channel the message was sent in
	ChannelID string `json:"channel_id"`
	// Author of the message
	Author    User    `json:"author"`
	WebhookID *string `json:"webhook_id"`
	// Type of the message TODO: clarify
	Type            int        `json:"type"`
	Flags           int        `json:"flags"`
	Content         string     `json:"content"`
	Timestamp       time.Time  `json:"timestamp"`
	EditedTimestamp *time.Time `json:"edited_timestamp"`
	Pinned          bool       `json:"pinned"`
	MentionEveryone bool       `json:"mention_everyone"`
	// True, if message was created with text-to-speech
	Tts             bool       `json:"tts"`
	Mentions        []User     `json:"mentions"`
	MentionRoles    []string   `json:"mention_roles"`
	MentionChannels *[]Channel `json:"mention_channels"`
	// Users referred, that were not mentioned.
	// A user is in mentions or in users, never both.
	// Resolve the IDs in a snapshot's mentions against this array
	Users *[]User `json:"users"`
	// TODO: Embeds... bigger endeavour...
	// TODO: poll... same here...
	Attachments []Attachment  `json:"attachments"`
	Stickers    []StickerItem `json:"stickers"`
	Reactions   []Reaction    `json:"reactions"`
	// TODO: message_reference
	// TODO: message_snapshots
	// TODO: call
	ReferencedMessage *Message `json:"referenced_message"`
	// TODO: thread
	Saved *bool `json:"saved"`

	// the following fields are only for certain events, like message create

	// nonce from the create request
	Nonce *string `json:"nonce"`
	// Channel type of the message's channel
	ChannelType int `json:"channel_type"`
	// Group direct message nicknames, when the group has any
	Nicks *map[string]string `json:"nicks"`
	// true, when the message has been mentioned here
	MentionHere *bool `json:"mention_here"`
	// Guild the channel belongs to
	GuildID string `json:"guild_id"`
	// The author's member object without `user`, in a guild channel
	Member *GuildMember `json:"member"`
}

type Attachment struct {
	ID       string `json:"id"`
	Filename string `json:"filenme"`

	// The display title
	Title       *string `json:"title"`
	Description *string `json:"description"`

	// Media type, as detected by fluxer
	ContentType string  `json:"content_type"`
	ContentHash *string `json:"content_hash"`

	// Size in bytes
	Size int `json:"size"`

	// The signed URL, or null once the attachment has expired
	Url *string `json:"url"`

	// Same as Url
	ProxyUrl *string `json:"proxy_url"`

	// Width in pixels
	Width *int `json:"width"`

	// Height in pixels
	Height      *int    `json:"height"`
	Placeholder *string `json:"placeholder"`
	Flags       int     `json:"flags"`
	Nsfw        bool    `json:"nsfw"`

	// Audio or video length in seconds
	Duration  *int       `json:"duration"`
	Waveform  *string    `json:"waveform"`
	ExpiresAt *time.Time `json:"expires_at"`
	Expired   *bool      `json:"expired"`
}

type StickerItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Animated bool   `json:"animated"`
}

type Emoji struct {
	// The ID of a custom emoji
	ID       string `json:"id"`
	Name     string `json:"name"`
	Animated bool   `json:"animated"`
}

type Reaction struct {
	Emoji Emoji `json:"emoji"`
	Count int   `json:"count"`
	Me    bool  `json:"me"`
}

type User struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Discriminator string `json:"discriminator"`
	Bio           string `json:"bio,omitempty"`
	Pronouns      string `json:"pronouns,omitempty"`
	Avatar        string `json:"avatar,omitempty"`
	Bot           bool   `json:"bot"`
	Flags         int    `json:"flags"`
	System        bool   `json:"system"`
	IsStaff       bool   `json:"is_staff,omitempty"`
}

type GuildMember struct {
	UserID string   `json:"user"`
	Roles  []string `json:"roles"`
	Deaf   bool     `json:"deaf"`
	Mute   bool     `json:"mute"`
}

type Channel struct {
	ID               string `json:"id"`
	Type             int    `json:"type"`
	GuildID          string `json:"guild_id"`
	Name             string `json:"name"`
	Topic            string `json:"topic"`
	Url              string `json:"url"`
	Icon             string `json:"icon"`
	OwnerID          string `json:"owner_id"`
	Position         int    `json:"position"`
	ParentID         string `json:"parent_id"`
	Bitrate          int    `json:"bitrate,omitempty"`
	UserLimit        int    `json:"user_limit,omitempty"`
	Nsfw             bool   `json:"nsfw"`
	RateLimitPerUser int    `json:"rate_limit_per_user"`
	Flags            int    `json:"flags"`
}

type ChannelMention struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type int    `json:"type"`
}

type GuildInfo struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	OwnerID           string `json:"owner_id"`
	MemberCount       int    `json:"member_count"`
	OnlineCount       int    `json:"online_count"`
	ApproxMemberCount int    `json:"approximate_member_count"`
	ApproxOnlineCount int    `json:"approximate_online_count"`
	Icon              string `json:"icon"`
	Banner            string `json:"banner"`
	Permissions       string `json:"permissions"`
	SysChannel        string `json:"system_channel_id,omitempty"`
	AfkChannel        string `json:"afk_channel_id,omitempty"`
	AfkTimeout        string `json:"afk_timeout,omitempty"`
	Vanity            string `json:"vanity_url_code,omitempty"`
	VerificationLevel int    `json:"verification_level"`
}

type Role struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Permissions string `json:"permissions"`
}

type UserJoinPayload struct {
	GuildName  string  `json:"guild_name"`
	GuildID    string  `json:"guild_id"`
	UserID     string  `json:"user_id"`
	User       User    `json:"user"`
	UserAvatar *string `json:"avatar,omitempty"`
}
type UserLeavePayload struct {
	GuildName string `json:"guild_name"`
	GuildID   string `json:"guild_id"`
	UserID    string `json:"user_id"`
	User      User   `json:"user"`
}
type MessageDeletePayload struct {
	MessageID     string `json:"id"`
	ChannelID     string `json:"channel_id"`
	GuildID       string `json:"guild_id"`
	Author        User   `json:"author_id,omitempty"`
	CachedContent string `json:"content,omitempty"`
}
type MessageUpdatePayload struct {
	MessageID  string `json:"id"`
	ChannelID  string `json:"channel_id"`
	GuildID    string `json:"guild_id"`
	OldContent string `json:"old_content"`
	NewContent string `json:"content"`
}
type MessageReactionPayload struct {
	UserID    string `json:"user_id"`
	ChannelID string `json:"channel_id"`
	MessageID string `json:"message_id"`
	GuildID   string `json:"guild_id"`
	Emoji     string `json:"emoji"`
}
type MessageUpdateRequest struct {
	Content string        `json:"content,omitempty"`
	Embeds  []interface{} `json:"embeds,omitempty"`
	Flags   int           `json:"flags,omitempty"`
}
type Sticker struct {
	ID          string `json:"id"`
	GuildID     string `json:"guild_id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Tags        string `json:"tags,omitempty"`
	Type        int    `json:"type,omitempty"`
	FormatType  int    `json:"format_type,omitempty"`
	Available   bool   `json:"available,omitempty"`
	User        *User  `json:"user,omitempty"`
}
type MessageReference struct {
	MessageID string `json:"message_id"`
	ChannelID string `json:"channel_id"`
	GuildID   string `json:"guild_id,omitempty"`
	Type      int    `json:"type,omitempty"`
}
type ForwardMessageRequest struct {
	MessageReference MessageReference `json:"message_reference"`
	Content          string           `json:"content,omitempty"`
}

type CreateChannelRequest struct {
	Name             string `json:"name"`
	Type             int    `json:"type"`
	Topic            string `json:"topic,omitempty"`
	Bitrate          int    `json:"bitrate,omitempty"`
	UserLimit        int    `json:"user_limit,omitempty"`
	RateLimitPerUser int    `json:"rate_limit_per_user,omitempty"`
	Position         int    `json:"position,omitempty"`
	ParentID         string `json:"parent_id,omitempty"`
	NSFW             bool   `json:"nsfw,omitempty"`
}
type EditChannelRequest struct {
	Name               string  `json:"name,omitempty"`
	Topic              *string `json:"topic,omitempty"`
	NSFW               *bool   `json:"nsfw,omitempty"`
	RateLimitPerUser   *int    `json:"rate_limit_per_user,omitempty"`
	Position           *int    `json:"position,omitempty"`
	ParentID           *string `json:"parent_id,omitempty"`
	DefaultAutoArchive *int    `json:"default_auto_archive_duration,omitempty"`
}

type StartThreadRequest struct {
	Name                string `json:"name"`
	AutoArchiveDuration int    `json:"auto_archive_duration,omitempty"`
	RateLimitPerUser    int    `json:"rate_limit_per_user,omitempty"`
	Type                int    `json:"type,omitempty"`
}
type ForumTag struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name"`
	Moderated bool   `json:"moderated,omitempty"`
	EmojiID   string `json:"emoji_id,omitempty"`
	EmojiName string `json:"emoji_name,omitempty"`
}
type ForumPostMessage struct {
	Content string        `json:"content,omitempty"`
	Embeds  []interface{} `json:"embeds,omitempty"`
}
type StartForumThreadRequest struct {
	Name                string           `json:"name"`
	Message             ForumPostMessage `json:"message"`
	AppliedTags         []string         `json:"applied_tags,omitempty"`
	AutoArchiveDuration int              `json:"auto_archive_duration,omitempty"`
}

type CustomStatus struct {
	Text      string `json:"text,omitempty"`
	EmojiName string `json:"emoji_name,omitempty"`
	EmojiID   string `json:"emoji_id,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
}
type PresenceUpdatePayload struct {
	Op int `json:"op"`
	D  struct {
		Since        *int          `json:"since"`
		Status       string        `json:"status"`
		AFK          bool          `json:"afk"`
		CustomStatus *CustomStatus `json:"custom_status,omitempty"`
	} `json:"d"`
}
type WellKnownEndpoints struct {
	API       string `json:"api"`
	APIClient string `json:"api_client"`
	APIPublic string `json:"api_public"`
	Gateway   string `json:"gateway"`
	Media     string `json:"media"`
	Gift      string `json:"gift"`
	Invite    string `json:"invite"`
}
type WellKnownFeatures struct {
	Voice     bool `json:"voice_enabled"`
	Stripe    bool `json:"stripe_enabled"`
	Discovery bool `json:"discovery_enabled"`
}
type WellKnown struct {
	APICodeVersion int                `json:"api_code_version"`
	Endpoints      WellKnownEndpoints `json:"endpoints"`
	Features       WellKnownFeatures  `json:"features"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}
type OAuthUser struct {
	ID         string `json:"id"`
	Username   string `json:"username"`
	Email      string `json:"email,omitempty"`
	Avatar     string `json:"avatar"`
	MFAEnabled bool   `json:"mfa_enabled"`
}
type OAuthGuild struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	OwnerID     string `json:"owner_id"`
	Permissions string `json:"permissions"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// TODO: errors array...
}
