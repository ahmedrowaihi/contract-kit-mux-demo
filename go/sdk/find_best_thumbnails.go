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

type FindBestThumbnailsAPI interface {
	// POST /robots/v0/jobs/find-best-thumbnails
	CreateFindBestThumbnailsJob(ctx context.Context, body *CreateFindBestThumbnailsJobRequest, opts RequestOptions) (*FindBestThumbnailsJobResponse, error)
	// POST /robots/v0/jobs/find-best-thumbnails
	CreateFindBestThumbnailsJobWithResponse(ctx context.Context, body *CreateFindBestThumbnailsJobRequest, opts RequestOptions) (*FindBestThumbnailsJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID}
	GetFindBestThumbnailsJob(ctx context.Context, jOBID string, opts RequestOptions) (*FindBestThumbnailsJobResponse, error)
	// GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID}
	GetFindBestThumbnailsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*FindBestThumbnailsJobResponse, *http.Response, error)
}

type NetHTTPFindBestThumbnailsAPI struct {
	client *APIClient
}

func NewNetHTTPFindBestThumbnailsAPI(client *APIClient) *NetHTTPFindBestThumbnailsAPI {
	return &NetHTTPFindBestThumbnailsAPI{client: client}
}

// POST /robots/v0/jobs/find-best-thumbnails
func (a *NetHTTPFindBestThumbnailsAPI) CreateFindBestThumbnailsJob(ctx context.Context, body *CreateFindBestThumbnailsJobRequest, opts RequestOptions) (result *FindBestThumbnailsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "find-best-thumbnails")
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
	return Execute[*FindBestThumbnailsJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/find-best-thumbnails
func (a *NetHTTPFindBestThumbnailsAPI) CreateFindBestThumbnailsJobWithResponse(ctx context.Context, body *CreateFindBestThumbnailsJobRequest, opts RequestOptions) (result *FindBestThumbnailsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "find-best-thumbnails")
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
	return ExecuteWithResponse[*FindBestThumbnailsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID}
func (a *NetHTTPFindBestThumbnailsAPI) GetFindBestThumbnailsJob(ctx context.Context, jOBID string, opts RequestOptions) (result *FindBestThumbnailsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "find-best-thumbnails", url.PathEscape(jOBID))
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
	return Execute[*FindBestThumbnailsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID}
func (a *NetHTTPFindBestThumbnailsAPI) GetFindBestThumbnailsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *FindBestThumbnailsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "find-best-thumbnails", url.PathEscape(jOBID))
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
	return ExecuteWithResponse[*FindBestThumbnailsJobResponse](client, req, opts)
}
