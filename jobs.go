package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type JobsAPI interface {
	// GET /robots/v0/jobs
	ListJobs(ctx context.Context, workflow *ListJobsParamWorkflow, status *any, assetId *string, limit *int, page *int, opts RequestOptions) (*ListJobsResponse, error)
	// GET /robots/v0/jobs
	ListJobsWithResponse(ctx context.Context, workflow *ListJobsParamWorkflow, status *any, assetId *string, limit *int, page *int, opts RequestOptions) (*ListJobsResponse, *http.Response, error)
	// POST /robots/v0/jobs/{JOB_ID}/cancel
	CancelJob(ctx context.Context, jOBID string, opts RequestOptions) (*CancelJobResponse, error)
	// POST /robots/v0/jobs/{JOB_ID}/cancel
	CancelJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*CancelJobResponse, *http.Response, error)
}

type NetHTTPJobsAPI struct {
	client *APIClient
}

func NewNetHTTPJobsAPI(client *APIClient) *NetHTTPJobsAPI {
	return &NetHTTPJobsAPI{client: client}
}

// GET /robots/v0/jobs
func (a *NetHTTPJobsAPI) ListJobs(ctx context.Context, workflow *ListJobsParamWorkflow, status *any, assetId *string, limit *int, page *int, opts RequestOptions) (result *ListJobsResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs")
	q := u.Query()
	URLEncoding.AddScalar(q, "workflow", workflow)
	URLEncoding.AddScalar(q, "status", status)
	URLEncoding.AddScalar(q, "asset_id", assetId)
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	u.RawQuery = q.Encode()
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
	return Execute[*ListJobsResponse](client, req, opts)
}

// GET /robots/v0/jobs
func (a *NetHTTPJobsAPI) ListJobsWithResponse(ctx context.Context, workflow *ListJobsParamWorkflow, status *any, assetId *string, limit *int, page *int, opts RequestOptions) (result *ListJobsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs")
	q := u.Query()
	URLEncoding.AddScalar(q, "workflow", workflow)
	URLEncoding.AddScalar(q, "status", status)
	URLEncoding.AddScalar(q, "asset_id", assetId)
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	u.RawQuery = q.Encode()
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
	return ExecuteWithResponse[*ListJobsResponse](client, req, opts)
}

// POST /robots/v0/jobs/{JOB_ID}/cancel
func (a *NetHTTPJobsAPI) CancelJob(ctx context.Context, jOBID string, opts RequestOptions) (result *CancelJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", url.PathEscape(jOBID), "cancel")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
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
	return Execute[*CancelJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/{JOB_ID}/cancel
func (a *NetHTTPJobsAPI) CancelJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *CancelJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", url.PathEscape(jOBID), "cancel")
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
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
	return ExecuteWithResponse[*CancelJobResponse](client, req, opts)
}
