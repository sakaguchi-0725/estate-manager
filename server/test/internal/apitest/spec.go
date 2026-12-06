package apitest

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

type Spec struct {
	doc    *openapi3.T
	router routers.Router
}

func MustLoadSpec() *Spec {
	s, err := loadSpec(defaultSpecPath())
	if err != nil {
		log.Fatalf("apitest: %v", err)
	}
	return s
}

func LoadSpec(t *testing.T) *Spec {
	t.Helper()
	s, err := loadSpec(defaultSpecPath())
	if err != nil {
		t.Fatalf("apitest: %v", err)
	}
	return s
}

func LoadSpecFromFile(t *testing.T, path string) *Spec {
	t.Helper()
	s, err := loadSpec(path)
	if err != nil {
		t.Fatalf("apitest: %v", err)
	}
	return s
}

func loadSpec(path string) (*Spec, error) {
	loader := &openapi3.Loader{Context: context.Background(), IsExternalRefsAllowed: true}
	doc, err := loader.LoadFromFile(path)
	if err != nil {
		return nil, fmt.Errorf("load spec %s: %w", path, err)
	}
	if err = doc.Validate(loader.Context); err != nil {
		return nil, fmt.Errorf("validate spec: %w", err)
	}
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		return nil, fmt.Errorf("build router: %w", err)
	}
	return &Spec{doc: doc, router: router}, nil
}

func defaultSpecPath() string {
	_, file, _, _ := runtime.Caller(0)
	repoRoot := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	return filepath.Clean(filepath.Join(repoRoot, "docs", "05_api", "openapi.yml"))
}

func (s *Spec) validateResponse(r *Response) error {
	ctx := context.Background()

	serverURL := "http://localhost"
	if len(s.doc.Servers) > 0 {
		serverURL = s.doc.Servers[0].URL
	}

	rawPath, _, _ := strings.Cut(r.path, "?")

	httpReq, err := http.NewRequestWithContext(ctx, r.method, serverURL+rawPath, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	if r.reqContentType != "" {
		httpReq.Header.Set("Content-Type", r.reqContentType)
	}

	route, pathParams, err := s.router.FindRoute(httpReq)
	if err != nil {
		return fmt.Errorf("find route: %w", err)
	}

	reqInput := &openapi3filter.RequestValidationInput{
		Request:    httpReq,
		PathParams: pathParams,
		Route:      route,
		Options: &openapi3filter.Options{
			AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
		},
	}

	respInput := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: reqInput,
		Status:                 r.raw.StatusCode,
		Header:                 r.raw.Header,
		Options: &openapi3filter.Options{
			IncludeResponseStatus: true,
		},
	}
	respInput.SetBodyBytes(r.body)

	return openapi3filter.ValidateResponse(ctx, respInput)
}
