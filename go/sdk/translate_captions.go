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

type TranslateCaptionsAPI interface {
	// POST /robots/v0/jobs/translate-captions
	CreateTranslateCaptionsJob(ctx context.Context, body *CreateTranslateCaptionsJobRequest, opts RequestOptions) (*TranslateCaptionsJobResponse, error)
	// POST /robots/v0/jobs/translate-captions
	CreateTranslateCaptionsJobWithResponse(ctx context.Context, body *CreateTranslateCaptionsJobRequest, opts RequestOptions) (*TranslateCaptionsJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/translate-captions/{JOB_ID}
	GetTranslateCaptionsJob(ctx context.Context, jOBID string, opts RequestOptions) (*TranslateCaptionsJobResponse, error)
	// GET /robots/v0/jobs/translate-captions/{JOB_ID}
	GetTranslateCaptionsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*TranslateCaptionsJobResponse, *http.Response, error)
}

type NetHTTPTranslateCaptionsAPI struct {
	client *APIClient
}

func NewNetHTTPTranslateCaptionsAPI(client *APIClient) *NetHTTPTranslateCaptionsAPI {
	return &NetHTTPTranslateCaptionsAPI{client: client}
}

// POST /robots/v0/jobs/translate-captions
func (a *NetHTTPTranslateCaptionsAPI) CreateTranslateCaptionsJob(ctx context.Context, body *CreateTranslateCaptionsJobRequest, opts RequestOptions) (result *TranslateCaptionsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "translate-captions")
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
	return Execute[*TranslateCaptionsJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/translate-captions
func (a *NetHTTPTranslateCaptionsAPI) CreateTranslateCaptionsJobWithResponse(ctx context.Context, body *CreateTranslateCaptionsJobRequest, opts RequestOptions) (result *TranslateCaptionsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "translate-captions")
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
	return ExecuteWithResponse[*TranslateCaptionsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/translate-captions/{JOB_ID}
func (a *NetHTTPTranslateCaptionsAPI) GetTranslateCaptionsJob(ctx context.Context, jOBID string, opts RequestOptions) (result *TranslateCaptionsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "translate-captions", url.PathEscape(jOBID))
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
	return Execute[*TranslateCaptionsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/translate-captions/{JOB_ID}
func (a *NetHTTPTranslateCaptionsAPI) GetTranslateCaptionsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *TranslateCaptionsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "translate-captions", url.PathEscape(jOBID))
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
	return ExecuteWithResponse[*TranslateCaptionsJobResponse](client, req, opts)
}
