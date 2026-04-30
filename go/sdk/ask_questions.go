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

type AskQuestionsAPI interface {
	// POST /robots/v0/jobs/ask-questions
	CreateAskQuestionsJob(ctx context.Context, body *CreateAskQuestionsJobRequest, opts RequestOptions) (*AskQuestionsJobResponse, error)
	// POST /robots/v0/jobs/ask-questions
	CreateAskQuestionsJobWithResponse(ctx context.Context, body *CreateAskQuestionsJobRequest, opts RequestOptions) (*AskQuestionsJobResponse, *http.Response, error)
	// GET /robots/v0/jobs/ask-questions/{JOB_ID}
	GetAskQuestionsJob(ctx context.Context, jOBID string, opts RequestOptions) (*AskQuestionsJobResponse, error)
	// GET /robots/v0/jobs/ask-questions/{JOB_ID}
	GetAskQuestionsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (*AskQuestionsJobResponse, *http.Response, error)
}

type NetHTTPAskQuestionsAPI struct {
	client *APIClient
}

func NewNetHTTPAskQuestionsAPI(client *APIClient) *NetHTTPAskQuestionsAPI {
	return &NetHTTPAskQuestionsAPI{client: client}
}

// POST /robots/v0/jobs/ask-questions
func (a *NetHTTPAskQuestionsAPI) CreateAskQuestionsJob(ctx context.Context, body *CreateAskQuestionsJobRequest, opts RequestOptions) (result *AskQuestionsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "ask-questions")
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
	return Execute[*AskQuestionsJobResponse](client, req, opts)
}

// POST /robots/v0/jobs/ask-questions
func (a *NetHTTPAskQuestionsAPI) CreateAskQuestionsJobWithResponse(ctx context.Context, body *CreateAskQuestionsJobRequest, opts RequestOptions) (result *AskQuestionsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "ask-questions")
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
	return ExecuteWithResponse[*AskQuestionsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/ask-questions/{JOB_ID}
func (a *NetHTTPAskQuestionsAPI) GetAskQuestionsJob(ctx context.Context, jOBID string, opts RequestOptions) (result *AskQuestionsJobResponse, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "ask-questions", url.PathEscape(jOBID))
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
	return Execute[*AskQuestionsJobResponse](client, req, opts)
}

// GET /robots/v0/jobs/ask-questions/{JOB_ID}
func (a *NetHTTPAskQuestionsAPI) GetAskQuestionsJobWithResponse(ctx context.Context, jOBID string, opts RequestOptions) (result *AskQuestionsJobResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "robots", "v0", "jobs", "ask-questions", url.PathEscape(jOBID))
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
	return ExecuteWithResponse[*AskQuestionsJobResponse](client, req, opts)
}
