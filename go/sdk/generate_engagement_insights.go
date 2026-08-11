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

type GenerateEngagementInsightsAPI interface {
	// POST /robots/v0/jobs/generate-engagement-insights
	CreateGenerateEngagementInsightsJob(ctx context.Context, body *CreateGenerateEngagementInsightsJobRequest, opts RequestOptions) (*GenerateEngagementInsightsJobResponse, error)
	// POST /robots/v0/jobs/generate-engagement-insights
	CreateGenerateEngagementInsightsJobWithResponse(ctx context.Context, body *CreateGenerateEngagementInsightsJobRequest, opts RequestOptions) (*GenerateEngagementInsightsJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID}
	GetGenerateEngagementInsightsJob(ctx context.Context, jOBID string, opts RequestOptions) (*GenerateEngagementInsightsJobResponse, error)
	// GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID}
	GetGenerateEngagementInsightsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*GenerateEngagementInsightsJobResponse, *http.Response, error)
}

type NetHTTPGenerateEngagementInsightsAPI struct {
	client *APIClient
}

func NewNetHTTPGenerateEngagementInsightsAPI(client *APIClient) *NetHTTPGenerateEngagementInsightsAPI {
	return &NetHTTPGenerateEngagementInsightsAPI{client: client}
}

// POST /robots/v0/jobs/generate-engagement-insights
func (a *NetHTTPGenerateEngagementInsightsAPI) CreateGenerateEngagementInsightsJob(ctx context.Context, body *CreateGenerateEngagementInsightsJobRequest, opts RequestOptions) (result *GenerateEngagementInsightsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-engagement-insights")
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
	return Execute[*GenerateEngagementInsightsJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/generate-engagement-insights
func (a *NetHTTPGenerateEngagementInsightsAPI) CreateGenerateEngagementInsightsJobWithResponse(ctx context.Context, body *CreateGenerateEngagementInsightsJobRequest, opts RequestOptions) (result *GenerateEngagementInsightsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-engagement-insights")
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
	return ExecuteWithResponse[*GenerateEngagementInsightsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID}
func (a *NetHTTPGenerateEngagementInsightsAPI) GetGenerateEngagementInsightsJob(ctx context.Context, jOBID string, opts RequestOptions) (result *GenerateEngagementInsightsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-engagement-insights", url.PathEscape(jOBID))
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
	return Execute[*GenerateEngagementInsightsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID}
func (a *NetHTTPGenerateEngagementInsightsAPI) GetGenerateEngagementInsightsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *GenerateEngagementInsightsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "generate-engagement-insights", url.PathEscape(jOBID))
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
	return ExecuteWithResponse[*GenerateEngagementInsightsJobResponse](client, req, opts)
}
