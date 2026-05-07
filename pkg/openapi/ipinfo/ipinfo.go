package ipinfo

import (
	"app/pkg/httpreq"
	"context"
	"fmt"
	"net/http"
)

type IPResponse struct {
	Data struct {
		IP      string `json:"ip"`
		Country string `json:"country"`
	} `json:"data"`
}

func GetCountryCode(ctx context.Context, ip string) (string, error) {
	url := fmt.Sprintf("https://ipinfo.io/widget/demo/%s", ip) // note demo might break watch for error
	res, err := httpreq.NewRequestWithContext[IPResponse](ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	return res.Data.Country, nil
}
