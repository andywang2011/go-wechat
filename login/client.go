package login

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/andywang2011/go-wechat/common"
)

// API defines Mini Program login server-side APIs.
type API interface {
	// Jscode2session exchanges js_code for openid and session_key (no access_token).
	Jscode2session(ctx context.Context, appkey, code string) (*Jscode2sessionResp, error)
	// CheckSession verifies a stored session_key is still valid (requires access_token).
	CheckSession(ctx context.Context, appkey, accessToken string, req CheckSessionReq) (*CheckSessionResp, error)
	// ResetSession resets session_key and returns a new one (requires access_token).
	ResetSession(ctx context.Context, appkey, accessToken string, req ResetSessionReq) (*ResetSessionResp, error)
}

type doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client implements API.
type Client struct {
	config ConfigProvider
	client doer
}

// NewClient creates a login API client.
func NewClient(config ConfigProvider, opts ...common.ClientOption) API {
	return &Client{
		config: config,
		client: common.NewHTTPClient(3*time.Second, opts...),
	}
}

// NewClientWithDoer injects HTTP doer for tests.
func NewClientWithDoer(config ConfigProvider, d doer) API {
	return &Client{config: config, client: d}
}

func (c *Client) get(ctx context.Context, rawURL string, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	return c.doAndDecode(req, result)
}

func (c *Client) doAndDecode(req *http.Request, result interface{}) error {
	resp, err := c.client.Do(req)
	if err != nil {
		return common.StripURLError(err)
	}
	defer resp.Body.Close()

	b, err := common.ReadBody(resp, common.MaxResponseBytes)
	if err != nil {
		return fmt.Errorf("login: read body: %w", err)
	}
	if err := common.DecodeResponse(b, result); err != nil {
		var ae *common.APIError
		if errors.As(err, &ae) {
			return err
		}
		return fmt.Errorf("login: unmarshal response: %w", err)
	}
	return nil
}

// RespErr is the common WeChat API error envelope.
type RespErr = common.RespErr
