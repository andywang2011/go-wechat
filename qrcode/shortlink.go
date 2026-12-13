package qrcode

import (
	"context"
)

const (
	// PathGenShortLink POST /wxa/genwxashortlink — generate Short Link
	PathGenShortLink = "/wxa/genwxashortlink"
)

// GenShortLinkReq generates Short Link.
type GenShortLinkReq struct {
	// PageURL is the full mini program page URL.
	PageURL string
	// PageTitle is the link title shown when sharing.
	PageTitle string
	// IsPermanent creates a permanent link when true.
	IsPermanent bool
}

// GenShortLinkResp is the genwxashortlink response.
type GenShortLinkResp struct {
	RespErr
	// Link is the generated Short Link.
	Link string `json:"link,omitempty"`
}

// GenShortLink turns a mini program page link into a short link (POST /wxa/genwxashortlink).
func (c *Client) GenShortLink(ctx context.Context, appkey, accessToken string, req GenShortLinkReq) (*GenShortLinkResp, error) {
	body := map[string]interface{}{
		"page_url": req.PageURL,
	}
	if req.PageTitle != "" {
		body["page_title"] = req.PageTitle
	}
	if req.IsPermanent {
		body["is_permanent"] = true
	}
	var resp GenShortLinkResp
	err := c.postJSON(ctx, appkey, accessToken, PathGenShortLink, body, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
