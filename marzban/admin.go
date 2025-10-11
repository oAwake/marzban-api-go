package marzban

type Admin struct {
	Username       string  `json:"username"`
	IsSudo         bool    `json:"is_sudo"`
	TelegramID     *int64  `json:"telegram_id,omitempty"`
	DiscordWebhook *string `json:"discord_webhook,omitempty"`
	UsersUsage     int64   `json:"users_usage"`
}
