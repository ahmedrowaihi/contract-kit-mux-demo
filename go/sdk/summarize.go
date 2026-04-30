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

type SummarizeAPI interface {
	// POST /robots/v0/jobs/summarize
	CreateSummarizeJob(ctx context.Context, body *CreateSummarizeJobRequest, opts RequestOptions) (*SummarizeJobResponse, error)
	// POST /robots/v0/jobs/summarize
	CreateSummarizeJobWithResponse(ctx context.Context, body *CreateSummarizeJobRequest, opts RequestOptions) (*SummarizeJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/summarize/{JOB_ID}
	GetSummarizeJob(ctx context.Context, jOBID string, opts RequestOptions) (*SummarizeJobResponse, error)
	// GET /robots/v0/jobs/summarize/{JOB_ID}
	GetSummarizeJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*SummarizeJobResponse, *http.Response, error)
}

type NetHTTPSummarizeAPI struct {
	client *APIClient
}

func NewNetHTTPSummarizeAPI(client *APIClient) *NetHTTPSummarizeAPI {
	return &NetHTTPSummarizeAPI{client: client}
}

// POST /robots/v0/jobs/summarize
func (a *NetHTTPSummarizeAPI) CreateSummarizeJob(ctx context.Context, body *CreateSummarizeJobRequest, opts RequestOptions) (result *SummarizeJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "summarize")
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
	return Execute[*SummarizeJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/summarize
func (a *NetHTTPSummarizeAPI) CreateSummarizeJobWithResponse(ctx context.Context, body *CreateSummarizeJobRequest, opts RequestOptions) (result *SummarizeJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "summarize")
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
	return ExecuteWithResponse[*SummarizeJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/summarize/{JOB_ID}
func (a *NetHTTPSummarizeAPI) GetSummarizeJob(ctx context.Context, jOBID string, opts RequestOptions) (result *SummarizeJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "summarize", url.PathEscape(jOBID))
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
	return Execute[*SummarizeJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/summarize/{JOB_ID}
func (a *NetHTTPSummarizeAPI) GetSummarizeJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *SummarizeJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "summarize", url.PathEscape(jOBID))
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
	return ExecuteWithResponse[*SummarizeJobResponse](client, req, opts)
}
