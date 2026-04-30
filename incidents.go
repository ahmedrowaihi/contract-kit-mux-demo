package mux

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
)

type IncidentsAPI interface {
	// GET /data/v1/incidents
	ListIncidents(ctx context.Context, limit *int32, page *int32, orderBy *ListIncidentsParamOrderBy, orderDirection *ListIncidentsParamOrderDirection, status *ListIncidentsParamStatus, severity *ListIncidentsParamSeverity, opts RequestOptions) (*ListIncidentsResponse, error)
	// GET /data/v1/incidents
	ListIncidentsWithResponse(ctx context.Context, limit *int32, page *int32, orderBy *ListIncidentsParamOrderBy, orderDirection *ListIncidentsParamOrderDirection, status *ListIncidentsParamStatus, severity *ListIncidentsParamSeverity, opts RequestOptions) (*ListIncidentsResponse, *http.Response, error)
	// GET /data/v1/incidents/{INCIDENT_ID}
	GetIncident(ctx context.Context, iNCIDENTID string, opts RequestOptions) (*IncidentResponse, error)
	// GET /data/v1/incidents/{INCIDENT_ID}
	GetIncidentWithResponse(ctx context.Context, iNCIDENTID string, opts RequestOptions) (*IncidentResponse, *http.Response, error)
	// GET /data/v1/incidents/{INCIDENT_ID}/related
	ListRelatedIncidents(ctx context.Context, iNCIDENTID string, limit *int32, page *int32, orderBy *ListRelatedIncidentsParamOrderBy, orderDirection *ListRelatedIncidentsParamOrderDirection, opts RequestOptions) (*ListRelatedIncidentsResponse, error)
	// GET /data/v1/incidents/{INCIDENT_ID}/related
	ListRelatedIncidentsWithResponse(ctx context.Context, iNCIDENTID string, limit *int32, page *int32, orderBy *ListRelatedIncidentsParamOrderBy, orderDirection *ListRelatedIncidentsParamOrderDirection, opts RequestOptions) (*ListRelatedIncidentsResponse, *http.Response, error)
}

type NetHTTPIncidentsAPI struct {
	client *APIClient
}

func NewNetHTTPIncidentsAPI(client *APIClient) *NetHTTPIncidentsAPI {
	return &NetHTTPIncidentsAPI{client: client}
}

// GET /data/v1/incidents
func (a *NetHTTPIncidentsAPI) ListIncidents(ctx context.Context, limit *int32, page *int32, orderBy *ListIncidentsParamOrderBy, orderDirection *ListIncidentsParamOrderDirection, status *ListIncidentsParamStatus, severity *ListIncidentsParamSeverity, opts RequestOptions) (result *ListIncidentsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "incidents")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "order_by", orderBy)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
	URLEncoding.AddScalar(q, "status", status)
	URLEncoding.AddScalar(q, "severity", severity)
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
	return Execute[*ListIncidentsResponse](client, req, opts)
}

// GET /data/v1/incidents
func (a *NetHTTPIncidentsAPI) ListIncidentsWithResponse(ctx context.Context, limit *int32, page *int32, orderBy *ListIncidentsParamOrderBy, orderDirection *ListIncidentsParamOrderDirection, status *ListIncidentsParamStatus, severity *ListIncidentsParamSeverity, opts RequestOptions) (result *ListIncidentsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "incidents")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "order_by", orderBy)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
	URLEncoding.AddScalar(q, "status", status)
	URLEncoding.AddScalar(q, "severity", severity)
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
	return ExecuteWithResponse[*ListIncidentsResponse](client, req, opts)
}

// GET /data/v1/incidents/{INCIDENT_ID}
func (a *NetHTTPIncidentsAPI) GetIncident(ctx context.Context, iNCIDENTID string, opts RequestOptions) (result *IncidentResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "incidents", url.PathEscape(iNCIDENTID))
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
	return Execute[*IncidentResponse](client, req, opts)
}

// GET /data/v1/incidents/{INCIDENT_ID}
func (a *NetHTTPIncidentsAPI) GetIncidentWithResponse(ctx context.Context, iNCIDENTID string, opts RequestOptions) (result *IncidentResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "incidents", url.PathEscape(iNCIDENTID))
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
	return ExecuteWithResponse[*IncidentResponse](client, req, opts)
}

// GET /data/v1/incidents/{INCIDENT_ID}/related
func (a *NetHTTPIncidentsAPI) ListRelatedIncidents(ctx context.Context, iNCIDENTID string, limit *int32, page *int32, orderBy *ListRelatedIncidentsParamOrderBy, orderDirection *ListRelatedIncidentsParamOrderDirection, opts RequestOptions) (result *ListRelatedIncidentsResponse, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "incidents", url.PathEscape(iNCIDENTID), "related")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "order_by", orderBy)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return Execute[*ListRelatedIncidentsResponse](client, req, opts)
}

// GET /data/v1/incidents/{INCIDENT_ID}/related
func (a *NetHTTPIncidentsAPI) ListRelatedIncidentsWithResponse(ctx context.Context, iNCIDENTID string, limit *int32, page *int32, orderBy *ListRelatedIncidentsParamOrderBy, orderDirection *ListRelatedIncidentsParamOrderDirection, opts RequestOptions) (result *ListRelatedIncidentsResponse, resp *http.Response, err error) {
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
	u.Path = path.Join(u.Path, "data", "v1", "incidents", url.PathEscape(iNCIDENTID), "related")
	q := u.Query()
	URLEncoding.AddScalar(q, "limit", limit)
	URLEncoding.AddScalar(q, "page", page)
	URLEncoding.AddScalar(q, "order_by", orderBy)
	URLEncoding.AddScalar(q, "order_direction", orderDirection)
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
	return ExecuteWithResponse[*ListRelatedIncidentsResponse](client, req, opts)
}
