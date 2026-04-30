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

type GenerateChaptersAPI interface {
	// POST /robots/v0/jobs/generate-chapters
	CreateGenerateChaptersJob(ctx context.Context, body *CreateGenerateChaptersJobRequest, opts RequestOptions) (*GenerateChaptersJobResponse, error)
	// POST /robots/v0/jobs/generate-chapters
	CreateGenerateChaptersJobWithResponse(ctx context.Context, body *CreateGenerateChaptersJobRequest, opts RequestOptions) (*GenerateChaptersJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/generate-chapters/{JOB_ID}
	GetGenerateChaptersJob(ctx context.Context, jOBID string, opts RequestOptions) (*GenerateChaptersJobResponse, error)
	// GET /robots/v0/jobs/generate-chapters/{JOB_ID}
	GetGenerateChaptersJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*GenerateChaptersJobResponse, *http.Response, error)
}

type NetHTTPGenerateChaptersAPI struct {
	client *APIClient
}

func NewNetHTTPGenerateChaptersAPI(client *APIClient) *NetHTTPGenerateChaptersAPI {
	return &NetHTTPGenerateChaptersAPI{client: client}
}

// POST /robots/v0/jobs/generate-chapters
func (a *NetHTTPGenerateChaptersAPI) CreateGenerateChaptersJob(ctx context.Context, body *CreateGenerateChaptersJobRequest, opts RequestOptions) (result *GenerateChaptersJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-chapters")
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
	return Execute[*GenerateChaptersJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/generate-chapters
func (a *NetHTTPGenerateChaptersAPI) CreateGenerateChaptersJobWithResponse(ctx context.Context, body *CreateGenerateChaptersJobRequest, opts RequestOptions) (result *GenerateChaptersJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-chapters")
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
	return ExecuteWithResponse[*GenerateChaptersJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/generate-chapters/{JOB_ID}
func (a *NetHTTPGenerateChaptersAPI) GetGenerateChaptersJob(ctx context.Context, jOBID string, opts RequestOptions) (result *GenerateChaptersJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-chapters", url.PathEscape(jOBID))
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
	return Execute[*GenerateChaptersJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/generate-chapters/{JOB_ID}
func (a *NetHTTPGenerateChaptersAPI) GetGenerateChaptersJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *GenerateChaptersJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-chapters", url.PathEscape(jOBID))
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
	return ExecuteWithResponse[*GenerateChaptersJobResponse](client, req, opts)
}
