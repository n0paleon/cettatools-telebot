package apis

import (
	"context"
	"fmt"
	"time"

	"resty.dev/v3"
)

type WhoisAPIResponse struct {
	IsError   bool       `json:"is_error"`
	ErrorCode string     `json:"error_code"`
	Message   string     `json:"message"`
	Data      *WhoisInfo `json:"data"`
}

type WhoisInfo struct {
	Domain         *WhoisDomain  `json:"domain"`
	Registrar      *WhoisContact `json:"registrar"`
	Registrant     *WhoisContact `json:"registrant"`
}
type WhoisDomain struct {
	ID          string    `json:"id"`
	Domain      string    `json:"domain"`
	Punycode    string    `json:"punycode"`
	Name        string    `json:"name"`
	Extension   string    `json:"extension"`
	WhoisServer string    `json:"whois_server"`
	Status      []string  `json:"status"`
	NameServers []string  `json:"name_servers"`
	DNSSec      bool      `json:"dnssec"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type WhoisContact struct {
	ID           string `json:"id,"`
	Name         string `json:"name"`
	Organization string `json:"organization"`
	Street       string `json:"street,"`
	City         string `json:"city,"`
	Province     string `json:"province,"`
	PostalCode   string `json:"postal_code,"`
	Country      string `json:"country,"`
	Phone        string `json:"phone,"`
	PhoneExt     string `json:"phone_ext,"`
	Fax          string `json:"fax,"`
	FaxExt       string `json:"fax_ext,"`
	Email        string `json:"email,"`
	ReferralURL  string `json:"referral_url,"`
}

var (
	whoisApiBaseUrl = "https://whois-api-domain-whois-checker1.p.rapidapi.com"
)

func Whois(ctx context.Context, domain string) (*WhoisInfo, error) {
	var response WhoisAPIResponse

	res, err := resty.New().R().
		SetContext(ctx).
		SetHeader("X-RapidAPI-Key", rapidApiKey).
		SetBody(map[string]string{
			"domain": domain,
		}).
		SetResult(&response).
		SetError(&response).
		Post(whoisApiBaseUrl + "/whois")

	if err != nil {
		return nil, err
	}
	if res.StatusCode() != 200 && response.ErrorCode == "" {
		return nil, fmt.Errorf("failed to get whois: %s", res.Status())
	}

	if response.IsError {
		return nil, fmt.Errorf("[%s]: %s", response.ErrorCode, response.Message)
	}

	return response.Data, nil
}
