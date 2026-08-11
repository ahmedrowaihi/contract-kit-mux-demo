package mux

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
)

type TranslateAudioAPI interface {
	// POST /robots/v0/jobs/translate-audio
	CreateTranslateAudioJob(ctx context.Context, body *CreateTranslateAudioJobRequest, opts RequestOptions) (*TranslateAudioJobResponse, error)
	// POST /robots/v0/jobs/translate-audio
	CreateTranslateAudioJobWithResponse(ctx context.Context, body *CreateTranslateAudioJobRequest, opts RequestOptions) (*TranslateAudioJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/translate-audio/{JOB_ID}
	GetTranslateAudioJob(ctx context.Context, jOBID string, opts RequestOptions) (*TranslateAudioJobResponse, error)
	// GET /robots/v0/jobs/translate-audio/{JOB_ID}
	GetTranslateAudioJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*TranslateAudioJobResponse, *http.Response, error)
}

type NetHTTPTranslateAudioAPI struct {
	client *APIClient
}

func NewNetHTTPTranslateAudioAPI(client *APIClient) *NetHTTPTranslateAudioAPI {
	return &NetHTTPTranslateAudioAPI{client: client}
}

// POST /robots/v0/jobs/translate-audio
func (a *NetHTTPTranslateAudioAPI) CreateTranslateAudioJob(ctx context.Context, body *CreateTranslateAudioJobRequest, opts RequestOptions) (result *TranslateAudioJobResponse, err error) {
	client := opts.Client
	if client == nil {
		client = a.client
	}
	if client == nil {
		err = Wrap(APIErrorKindTransport, errors.New("APIClient is nil"))
		return
	}
	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = client.BaseURL
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "translate-audio")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
	for _, name := range []string{"accessToken", "authorizationToken"} {
		auth, ok := client.Auth[name]
		if ok {
			u = auth.Apply(req, u)
		}
	}
	req.URL = u
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return Execute[*TranslateAudioJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/translate-audio
func (a *NetHTTPTranslateAudioAPI) CreateTranslateAudioJobWithResponse(ctx context.Context, body *CreateTranslateAudioJobRequest, opts RequestOptions) (result *TranslateAudioJobResponse, resp *http.Response, err error) {
	client := opts.Client
	if client == nil {
		client = a.client
	}
	if client == nil {
		err = Wrap(APIErrorKindTransport, errors.New("APIClient is nil"))
		return
	}
	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = client.BaseURL
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "translate-audio")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	payload, err := json.Marshal(body)
	if err != nil {
		err = Wrap(APIErrorKindEncoding, err)
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")
	for _, name := range []string{"accessToken", "authorizationToken"} {
		auth, ok := client.Auth[name]
		if ok {
			u = auth.Apply(req, u)
		}
	}
	req.URL = u
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return ExecuteWithResponse[*TranslateAudioJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/translate-audio/{JOB_ID}
func (a *NetHTTPTranslateAudioAPI) GetTranslateAudioJob(ctx context.Context, jOBID string, opts RequestOptions) (result *TranslateAudioJobResponse, err error) {
	client := opts.Client
	if client == nil {
		client = a.client
	}
	if client == nil {
		err = Wrap(APIErrorKindTransport, errors.New("APIClient is nil"))
		return
	}
	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = client.BaseURL
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "translate-audio", url.PathEscape(jOBID))
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for _, name := range []string{"accessToken", "authorizationToken"} {
		auth, ok := client.Auth[name]
		if ok {
			u = auth.Apply(req, u)
		}
	}
	req.URL = u
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return Execute[*TranslateAudioJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/translate-audio/{JOB_ID}
func (a *NetHTTPTranslateAudioAPI) GetTranslateAudioJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *TranslateAudioJobResponse, resp *http.Response, err error) {
	client := opts.Client
	if client == nil {
		client = a.client
	}
	if client == nil {
		err = Wrap(APIErrorKindTransport, errors.New("APIClient is nil"))
		return
	}
	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = client.BaseURL
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "translate-audio", url.PathEscape(jOBID))
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		err = Wrap(APIErrorKindTransport, err)
		return
	}
	for _, name := range []string{"accessToken", "authorizationToken"} {
		auth, ok := client.Auth[name]
		if ok {
			u = auth.Apply(req, u)
		}
	}
	req.URL = u
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	return ExecuteWithResponse[*TranslateAudioJobResponse](client, req, opts)
}
