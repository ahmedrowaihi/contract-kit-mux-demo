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

type FindKeyMomentsAPI interface {
	// POST /robots/v0/jobs/find-key-moments
	CreateFindKeyMomentsJob(ctx context.Context, body *CreateFindKeyMomentsJobRequest, opts RequestOptions) (*FindKeyMomentsJobResponse, error)
	// POST /robots/v0/jobs/find-key-moments
	CreateFindKeyMomentsJobWithResponse(ctx context.Context, body *CreateFindKeyMomentsJobRequest, opts RequestOptions) (*FindKeyMomentsJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/find-key-moments/{JOB_ID}
	GetFindKeyMomentsJob(ctx context.Context, jOBID string, opts RequestOptions) (*FindKeyMomentsJobResponse, error)
	// GET /robots/v0/jobs/find-key-moments/{JOB_ID}
	GetFindKeyMomentsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*FindKeyMomentsJobResponse, *http.Response, error)
}

type NetHTTPFindKeyMomentsAPI struct {
	client *APIClient
}

func NewNetHTTPFindKeyMomentsAPI(client *APIClient) *NetHTTPFindKeyMomentsAPI {
	return &NetHTTPFindKeyMomentsAPI{client: client}
}

// POST /robots/v0/jobs/find-key-moments
func (a *NetHTTPFindKeyMomentsAPI) CreateFindKeyMomentsJob(ctx context.Context, body *CreateFindKeyMomentsJobRequest, opts RequestOptions) (result *FindKeyMomentsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "find-key-moments")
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
	return Execute[*FindKeyMomentsJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/find-key-moments
func (a *NetHTTPFindKeyMomentsAPI) CreateFindKeyMomentsJobWithResponse(ctx context.Context, body *CreateFindKeyMomentsJobRequest, opts RequestOptions) (result *FindKeyMomentsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "find-key-moments")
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
	return ExecuteWithResponse[*FindKeyMomentsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/find-key-moments/{JOB_ID}
func (a *NetHTTPFindKeyMomentsAPI) GetFindKeyMomentsJob(ctx context.Context, jOBID string, opts RequestOptions) (result *FindKeyMomentsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "find-key-moments", url.PathEscape(jOBID))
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
	return Execute[*FindKeyMomentsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/find-key-moments/{JOB_ID}
func (a *NetHTTPFindKeyMomentsAPI) GetFindKeyMomentsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *FindKeyMomentsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "find-key-moments", url.PathEscape(jOBID))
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
	return ExecuteWithResponse[*FindKeyMomentsJobResponse](client, req, opts)
}
