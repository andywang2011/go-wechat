package subscribe

import (
	"context"
	"fmt"
	"slices"
)

const (
	// SendSubscriptPath POST /cgi-bin/message/subscribe/send
	// Doc: https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/mp-message-management/subscribe-message/sendMessage.html
	SendSubscriptPath = "/cgi-bin/message/subscribe/send"
)

// DataItem is one template field value in a subscribe message.
type DataItem struct {
	// Value is the rendered text for the template field.
	Value string `json:"value"`
}

// SendSubscriptReq is a subscribe message request.
type SendSubscriptReq struct {
	// Touser is the recipient OpenID.
	Touser string `json:"touser"`
	// TemplateID is the subscribe message template ID.
	TemplateID string `json:"template_id"`
	// Page is the mini program page path opened after the user taps the message.
	Page string `json:"page,omitempty"`
	// Data maps template field names to rendered values.
	Data map[string]DataItem `json:"data"`
	// MiniprogramState is developer, trial, or formal (default formal).
	MiniprogramState string `json:"miniprogram_state,omitempty"`
	// Lang is the language tag (default zh_CN).
	Lang string `json:"lang,omitempty"`
}

// SendSubscriptResp is the subscribe send response.
type SendSubscriptResp struct {
	RespErr
}

func (c *Client) checkSubscribeWhitelist(cfg Config, openid string) error {
	if len(cfg.SubscribeWhitelist) == 0 {
		return nil
	}
	if !slices.Contains(cfg.SubscribeWhitelist, openid) {
		return fmt.Errorf("subscribe: openid %q not in subscribe whitelist", openid)
	}
	return nil
}

// SendSubscript sends a subscribe message after optional whitelist validation.
func (c *Client) SendSubscript(ctx context.Context, appkey, accessToken string, req *SendSubscriptReq) (*SendSubscriptResp, error) {
	if req == nil {
		return nil, fmt.Errorf("subscribe: request is required")
	}
	cfg, err := c.config.GetConfig(appkey)
	if err != nil {
		return nil, err
	}
	if err := c.checkSubscribeWhitelist(cfg, req.Touser); err != nil {
		return nil, err
	}
	var resp SendSubscriptResp
	if err := c.post(ctx, appkey, accessToken, SendSubscriptPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
