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

type GeneratePremiumCaptionsAPI interface {
	// POST /robots/v0/jobs/generate-premium-captions
	CreateGeneratePremiumCaptionsJob(ctx context.Context, body *CreateGeneratePremiumCaptionsJobRequest, opts RequestOptions) (*GeneratePremiumCaptionsJobResponse, error)
	// POST /robots/v0/jobs/generate-premium-captions
	CreateGeneratePremiumCaptionsJobWithResponse(ctx context.Context, body *CreateGeneratePremiumCaptionsJobRequest, opts RequestOptions) (*GeneratePremiumCaptionsJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
	GetGeneratePremiumCaptionsJob(ctx context.Context, jOBID string, opts RequestOptions) (*GeneratePremiumCaptionsJobResponse, error)
	// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
	GetGeneratePremiumCaptionsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*GeneratePremiumCaptionsJobResponse, *http.Response, error)
}

type NetHTTPGeneratePremiumCaptionsAPI struct {
	client *APIClient
}

func NewNetHTTPGeneratePremiumCaptionsAPI(client *APIClient) *NetHTTPGeneratePremiumCaptionsAPI {
	return &NetHTTPGeneratePremiumCaptionsAPI{client: client}
}

// POST /robots/v0/jobs/generate-premium-captions
func (a *NetHTTPGeneratePremiumCaptionsAPI) CreateGeneratePremiumCaptionsJob(ctx context.Context, body *CreateGeneratePremiumCaptionsJobRequest, opts RequestOptions) (result *GeneratePremiumCaptionsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-premium-captions")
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
	return Execute[*GeneratePremiumCaptionsJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/generate-premium-captions
func (a *NetHTTPGeneratePremiumCaptionsAPI) CreateGeneratePremiumCaptionsJobWithResponse(ctx context.Context, body *CreateGeneratePremiumCaptionsJobRequest, opts RequestOptions) (result *GeneratePremiumCaptionsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-premium-captions")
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
	return ExecuteWithResponse[*GeneratePremiumCaptionsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
func (a *NetHTTPGeneratePremiumCaptionsAPI) GetGeneratePremiumCaptionsJob(ctx context.Context, jOBID string, opts RequestOptions) (result *GeneratePremiumCaptionsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-premium-captions", url.PathEscape(jOBID))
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
	return Execute[*GeneratePremiumCaptionsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
func (a *NetHTTPGeneratePremiumCaptionsAPI) GetGeneratePremiumCaptionsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *GeneratePremiumCaptionsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-premium-captions", url.PathEscape(jOBID))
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
	return ExecuteWithResponse[*GeneratePremiumCaptionsJobResponse](client, req, opts)
}
