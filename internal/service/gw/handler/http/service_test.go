package http

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rendau/ruto/internal/constant"
	appModel "github.com/rendau/ruto/internal/domain/app/model"
	authModel "github.com/rendau/ruto/internal/domain/auth/model"
	endpointModel "github.com/rendau/ruto/internal/domain/endpoint/model"
	rootModel "github.com/rendau/ruto/internal/domain/root/model"
	varsModel "github.com/rendau/ruto/internal/domain/vars/model"
	"github.com/rendau/ruto/internal/service/gw/handler/http/proxy"
	"github.com/rendau/ruto/internal/service/gw/service/seen"
)

func TestService_HTTPRouteMatchingAndProxying(t *testing.T) {
	tests := []struct {
		name              string
		endpoint          *endpointModel.Endpoint
		requestMethod     string
		requestPath       string
		wantBackendMethod string
		wantBackendPath   string
		wantBackendQuery  string
	}{
		{
			name: "GET endpoint forwards with app prefix stripped",
			endpoint: &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "profile",
				},
			},
			requestMethod:     http.MethodGet,
			requestPath:       "/account/profile?page=1",
			wantBackendMethod: http.MethodGet,
			wantBackendPath:   "/profile",
			wantBackendQuery:  "page=1",
		},
		{
			name: "empty endpoint type is treated as HTTP",
			endpoint: &endpointModel.Endpoint{
				Active: true,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "profile",
				},
			},
			requestMethod:     http.MethodGet,
			requestPath:       "/account/profile",
			wantBackendMethod: http.MethodGet,
			wantBackendPath:   "/profile",
		},
		{
			name: "wildcard method accepts non GET request",
			endpoint: &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: "*",
					Path:   "profile",
				},
			},
			requestMethod:     http.MethodPatch,
			requestPath:       "/account/profile",
			wantBackendMethod: http.MethodPatch,
			wantBackendPath:   "/profile",
		},
		{
			name: "custom backend path overrides forwarded path",
			endpoint: &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "profile",
				},
				Backend: endpointModel.Backend{
					CustomPath: "internal/me",
				},
			},
			requestMethod:     http.MethodGet,
			requestPath:       "/account/profile?expand=roles",
			wantBackendMethod: http.MethodGet,
			wantBackendPath:   "/internal/me",
			wantBackendQuery:  "expand=roles",
		},
		{
			name: "chi path params are forwarded as request path",
			endpoint: &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "users/{id}",
				},
			},
			requestMethod:     http.MethodGet,
			requestPath:       "/account/users/42",
			wantBackendMethod: http.MethodGet,
			wantBackendPath:   "/users/42",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backendHit := false
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				backendHit = true
				require.Equal(t, tt.wantBackendMethod, r.Method)
				require.Equal(t, tt.wantBackendPath, r.URL.Path)
				require.Equal(t, tt.wantBackendQuery, r.URL.RawQuery)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("ok"))
			}))
			defer backend.Close()

			service := newTestService(t, backend.URL, true, tt.endpoint, nil)

			rec := performRequest(service, tt.requestMethod, tt.requestPath, nil)

			require.True(t, backendHit)
			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, "ok", rec.Body.String())
		})
	}
}

func TestService_HTTPWildcardPath(t *testing.T) {
	var backendPaths []string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backendPaths = append(backendPaths, r.URL.Path)
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	snapshot := rootModel.NewEmpty()
	snapshot.Apps = []*appModel.App{
		{
			Active:        true,
			PathPrefix:    "/account",
			Name:          "account",
			AllowWildcard: true,
			Backend:       appModel.Backend{Url: backend.URL},
			Endpoints: []*endpointModel.Endpoint{
				{
					Active: true,
					Type:   endpointModel.TypeHTTP,
					Http:   endpointModel.Http{Method: http.MethodGet, Path: "docs/*"},
				},
				{
					Active:  true,
					Type:    endpointModel.TypeHTTP,
					Http:    endpointModel.Http{Method: http.MethodGet, Path: "docs/list"},
					Backend: endpointModel.Backend{CustomPath: "internal/list"},
				},
			},
		},
	}
	require.NoError(t, snapshot.Normalize())
	snapshot.InheritDown()
	snapshot.Interpolate()

	service, err := New(snapshot, proxy.NewTransport(0), nil, nil, nil, nil, nil)
	require.NoError(t, err)

	tests := []struct {
		requestPath     string
		wantCode        int
		wantBackendPath string
	}{
		{requestPath: "/account/docs/a", wantCode: http.StatusOK, wantBackendPath: "/docs/a"},
		{requestPath: "/account/docs/a/b/c.json", wantCode: http.StatusOK, wantBackendPath: "/docs/a/b/c.json"},
		{requestPath: "/account/docs/", wantCode: http.StatusOK, wantBackendPath: "/docs/"},
		// an exact route wins over the wildcard
		{requestPath: "/account/docs/list", wantCode: http.StatusOK, wantBackendPath: "/internal/list"},
		// the wildcard needs the trailing slash: the bare parent path is a different route
		{requestPath: "/account/docs", wantCode: http.StatusNotFound},
		{requestPath: "/account/other/a", wantCode: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.requestPath, func(t *testing.T) {
			backendPaths = nil

			rec := performRequest(service, http.MethodGet, tt.requestPath, nil)

			require.Equal(t, tt.wantCode, rec.Code)
			if tt.wantBackendPath == "" {
				require.Empty(t, backendPaths)
				return
			}
			require.Equal(t, []string{tt.wantBackendPath}, backendPaths)
		})
	}
}

func TestService_HTTPAllowTrailingSlash(t *testing.T) {
	type hit struct{ endpoint, path string }
	var hits []hit
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, hit{endpoint: r.Header.Get("X-Endpoint"), path: r.URL.Path})
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	newEndpoint := func(path, name string, allowTrailingSlash bool) *endpointModel.Endpoint {
		return &endpointModel.Endpoint{
			Active:             true,
			Type:               endpointModel.TypeHTTP,
			Http:               endpointModel.Http{Method: http.MethodGet, Path: path},
			Backend:            endpointModel.Backend{Headers: varsModel.Vars{"X-Endpoint": name}},
			AllowTrailingSlash: allowTrailingSlash,
		}
	}
	newService := func(allowTrailingSlash bool) *Service {
		snapshot := rootModel.NewEmpty()
		snapshot.Apps = []*appModel.App{
			{
				Active:        true,
				PathPrefix:    "/account",
				Name:          "account",
				AllowWildcard: true,
				Backend:       appModel.Backend{Url: backend.URL},
				Endpoints: []*endpointModel.Endpoint{
					newEndpoint("*", "mask", false),
					newEndpoint("compare", "compare", allowTrailingSlash),
					newEndpoint("", "root", allowTrailingSlash),
					newEndpoint("items/{id}", "item", allowTrailingSlash),
				},
			},
			{
				Active:        true,
				PathPrefix:    "/files",
				Name:          "files",
				AllowWildcard: true,
				Backend:       appModel.Backend{Url: backend.URL},
				Endpoints:     []*endpointModel.Endpoint{newEndpoint("*", "files-mask", true)},
			},
		}
		require.NoError(t, snapshot.Normalize())
		snapshot.InheritDown()
		snapshot.Interpolate()

		service, err := New(snapshot, proxy.NewTransport(0), nil, nil, nil, nil, nil)
		require.NoError(t, err)
		return service
	}

	tests := []struct {
		allowTrailingSlash bool
		requestPath        string
		wantCode           int
		want               hit
	}{
		{requestPath: "/account/compare", wantCode: http.StatusOK, want: hit{"compare", "/compare"}},
		// concrete routes without allow_trailing_slash answer 404 instead of falling into "*"
		{requestPath: "/account/compare/", wantCode: http.StatusNotFound},
		{requestPath: "/account/", wantCode: http.StatusNotFound},
		{requestPath: "/account/items/AB1/", wantCode: http.StatusNotFound},
		{requestPath: "/account/other/", wantCode: http.StatusOK, want: hit{"mask", "/other/"}},
		{allowTrailingSlash: true, requestPath: "/account/compare", wantCode: http.StatusOK, want: hit{"compare", "/compare"}},
		{allowTrailingSlash: true, requestPath: "/account/compare/", wantCode: http.StatusOK, want: hit{"compare", "/compare/"}},
		{allowTrailingSlash: true, requestPath: "/account/", wantCode: http.StatusOK, want: hit{"root", "/"}},
		{allowTrailingSlash: true, requestPath: "/account/items/AB1/", wantCode: http.StatusOK, want: hit{"item", "/items/AB1/"}},
		{allowTrailingSlash: true, requestPath: "/account/other/", wantCode: http.StatusOK, want: hit{"mask", "/other/"}},
		// the bare prefix of an app served by a wildcard only stays with the wildcard
		{requestPath: "/files/", wantCode: http.StatusOK, want: hit{"files-mask", "/"}},
		{allowTrailingSlash: true, requestPath: "/files/", wantCode: http.StatusOK, want: hit{"files-mask", "/"}},
	}

	services := map[bool]*Service{false: newService(false), true: newService(true)}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%t %s", tt.allowTrailingSlash, tt.requestPath), func(t *testing.T) {
			hits = nil

			rec := performRequest(services[tt.allowTrailingSlash], http.MethodGet, tt.requestPath, nil)

			require.Equal(t, tt.wantCode, rec.Code)
			if tt.wantCode != http.StatusOK {
				require.Empty(t, hits)
				return
			}
			require.Equal(t, []hit{tt.want}, hits)
		})
	}
}

func TestService_HTTPRoutePriority(t *testing.T) {
	ep := func(name, method, path string) *endpointModel.Endpoint {
		return &endpointModel.Endpoint{
			Active:  true,
			Type:    endpointModel.TypeHTTP,
			Http:    endpointModel.Http{Method: method, Path: path},
			Backend: endpointModel.Backend{Headers: varsModel.Vars{"X-Endpoint": name}},
		}
	}

	type request struct {
		method string
		path   string
		want   string
	}

	tests := []struct {
		name      string
		endpoints []*endpointModel.Endpoint
		requests  []request
	}{
		{
			name: "concrete method wins over any method on the same path",
			endpoints: []*endpointModel.Endpoint{
				ep("any", "*", "*"),
				ep("options", http.MethodOptions, "*"),
				ep("product", http.MethodGet, "product/{code}"),
			},
			requests: []request{
				{method: http.MethodOptions, path: "/account/catalog/offers", want: "options"},
				{method: http.MethodGet, path: "/account/catalog/offers", want: "any"},
				{method: http.MethodPost, path: "/account/catalog/offers", want: "any"},
				// the exact route has only GET: other methods fall back to the wildcards
				{method: http.MethodGet, path: "/account/product/AB123", want: "product"},
				{method: http.MethodOptions, path: "/account/product/AB123", want: "options"},
				{method: http.MethodPost, path: "/account/product/AB123", want: "any"},
			},
		},
		{
			name: "more specific path wins over a wider wildcard",
			endpoints: []*endpointModel.Endpoint{
				ep("root", "*", "*"),
				ep("catalog", "*", "catalog/*"),
				ep("offers", "*", "catalog/offers"),
			},
			requests: []request{
				{method: http.MethodGet, path: "/account/catalog/offers", want: "offers"},
				{method: http.MethodPost, path: "/account/catalog/offers", want: "offers"},
				{method: http.MethodGet, path: "/account/catalog/products", want: "catalog"},
				{method: http.MethodGet, path: "/account/basket", want: "root"},
			},
		},
	}

	for _, tt := range tests {
		for _, order := range permutations(tt.endpoints) {
			names := lo.Map(order, func(v *endpointModel.Endpoint, _ int) string { return v.Backend.Headers["X-Endpoint"] })
			t.Run(tt.name+"/"+strings.Join(names, ","), func(t *testing.T) {
				var got string
				backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					got = r.Header.Get("X-Endpoint")
					w.WriteHeader(http.StatusOK)
				}))
				defer backend.Close()

				snapshot := rootModel.NewEmpty()
				snapshot.Apps = []*appModel.App{
					{
						Active:        true,
						PathPrefix:    "/account",
						Name:          "account",
						AllowWildcard: true,
						Backend:       appModel.Backend{Url: backend.URL},
						Endpoints:     order,
					},
				}
				require.NoError(t, snapshot.Normalize())
				snapshot.InheritDown()
				snapshot.Interpolate()

				service, err := New(snapshot, proxy.NewTransport(0), nil, nil, nil, nil, nil)
				require.NoError(t, err)

				for _, req := range tt.requests {
					got = ""
					rec := performRequest(service, req.method, req.path, nil)
					require.Equal(t, http.StatusOK, rec.Code, "%s %s", req.method, req.path)
					assert.Equal(t, req.want, got, "%s %s", req.method, req.path)
				}
			})
		}
	}
}

// permutations returns every order of items, each as a fresh slice of copies:
// building a service normalizes the endpoints in place.
func permutations(items []*endpointModel.Endpoint) [][]*endpointModel.Endpoint {
	if len(items) <= 1 {
		return [][]*endpointModel.Endpoint{lo.Map(items, func(v *endpointModel.Endpoint, _ int) *endpointModel.Endpoint {
			return new(*v)
		})}
	}
	var result [][]*endpointModel.Endpoint
	for i := range items {
		rest := append(slices.Clone(items[:i]), items[i+1:]...)
		for _, tail := range permutations(rest) {
			result = append(result, append([]*endpointModel.Endpoint{new(*items[i])}, tail...))
		}
	}
	return result
}

func TestService_HTTPRequestScriptDirectResponse(t *testing.T) {
	backendHit := false
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backendHit = true
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	service := newTestService(t, backend.URL, true, &endpointModel.Endpoint{
		Active: true,
		Type:   endpointModel.TypeHTTP,
		Http:   endpointModel.Http{Method: http.MethodGet, Path: "verify.html"},
		Transform: endpointModel.Transform{
			Request: `return { response: { status: 200, headers: { "Content-Type": "text/html" }, body: "verification: " + req.path } };`,
		},
	}, nil)

	rec := performRequest(service, http.MethodGet, "/account/verify.html", nil)

	require.False(t, backendHit)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "text/html", rec.Header().Get("Content-Type"))
	require.Equal(t, "verification: /account/verify.html", rec.Body.String())
}

func TestService_HTTPWildcardSeenPaths(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/docs/missing" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	snapshot := rootModel.NewEmpty()
	snapshot.Apps = []*appModel.App{
		{
			Id:            "app-seen",
			Active:        true,
			PathPrefix:    "/account",
			Name:          "account",
			AllowWildcard: true,
			Backend:       appModel.Backend{Url: backend.URL},
			Endpoints: []*endpointModel.Endpoint{
				{
					Id:         "ep-wild",
					Active:     true,
					TrackPaths: true,
					Type:       endpointModel.TypeHTTP,
					Http:       endpointModel.Http{Method: "*", Path: "docs/*"},
				},
				{
					Id:     "ep-wild-untracked",
					Active: true,
					Type:   endpointModel.TypeHTTP,
					Http:   endpointModel.Http{Method: "*", Path: "files/*"},
				},
				{
					Id:     "ep-exact",
					Active: true,
					Type:   endpointModel.TypeHTTP,
					Http:   endpointModel.Http{Method: http.MethodGet, Path: "docs/list"},
				},
			},
		},
	}
	require.NoError(t, snapshot.Normalize())
	snapshot.InheritDown()
	snapshot.Interpolate()

	service, err := New(snapshot, proxy.NewTransport(0), nil, nil, nil, nil, nil)
	require.NoError(t, err)

	seen.Ins().Drain()
	performRequest(service, http.MethodGet, "/account/docs/15", nil)
	performRequest(service, http.MethodGet, "/account/docs/16?x=1", nil)
	performRequest(service, http.MethodPost, "/account/docs/16", nil)
	performRequest(service, http.MethodGet, "/account/docs/missing", nil)
	performRequest(service, http.MethodGet, "/account/docs/list", nil)
	performRequest(service, http.MethodGet, "/account/files/a.txt", nil)

	got := make(map[string]*seen.Item)
	for _, item := range seen.Ins().Drain() {
		require.Equal(t, "app-seen", item.AppId)
		require.Equal(t, "ep-wild", item.EndpointId, "exact endpoints and wildcards without track_paths are not recorded")
		got[item.Method+" "+item.Path] = item
	}

	require.Len(t, got, 3)
	require.EqualValues(t, 2, got["GET docs/{id}"].Hits)
	require.EqualValues(t, 0, got["GET docs/{id}"].HitsNotFound)
	require.EqualValues(t, 1, got["POST docs/{id}"].Hits)
	require.EqualValues(t, 1, got["GET docs/missing"].HitsNotFound)
}

func TestService_HTTPBackendRequestParams(t *testing.T) {
	backendHit := false
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backendHit = true
		require.Equal(t, "/profile", r.URL.Path)
		require.Equal(t, "app_only=1&ep_only=2&inbound=ok&shared=app-tenant", r.URL.RawQuery)
		require.Equal(t, "endpoint-token:app", r.Header.Get("X-App-Token"))
		require.Equal(t, "endpoint-token", r.Header.Get("X-Endpoint-Token"))
		require.Equal(t, "endpoint", r.Header.Get("X-Shared"))
		require.Equal(t, "client", r.Header.Get("X-Client"))
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	snapshot := rootModel.NewEmpty()
	snapshot.Variables = varsModel.Vars{
		"token":  "root-token",
		"tenant": "root-tenant",
	}
	snapshot.Apps = []*appModel.App{
		{
			Active:     true,
			PathPrefix: "/account",
			Name:       "account",
			Variables: varsModel.Vars{
				"tenant":    "app-tenant",
				"app_token": "{{token}}:app",
			},
			Backend: appModel.Backend{
				Url: backend.URL,
				Headers: varsModel.Vars{
					"X-App-Token": "{{app_token}}",
					"X-Shared":    "app",
				},
				QueryParams: varsModel.Vars{
					"app_only": "1",
					"shared":   "app",
				},
			},
			Endpoints: []*endpointModel.Endpoint{
				{
					Active: true,
					Type:   endpointModel.TypeHTTP,
					Http: endpointModel.Http{
						Method: http.MethodGet,
						Path:   "profile",
					},
					Variables: varsModel.Vars{
						"token": "endpoint-token",
					},
					Backend: endpointModel.Backend{
						Headers: varsModel.Vars{
							"X-Endpoint-Token": "{{token}}",
							"X-Shared":         "endpoint",
						},
						QueryParams: varsModel.Vars{
							"ep_only": "2",
							"shared":  "{{tenant}}",
						},
					},
				},
			},
		},
	}
	require.NoError(t, snapshot.Normalize())
	snapshot.InheritDown()
	snapshot.Interpolate()

	service, err := New(snapshot, proxy.NewTransport(0), nil, nil, nil, nil, nil)
	require.NoError(t, err)

	rec := performRequest(service, http.MethodGet, "/account/profile?inbound=ok&shared=inbound", http.Header{
		"X-Client": []string{"client"},
	})

	require.True(t, backendHit)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestService_RouteExclusionAndMethodHandling(t *testing.T) {
	tests := []struct {
		name           string
		appActive      bool
		endpoint       *endpointModel.Endpoint
		requestMethod  string
		requestPath    string
		wantStatusCode int
	}{
		{
			name:      "inactive app is not registered",
			appActive: false,
			endpoint: &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "profile",
				},
			},
			requestMethod:  http.MethodGet,
			requestPath:    "/account/profile",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:      "inactive endpoint is not registered",
			appActive: true,
			endpoint: &endpointModel.Endpoint{
				Active: false,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "profile",
				},
			},
			requestMethod:  http.MethodGet,
			requestPath:    "/account/profile",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:      "grpc endpoint is not registered in HTTP gateway",
			appActive: true,
			endpoint: &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeGRPC,
				Grpc: endpointModel.Grpc{
					Service: "account.AccountService",
					Method:  "Profile",
					Path:    "/account.AccountService/Profile",
				},
			},
			requestMethod:  http.MethodGet,
			requestPath:    "/account/account.AccountService/Profile",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:      "method mismatch returns method not allowed",
			appActive: true,
			endpoint: &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "profile",
				},
			},
			requestMethod:  http.MethodPost,
			requestPath:    "/account/profile",
			wantStatusCode: http.StatusMethodNotAllowed,
		},
		{
			name:      "unknown path returns not found",
			appActive: true,
			endpoint: &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "profile",
				},
			},
			requestMethod:  http.MethodGet,
			requestPath:    "/account/missing",
			wantStatusCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backendHit := false
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				backendHit = true
				w.WriteHeader(http.StatusOK)
			}))
			defer backend.Close()

			service := newTestService(t, backend.URL, tt.appActive, tt.endpoint, nil)

			rec := performRequest(service, tt.requestMethod, tt.requestPath, nil)

			require.False(t, backendHit)
			require.Equal(t, tt.wantStatusCode, rec.Code)
		})
	}
}

func TestService_AuthMiddleware(t *testing.T) {
	tests := []struct {
		name           string
		headers        http.Header
		wantStatusCode int
		wantBackendHit bool
	}{
		{
			name:           "missing api key is unauthorized",
			wantStatusCode: http.StatusUnauthorized,
			wantBackendHit: false,
		},
		{
			name: "valid api key is forwarded",
			headers: http.Header{
				"X-API-Key": []string{"secret"},
			},
			wantStatusCode: http.StatusOK,
			wantBackendHit: true,
		},
		{
			name: "invalid api key is unauthorized",
			headers: http.Header{
				"X-API-Key": []string{"wrong"},
			},
			wantStatusCode: http.StatusUnauthorized,
			wantBackendHit: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backendHit := false
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				backendHit = true
				w.WriteHeader(http.StatusOK)
			}))
			defer backend.Close()

			endpoint := &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "profile",
				},
				Auth: authModel.Auth{
					Enabled: true,
					Mode:    constant.AuthModeReplace,
					Methods: []*authModel.AuthMethod{
						{
							APIKey: &authModel.AuthMethodAPIKey{
								Header: "X-API-Key",
								Keys:   []authModel.AuthMethodAPIKeyItem{{Key: "secret"}},
							},
						},
					},
				},
			}
			service := newTestService(t, backend.URL, true, endpoint, nil)

			rec := performRequest(service, http.MethodGet, "/account/profile", tt.headers)

			require.Equal(t, tt.wantBackendHit, backendHit)
			require.Equal(t, tt.wantStatusCode, rec.Code)
		})
	}
}

func TestService_CorsMiddleware(t *testing.T) {
	tests := []struct {
		name             string
		cors             *rootModel.RootCors
		requestMethod    string
		requestPath      string
		headers          http.Header
		wantStatusCode   int
		wantBackendHit   bool
		wantAllowOrigin  string
		wantAllowMethods string
		wantAllowHeaders string
		wantAllowCreds   string
		wantMaxAge       string
		wantVaryContains []string
	}{
		{
			name:           "disabled cors forwards without cors headers",
			requestMethod:  http.MethodGet,
			requestPath:    "/account/profile",
			headers:        http.Header{"Origin": []string{"https://front.example"}},
			wantStatusCode: http.StatusOK,
			wantBackendHit: true,
		},
		{
			name: "allowed actual request gets cors headers",
			cors: &rootModel.RootCors{
				Enabled:          true,
				AllowCredentials: true,
				MaxAge:           "600",
				AllowOrigins:     []string{"https://front.example"},
				AllowMethods:     []string{http.MethodGet, http.MethodPost},
				AllowHeaders:     []string{"Authorization", "X-API-Key"},
			},
			requestMethod:    http.MethodGet,
			requestPath:      "/account/profile",
			headers:          http.Header{"Origin": []string{"https://front.example"}},
			wantStatusCode:   http.StatusOK,
			wantBackendHit:   true,
			wantAllowOrigin:  "https://front.example",
			wantAllowCreds:   "true",
			wantVaryContains: []string{"Origin"},
		},
		{
			name: "allowed preflight is handled before router",
			cors: &rootModel.RootCors{
				Enabled:          true,
				AllowCredentials: false,
				MaxAge:           "600",
				AllowOrigins:     []string{"*"},
				AllowMethods:     []string{http.MethodGet, http.MethodPost},
				AllowHeaders:     []string{"Authorization", "X-API-Key"},
			},
			requestMethod: http.MethodOptions,
			requestPath:   "/account/profile",
			headers: http.Header{
				"Origin":                        []string{"https://front.example"},
				"Access-Control-Request-Method": []string{http.MethodGet},
			},
			wantStatusCode:   http.StatusNoContent,
			wantBackendHit:   false,
			wantAllowOrigin:  "*",
			wantAllowMethods: "GET, POST",
			wantAllowHeaders: "Authorization, X-API-Key",
			wantMaxAge:       "600",
			wantVaryContains: []string{"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"},
		},
		{
			name: "wildcard methods and headers with credentials echo the preflight request",
			cors: &rootModel.RootCors{
				Enabled:          true,
				AllowCredentials: true,
				MaxAge:           "2h",
				AllowOrigins:     []string{"http://localhost:18082"},
				AllowMethods:     []string{"*"},
				AllowHeaders:     []string{"*"},
			},
			requestMethod: http.MethodOptions,
			requestPath:   "/account/profile",
			headers: http.Header{
				"Origin":                         []string{"http://localhost:18082"},
				"Access-Control-Request-Method":  []string{http.MethodPost},
				"Access-Control-Request-Headers": []string{"content-type, x-trace"},
			},
			wantStatusCode:   http.StatusNoContent,
			wantAllowOrigin:  "http://localhost:18082",
			wantAllowMethods: "POST",
			wantAllowHeaders: "content-type, x-trace",
			wantAllowCreds:   "true",
			wantMaxAge:       "7200",
			wantVaryContains: []string{"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"},
		},
		{
			name: "subdomain pattern admits a matching origin",
			cors: &rootModel.RootCors{
				Enabled:          true,
				AllowCredentials: true,
				AllowOrigins:     []string{"https://*.fronts.example"},
			},
			requestMethod:   http.MethodGet,
			requestPath:     "/account/profile",
			headers:         http.Header{"Origin": []string{"https://shop.fronts.example"}},
			wantStatusCode:  http.StatusOK,
			wantBackendHit:  true,
			wantAllowOrigin: "https://shop.fronts.example",
			wantAllowCreds:  "true",
		},
		{
			name: "subdomain pattern does not admit the apex",
			cors: &rootModel.RootCors{
				Enabled:      true,
				AllowOrigins: []string{"https://*.fronts.example"},
			},
			requestMethod:  http.MethodGet,
			requestPath:    "/account/profile",
			headers:        http.Header{"Origin": []string{"https://fronts.example"}},
			wantStatusCode: http.StatusOK,
			wantBackendHit: true,
		},
		{
			name: "disallowed preflight origin is rejected before router",
			cors: &rootModel.RootCors{
				Enabled:      true,
				AllowOrigins: []string{"https://front.example"},
				AllowMethods: []string{http.MethodGet},
			},
			requestMethod: http.MethodOptions,
			requestPath:   "/account/profile",
			headers: http.Header{
				"Origin":                        []string{"https://evil.example"},
				"Access-Control-Request-Method": []string{http.MethodGet},
			},
			wantStatusCode: http.StatusForbidden,
			wantBackendHit: false,
		},
		{
			name: "custom scheme origin such as capacitor is admitted on preflight",
			cors: &rootModel.RootCors{
				Enabled:          true,
				AllowCredentials: true,
				AllowOrigins:     []string{"capacitor://localhost"},
				AllowMethods:     []string{http.MethodGet, http.MethodPost},
				AllowHeaders:     []string{"Authorization"},
			},
			requestMethod: http.MethodOptions,
			requestPath:   "/account/profile",
			headers: http.Header{
				"Origin":                        []string{"capacitor://localhost"},
				"Access-Control-Request-Method": []string{http.MethodGet},
			},
			wantStatusCode:   http.StatusNoContent,
			wantBackendHit:   false,
			wantAllowOrigin:  "capacitor://localhost",
			wantAllowMethods: "GET, POST",
			wantAllowHeaders: "Authorization",
			wantAllowCreds:   "true",
			wantVaryContains: []string{"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backendHit := false
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				backendHit = true
				w.WriteHeader(http.StatusOK)
			}))
			defer backend.Close()

			endpoint := &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http: endpointModel.Http{
					Method: http.MethodGet,
					Path:   "profile",
				},
			}
			service := newTestService(t, backend.URL, true, endpoint, tt.cors)

			rec := performRequest(service, tt.requestMethod, tt.requestPath, tt.headers)

			require.Equal(t, tt.wantBackendHit, backendHit)
			require.Equal(t, tt.wantStatusCode, rec.Code)
			require.Equal(t, tt.wantAllowOrigin, rec.Header().Get("Access-Control-Allow-Origin"))
			require.Equal(t, tt.wantAllowMethods, rec.Header().Get("Access-Control-Allow-Methods"))
			require.Equal(t, tt.wantAllowHeaders, rec.Header().Get("Access-Control-Allow-Headers"))
			require.Equal(t, tt.wantAllowCreds, rec.Header().Get("Access-Control-Allow-Credentials"))
			require.Equal(t, tt.wantMaxAge, rec.Header().Get("Access-Control-Max-Age"))
			for _, wantVary := range tt.wantVaryContains {
				require.Contains(t, rec.Header().Values("Vary"), wantVary)
			}
		})
	}
}

func TestService_RedirectLocationRewrite(t *testing.T) {
	tests := []struct {
		name         string
		pathPrefix   string
		backendPath  string
		requestPath  string
		location     string // "{backend}" is replaced with the backend scheme://host
		wantLocation string
	}{
		{
			name:         "no backend path: host-relative redirect is prefixed",
			pathPrefix:   "/account",
			requestPath:  "/account/profile",
			location:     "/login",
			wantLocation: "/account/login",
		},
		{
			name:         "no backend path: root redirect is prefixed",
			pathPrefix:   "/account",
			requestPath:  "/account/profile",
			location:     "/",
			wantLocation: "/account/",
		},
		{
			name:         "path-relative redirect is kept untouched",
			pathPrefix:   "/account",
			requestPath:  "/account/profile",
			location:     "login",
			wantLocation: "login",
		},
		{
			name:         "absolute redirect to another host is kept untouched",
			pathPrefix:   "/account",
			requestPath:  "/account/profile",
			location:     "https://auth.example/login",
			wantLocation: "https://auth.example/login",
		},
		{
			name:         "protocol-relative redirect to another host is kept untouched",
			pathPrefix:   "/account",
			requestPath:  "/account/profile",
			location:     "//auth.example/login",
			wantLocation: "//auth.example/login",
		},
		{
			name:         "absolute redirect to the backend host becomes relative",
			pathPrefix:   "/account",
			requestPath:  "/account/profile",
			location:     "{backend}/login",
			wantLocation: "/account/login",
		},
		{
			name:         "B=/p, P=/p: backend path is not doubled",
			pathPrefix:   "/p",
			backendPath:  "/p",
			requestPath:  "/p/profile",
			location:     "/p/xyz",
			wantLocation: "/p/xyz",
		},
		{
			name:         "B=/p: redirect outside the backend path is kept",
			pathPrefix:   "/p",
			backendPath:  "/p",
			requestPath:  "/p/profile",
			location:     "/other",
			wantLocation: "/other",
		},
		{
			name:         "B=/p: absolute redirect to the backend host",
			pathPrefix:   "/p",
			backendPath:  "/p",
			requestPath:  "/p/profile",
			location:     "{backend}/p/xyz?a=1",
			wantLocation: "/p/xyz?a=1",
		},
		{
			name:         "B=/p: absolute redirect to the backend host outside B becomes relative",
			pathPrefix:   "/p",
			backendPath:  "/p",
			requestPath:  "/p/profile",
			location:     "{backend}/other",
			wantLocation: "/other",
		},
		{
			name:         "B=/api, P=/api/v1: backend path is replaced with the prefix",
			pathPrefix:   "/api/v1",
			backendPath:  "/api",
			requestPath:  "/api/v1/profile",
			location:     "/api/orders/1",
			wantLocation: "/api/v1/orders/1",
		},
		{
			name:         "B=/api, P=/api/v1: root redirect is kept",
			pathPrefix:   "/api/v1",
			backendPath:  "/api",
			requestPath:  "/api/v1/profile",
			location:     "/",
			wantLocation: "/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", strings.ReplaceAll(tt.location, "{backend}", "http://"+r.Host))
				w.WriteHeader(http.StatusFound)
			}))
			defer backend.Close()

			snapshot := rootModel.NewEmpty()
			snapshot.Apps = []*appModel.App{
				{
					Active:     true,
					PathPrefix: tt.pathPrefix,
					Name:       "app",
					Backend:    appModel.Backend{Url: backend.URL + tt.backendPath},
					Endpoints: []*endpointModel.Endpoint{
						{
							Active: true,
							Type:   endpointModel.TypeHTTP,
							Http:   endpointModel.Http{Method: http.MethodGet, Path: "profile"},
						},
					},
				},
			}
			require.NoError(t, snapshot.Normalize())
			snapshot.InheritDown()
			snapshot.Interpolate()

			service, err := New(snapshot, proxy.NewTransport(0), nil, nil, nil, nil, nil)
			require.NoError(t, err)

			rec := performRequest(service, http.MethodGet, tt.requestPath, nil)

			require.Equal(t, http.StatusFound, rec.Code)
			wantLocation := strings.ReplaceAll(tt.wantLocation, "{backend}", backend.URL)
			assert.Equal(t, wantLocation, rec.Header().Get("Location"))
		})
	}
}

func TestService_XForwardedHeaders(t *testing.T) {
	tests := []struct {
		name      string
		inHeaders http.Header
		wantFor   string
		wantProto string
		wantHost  string
	}{
		{
			name:      "direct request: client ip and plain http",
			wantFor:   "192.0.2.1",
			wantProto: "http",
			wantHost:  "example.com",
		},
		{
			name: "behind the edge proxy: its headers are kept, the client ip is appended",
			inHeaders: http.Header{
				"X-Forwarded-For":   {"198.51.100.1"},
				"X-Forwarded-Proto": {"https"},
				"X-Forwarded-Host":  {"mechta.kz"},
			},
			wantFor:   "198.51.100.1, 192.0.2.1",
			wantProto: "https",
			wantHost:  "mechta.kz",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got http.Header
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Clone()
				w.WriteHeader(http.StatusOK)
			}))
			defer backend.Close()

			service := newTestService(t, backend.URL, true, &endpointModel.Endpoint{
				Active: true,
				Type:   endpointModel.TypeHTTP,
				Http:   endpointModel.Http{Method: http.MethodGet, Path: "profile"},
			}, nil)

			// httptest.NewRequest uses host example.com and remote address 192.0.2.1
			rec := performRequest(service, http.MethodGet, "/account/profile", tt.inHeaders)

			require.Equal(t, http.StatusOK, rec.Code)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantFor, got.Get("X-Forwarded-For"))
			assert.Equal(t, tt.wantProto, got.Get("X-Forwarded-Proto"))
			assert.Equal(t, tt.wantHost, got.Get("X-Forwarded-Host"))
		})
	}
}

func newTestService(
	t *testing.T,
	backendURL string,
	appActive bool,
	endpoint *endpointModel.Endpoint,
	cors *rootModel.RootCors,
) *Service {
	t.Helper()

	snapshot := rootModel.NewEmpty()
	if cors != nil {
		snapshot.Cors = *cors
	}
	snapshot.Apps = []*appModel.App{
		{
			Active:     appActive,
			PathPrefix: "/account",
			Name:       "account",
			Backend: appModel.Backend{
				Url: backendURL,
			},
			Endpoints: []*endpointModel.Endpoint{endpoint},
		},
	}
	require.NoError(t, snapshot.Normalize())
	snapshot.InheritDown()
	snapshot.Interpolate()

	service, err := New(snapshot, proxy.NewTransport(0), nil, nil, nil, nil, nil)
	require.NoError(t, err)
	return service
}

func performRequest(service *Service, method string, path string, headers http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for key, values := range headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	rec := httptest.NewRecorder()
	service.ServeHTTP(rec, req)
	return rec
}
