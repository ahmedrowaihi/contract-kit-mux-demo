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

type TranscriptionVocabulariesAPI interface {
	// GET /video/v1/transcription-vocabularies
	ListTranscriptionVocabularies(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (*ListTranscriptionVocabulariesResponse, error)
	// GET /video/v1/transcription-vocabularies
	ListTranscriptionVocabulariesWithResponse(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (*ListTranscriptionVocabulariesResponse, *http.Response, error)
	// POST /video/v1/transcription-vocabularies
	CreateTranscriptionVocabulary(ctx context.Context, body *CreateTranscriptionVocabularyRequest, opts RequestOptions) (*TranscriptionVocabularyResponse, error)
	// POST /video/v1/transcription-vocabularies
	CreateTranscriptionVocabularyWithResponse(ctx context.Context, body *CreateTranscriptionVocabularyRequest, opts RequestOptions) (*TranscriptionVocabularyResponse, *http.Response, error)
	// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
	GetTranscriptionVocabulary(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, opts RequestOptions) (*TranscriptionVocabularyResponse, error)
	// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
	GetTranscriptionVocabularyWithResponse(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, opts RequestOptions) (*TranscriptionVocabularyResponse, *http.Response, error)
	// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
	UpdateTranscriptionVocabulary(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, body *UpdateTranscriptionVocabularyRequest, opts RequestOptions) (*TranscriptionVocabularyResponse, error)
	// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
	UpdateTranscriptionVocabularyWithResponse(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, body *UpdateTranscriptionVocabularyRequest, opts RequestOptions) (*TranscriptionVocabularyResponse, *http.Response, error)
	// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
	DeleteTranscriptionVocabulary(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, opts RequestOptions) error
	// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
	DeleteTranscriptionVocabularyWithResponse(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, opts RequestOptions) (*http.Response, error)
}

type NetHTTPTranscriptionVocabulariesAPI struct {
	client *APIClient
}

func NewNetHTTPTranscriptionVocabulariesAPI(client *APIClient) *NetHTTPTranscriptionVocabulariesAPI {
	return &NetHTTPTranscriptionVocabulariesAPI{client: client}
}

// GET /video/v1/transcription-vocabularies
func (a *NetHTTPTranscriptionVocabulariesAPI) ListTranscriptionVocabularies(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (result *ListTranscriptionVocabulariesResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies")
	q := u.Query()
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
	return Execute[*ListTranscriptionVocabulariesResponse](client, req, opts)
}

// GET /video/v1/transcription-vocabularies
func (a *NetHTTPTranscriptionVocabulariesAPI) ListTranscriptionVocabulariesWithResponse(ctx context.Context, limit *int32, page *int32, opts RequestOptions) (result *ListTranscriptionVocabulariesResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies")
	q := u.Query()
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
	return ExecuteWithResponse[*ListTranscriptionVocabulariesResponse](client, req, opts)
}

// POST /video/v1/transcription-vocabularies
func (a *NetHTTPTranscriptionVocabulariesAPI) CreateTranscriptionVocabulary(ctx context.Context, body *CreateTranscriptionVocabularyRequest, opts RequestOptions) (result *TranscriptionVocabularyResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies")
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
	return Execute[*TranscriptionVocabularyResponse](client, req, opts)
}

// POST /video/v1/transcription-vocabularies
func (a *NetHTTPTranscriptionVocabulariesAPI) CreateTranscriptionVocabularyWithResponse(ctx context.Context, body *CreateTranscriptionVocabularyRequest, opts RequestOptions) (result *TranscriptionVocabularyResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies")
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
	return ExecuteWithResponse[*TranscriptionVocabularyResponse](client, req, opts)
}

// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
func (a *NetHTTPTranscriptionVocabulariesAPI) GetTranscriptionVocabulary(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, opts RequestOptions) (result *TranscriptionVocabularyResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies", url.PathEscape(tRANSCRIPTIONVOCABULARYID))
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
	return Execute[*TranscriptionVocabularyResponse](client, req, opts)
}

// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
func (a *NetHTTPTranscriptionVocabulariesAPI) GetTranscriptionVocabularyWithResponse(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, opts RequestOptions) (result *TranscriptionVocabularyResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies", url.PathEscape(tRANSCRIPTIONVOCABULARYID))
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
	return ExecuteWithResponse[*TranscriptionVocabularyResponse](client, req, opts)
}

// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
func (a *NetHTTPTranscriptionVocabulariesAPI) UpdateTranscriptionVocabulary(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, body *UpdateTranscriptionVocabularyRequest, opts RequestOptions) (result *TranscriptionVocabularyResponse, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies", url.PathEscape(tRANSCRIPTIONVOCABULARYID))
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return Execute[*TranscriptionVocabularyResponse](client, req, opts)
}

// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
func (a *NetHTTPTranscriptionVocabulariesAPI) UpdateTranscriptionVocabularyWithResponse(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, body *UpdateTranscriptionVocabularyRequest, opts RequestOptions) (result *TranscriptionVocabularyResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies", url.PathEscape(tRANSCRIPTIONVOCABULARYID))
	req, err := http.NewRequestWithContext(ctx, "PUT", u.String(), nil)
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
	return ExecuteWithResponse[*TranscriptionVocabularyResponse](client, req, opts)
}

// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
func (a *NetHTTPTranscriptionVocabulariesAPI) DeleteTranscriptionVocabulary(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, opts RequestOptions) (err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies", url.PathEscape(tRANSCRIPTIONVOCABULARYID))
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnit(client, req, opts)
}

// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
func (a *NetHTTPTranscriptionVocabulariesAPI) DeleteTranscriptionVocabularyWithResponse(ctx context.Context, tRANSCRIPTIONVOCABULARYID string, opts RequestOptions) (resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "video", "v1", "transcription-vocabularies", url.PathEscape(tRANSCRIPTIONVOCABULARYID))
	req, err := http.NewRequestWithContext(ctx, "DELETE", u.String(), nil)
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
	return ExecuteUnitWithResponse(client, req, opts)
}
