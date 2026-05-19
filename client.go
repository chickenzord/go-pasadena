package pasadena

import (
	"fmt"

	"github.com/imroc/req/v3"
)

const (
	DefaultBaseURL = "https://pasardana.id/api"
)

type Client struct {
	c *req.Client
}

func (c *Client) GetStockByCode(code string) (*Stock, error) {
	req := c.c.R().
		SetHeader("Referer", fmt.Sprintf("https://pasardana.id/stock/%s", code)).
		SetQueryParams(map[string]string{
			"code":     code,
			"username": "anonymous",
		})

	var stock Stock
	resp, err := req.Get("/Stock/GetByCode")
	if err != nil {
		return nil, err
	}

	if err := resp.Unmarshal(&stock); err != nil {
		return nil, err
	}

	return &stock, nil
}

func NewClient() *Client {
	return &Client{
		c: req.C().SetBaseURL(DefaultBaseURL).ImpersonateChrome(),
	}
}
