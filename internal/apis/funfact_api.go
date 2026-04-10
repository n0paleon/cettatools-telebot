package apis

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"resty.dev/v3"
)

type FunFactAPIResponse struct {
	Error string `json:"error"`
	Data  any    `json:"data"`
}

type FunFactData struct {
	Content     string        `json:"content"`
	ContentHTML string        `json:"content_html"`
	SourceURL   string        `json:"source_url"`
	Media       *FunFactMedia `json:"media"`
	Tags        []FunFactTag  `json:"tags"`
}

func (f FunFactData) TagsString(separator string) string {
	var names []string
	for _, tag := range f.Tags {
		names = append(names, tag.Name)
	}
	return strings.Join(names, separator)
}

type FunFactMedia struct {
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
}

type FunFactTag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var (
	knowledgerApiBaseUrl = "https://knowledger-daily-unique-fun-facts.p.rapidapi.com"
)

func GetRandomFunFact(ctx context.Context) (*FunFactData, error) {
	var response FunFactAPIResponse

	res, err := resty.New().R().
		SetContext(ctx).
		SetResult(&response).
		SetError(&response).
		SetHeader("X-RapidAPI-Key", rapidApiKey).
		Get(knowledgerApiBaseUrl + "/fact")
	if err != nil {
		return nil, err
	}
	if res.StatusCode() != 200 && response.Error == "" {
		return nil, fmt.Errorf("failed to get fun fact: %s", res.Status())
	}

	if response.Error != "" {
		return nil, fmt.Errorf("failed to get fun fact: %s", response.Error)
	}

	dataBytes, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal response data: %w", err)
	}

	var funFactData FunFactData
	if err := json.Unmarshal(dataBytes, &funFactData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response data: %w", err)
	}

	return &funFactData, nil
}
