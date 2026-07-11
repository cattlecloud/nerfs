package antispam

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"cattlecloud.net/go/scope"
)

//go:embed comment.txt
var comment string

func New(config *Config, hc *http.Client) Client {
	return &httpClient{
		model:    config.Model,
		endpoint: config.Endpoint,
		username: config.Username,
		password: config.Password,
		hc:       hc,
	}
}

type httpClient struct {
	model    string
	username string
	password string
	endpoint string
	hc       *http.Client
}

type ollama struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

func (c *httpClient) Eval(ctx scope.C, r Request) (*Evaluation, error) {
	eurl := "https://" + c.endpoint + "/api/generate"

	payload := &ollama{
		Model:  c.model,
		Prompt: r.Prompt() + "\n" + r.Input(),
		Stream: false,
	}

	input, jerr := json.Marshal(payload)
	if jerr != nil {
		return nil, fmt.Errorf("unable to marshal payload: %w", jerr)
	}
	reader := bytes.NewReader(input)

	request, rerr := http.NewRequestWithContext(ctx, http.MethodPost, eurl, reader)
	if rerr != nil {
		return nil, fmt.Errorf("unable to create request: %w", rerr)
	}
	request.SetBasicAuth(c.username, c.password)
	return c.do(request)
}

func (c *httpClient) do(r *http.Request) (*Evaluation, error) {
	begin := time.Now()

	response, rerr := c.hc.Do(r)
	if rerr != nil {
		return nil, fmt.Errorf("unable to do request: %w", rerr)
	}

	if response.StatusCode >= 400 {
		return nil, fmt.Errorf("got unexpected status code: %d", response.StatusCode)
	}

	type result struct {
		Content string `json:"response"`
	}

	got := new(result)
	if err := json.NewDecoder(response.Body).Decode(got); err != nil {
		return nil, fmt.Errorf("unable to decode response: %w", err)
	}

	return &Evaluation{
		Flag:    flagFrom(got.Content),
		Elapsed: time.Since(begin),
	}, nil
}

func flagFrom(s string) Flag {
	trim := strings.Fields(s)
	if len(trim) == 0 {
		return None
	}

	switch strings.ToUpper(trim[0]) {
	case "SPAM":
		return Spam
	case "OFFENSIVE":
		return Offensive
	case "THREATS":
		return Threats
	case "MISINFO":
		return Misinformation
	case "ILLEGAL":
		return Illegal
	case "NSFW":
		return NSFW
	case "PRIVACY":
		return Privacy
	default:
		return None
	}
}

type Client interface {
	Eval(scope.C, Request) (*Evaluation, error)
}

type Flag int

const (
	Spam Flag = iota + 1
	Offensive
	Threats
	Misinformation
	Illegal
	NSFW
	Privacy
	None
)

type Evaluation struct {
	Flag    Flag
	Elapsed time.Duration
}

type Request interface {
	Prompt() string
	Input() string
}

type Comment struct {
	text string
}

func NewComment(s string) *Comment {
	return &Comment{
		text: s,
	}
}

func (c *Comment) Prompt() string {
	return comment
}

func (c *Comment) Input() string {
	return c.text
}
