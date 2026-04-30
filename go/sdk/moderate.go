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

type ModerateAPI interface {
	// POST /robots/v0/jobs/moderate
	CreateModerateJob(ctx context.Context, body *CreateModerateJobRequest, opts RequestOptions) (*ModerateJobResponse, error)
	// POST /robots/v0/jobs/moderate
	CreateModerateJobWithResponse(ctx context.Context, body *CreateModerateJobRequest, opts RequestOptions) (*ModerateJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/moderate/{JOB_ID}
	GetModerateJob(ctx context.Context, jOBID string, opts RequestOptions) (*ModerateJobResponse, error)
	// GET /robots/v0/jobs/moderate/{JOB_ID}
	GetModerateJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*ModerateJobResponse, *http.Response, error)
}

type NetHTTPModerateAPI struct {
	client *APIClient
}

func NewNetHTTPModerateAPI(client *APIClient) *NetHTTPModerateAPI {
	return &NetHTTPModerateAPI{client: client}
}

// POST /robots/v0/jobs/moderate
func (a *NetHTTPModerateAPI) CreateModerateJob(ctx context.Context, body *CreateModerateJobRequest, opts RequestOptions) (result *ModerateJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "moderate")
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
	return Execute[*ModerateJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/moderate
func (a *NetHTTPModerateAPI) CreateModerateJobWithResponse(ctx context.Context, body *CreateModerateJobRequest, opts RequestOptions) (result *ModerateJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "moderate")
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
	return ExecuteWithResponse[*ModerateJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/moderate/{JOB_ID}
func (a *NetHTTPModerateAPI) GetModerateJob(ctx context.Context, jOBID string, opts RequestOptions) (result *ModerateJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "moderate", url.PathEscape(jOBID))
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
	return Execute[*ModerateJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/moderate/{JOB_ID}
func (a *NetHTTPModerateAPI) GetModerateJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *ModerateJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "moderate", url.PathEscape(jOBID))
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
	return ExecuteWithResponse[*ModerateJobResponse](client, req, opts)
}
