package marzban

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

type UserStatus string
type UserDataLimitResetStrategy string
type UserProxyType string

type User struct {
	Username               string                           `json:"username"`
	Proxies                map[UserProxyType]map[string]any `json:"proxies"`
	Inbounds               map[UserProxyType][]string       `json:"inbounds"`
	Expire                 int64                            `json:"expire"`
	DataLimit              int64                            `json:"data_limit"`
	DataLimitResetStrategy UserDataLimitResetStrategy       `json:"data_limit_reset_strategy"`
	Status                 UserStatus                       `json:"status"`
	UsedTraffic            int64                            `json:"used_traffic"`
	LifetimeUsedTraffic    int64                            `json:"lifetime_used_traffic"`
	CreatedAt              Time                             `json:"created_at"`
	Links                  []string                         `json:"links"`
	SubscriptionURL        string                           `json:"subscription_url"`
	ExcludedInbounds       map[string][]string              `json:"excluded_inbounds"`
	Note                   string                           `json:"note"`
	OnHoldTimeout          *Time                            `json:"on_hold_timeout,omitempty"`
	OnHoldExpireDuration   int64                            `json:"on_hold_expire_duration"`
	SubLastUserAgent       string                           `json:"sub_last_user_agent"`
	OnlineAt               *Time                            `json:"online_at,omitempty"`
	SubUpdatedAt           *Time                            `json:"sub_updated_at,omitempty"`
	Admin                  Admin                            `json:"admin"`
	AutoDeleteInDays       *int                             `json:"auto_delete_in_days,omitempty"`
	NextPlan               any                              `json:"next_plan,omitempty"`
}

type UserQueryOptions struct {
	Usernames []string
	Admins    []string
	Search    string
	Status    UserStatus
	Offset    int
	Limit     int
	Sort      string
}

type Time struct {
	time.Time
}

const timeLayout = "2006-01-02T15:04:05"

const (
	Active   UserStatus = "active"
	Disabled UserStatus = "disabled"
	Limited  UserStatus = "limited"
	Expired  UserStatus = "expired"
	OnHold   UserStatus = "on_hold"

	NoReset UserDataLimitResetStrategy = "no_reset"
	Day     UserDataLimitResetStrategy = "day"
	Week    UserDataLimitResetStrategy = "week"
	Month   UserDataLimitResetStrategy = "month"
	Year    UserDataLimitResetStrategy = "year"

	UserProxyVLESS       UserProxyType = "vless"
	UserProxyVMESS       UserProxyType = "vmess"
	UserProxyTrojan      UserProxyType = "trojan"
	UserProxyShadowSocks UserProxyType = "shadowsocks"
)

type ExpireUsersFilter struct {
	ExpireAfter  *Time `json:"expire_after,omitempty"`
	ExpireBefore *Time `json:"expire_before,omitempty"`
}

func (ct *Time) UnmarshalJSON(b []byte) error {
	s := string(b)
	s = s[1 : len(s)-1]
	if s == "" || s == "null" {
		ct.Time = time.Time{}
		return nil
	}
	t, err := time.Parse(timeLayout, s)
	if err != nil {
		return err
	}
	ct.Time = t
	return nil
}

func (ct *Time) MarshalJSON() ([]byte, error) {
	if ct.IsZero() {
		return []byte(`null`), nil
	}
	return []byte(`"` + ct.Time.Format(timeLayout) + `"`), nil
}

func (c *Client) AddUser(user *User) (*User, error) {
	if user.DataLimitResetStrategy == "" {
		user.DataLimitResetStrategy = NoReset
	}

	if user.OnHoldExpireDuration > 0 {
		user.Status = OnHold
	} else {
		user.Status = Active
	}

	body, err := c.requestBytes("user", http.MethodPost, user)
	if err != nil {
		return nil, err
	}

	var newUser User
	if err := json.Unmarshal(body, &newUser); err != nil {
		return nil, err
	}
	return &newUser, nil
}

func (c *Client) UpdateUser(user *User) (*User, error) {
	body, err := c.requestBytes("user/"+user.Username, http.MethodPut, user)
	if err != nil {
		return nil, err
	}

	var updatedUser User
	if err := json.Unmarshal(body, &updatedUser); err != nil {
		return nil, err
	}
	return &updatedUser, nil
}

func (c *Client) GetUser(username string) (*User, error) {

	body, err := c.requestBytes("user/"+username, http.MethodGet, nil)
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) GetAllUsers(opts *UserQueryOptions) ([]*User, error) {
	endpoint := "users"
	params := make([]string, 0)

	if len(opts.Usernames) > 0 {
		for _, username := range opts.Usernames {
			params = append(params, "username="+username)
		}
	}
	if len(opts.Admins) > 0 {
		for _, admin := range opts.Admins {
			params = append(params, "admin="+admin)
		}
	}
	if opts.Search != "" {
		params = append(params, "search="+opts.Search)
	}
	if opts.Status != "" {
		params = append(params, "status="+string(opts.Status))
	}
	if opts.Offset > 0 {
		params = append(params, fmt.Sprintf("offset=%d", opts.Offset))
	}
	if opts.Limit > 0 {
		params = append(params, fmt.Sprintf("limit=%d", opts.Limit))
	}
	if opts.Sort != "" {
		params = append(params, "sort="+opts.Sort)
	}

	if len(params) > 0 {
		endpoint += "?" + strings.Join(params, "&")
	}

	body, err := c.requestBytes(endpoint, http.MethodGet, nil)
	if err != nil {
		return nil, err
	}

	resp := struct {
		Users []*User `json:"users"`
	}{}

	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	return resp.Users, nil
}

func (c *Client) DeleteUser(username string) error {
	_, err := c.requestBytes("user/"+username, http.MethodDelete, nil)
	return err
}

func (c *Client) ResetAllUsersTraffic() error {
	_, err := c.requestBytes("users/reset", http.MethodPost, nil)
	return err
}

func (c *Client) ResetUserTraffic(username string) error {
	_, err := c.requestBytes("user/"+username+"/reset", http.MethodPost, nil)
	return err
}

func (c *Client) RevokeSubscription(username string) error {
	_, err := c.requestBytes("user/"+username+"/revoke_sub", http.MethodPost, nil)
	return err
}

func (c *Client) SetUserOwner(username, admin string) (*User, error) {
	payload := map[string]string{
		"admin": admin,
	}

	body, err := c.requestBytes("user/"+username+"/set-owner", http.MethodPut, payload)
	if err != nil {
		return nil, err
	}
	var user User
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *User) SetVLESSProxy(id uuid.UUID, flow string) {
	if u.Proxies == nil {
		u.Proxies = make(map[UserProxyType]map[string]any)
	}

	u.Proxies[UserProxyVLESS] = map[string]any{
		"id":   id.String(),
		"flow": flow,
	}
}

func (u *User) SetVMESSProxy(id uuid.UUID) {
	if u.Proxies == nil {
		u.Proxies = make(map[UserProxyType]map[string]any)
	}

	u.Proxies[UserProxyVMESS] = map[string]any{
		"id": id.String(),
	}
}

func (u *User) GetProxyUUID(proxyType UserProxyType) (uuid.UUID, bool) {
	if u == nil || u.Proxies == nil {
		return uuid.Nil, false
	}

	proxyData, ok := u.Proxies[proxyType]
	if !ok || proxyData == nil {
		return uuid.Nil, false
	}

	rawID, ok := proxyData["id"].(string)
	if !ok || rawID == "" {
		return uuid.Nil, false
	}

	parsed, err := uuid.Parse(rawID)
	if err != nil {
		return uuid.Nil, false
	}

	return parsed, true
}

func (c *Client) GetExpiredUsers(filter ExpireUsersFilter) ([]*User, error) {
	params := make([]string, 0)

	if filter.ExpireAfter != nil {
		params = append(params, "expire_after="+filter.ExpireAfter.Format(timeLayout))
	}
	if filter.ExpireBefore != nil {
		params = append(params, "expire_before="+filter.ExpireBefore.Format(timeLayout))
	}

	endpoint := "users/expired"
	if len(params) > 0 {
		endpoint += "?" + strings.Join(params, "&")
	}

	body, err := c.requestBytes(endpoint, http.MethodGet, nil)
	if err != nil {
		return nil, err
	}

	resp := struct {
		Users []*User `json:"users"`
	}{}

	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	return resp.Users, nil
}
