package apitest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
)

type T interface {
	Fatal(args ...any)
	Fatalf(format string, args ...any)
}

func helper(t T) {
	if h, ok := t.(interface{ Helper() }); ok {
		h.Helper()
	}
}

type Client struct {
	server  *httptest.Server
	client  *http.Client
	spec    *Spec
	headers map[string]string
}

func New(handler http.Handler, spec *Spec) *Client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		panic(fmt.Sprintf("apitest: new cookie jar: %v", err))
	}
	srv := httptest.NewTLSServer(handler)
	client := srv.Client()
	client.Jar = jar
	return &Client{
		server:  srv,
		client:  client,
		spec:    spec,
		headers: map[string]string{},
	}
}

func (c *Client) Close() {
	c.server.Close()
}

func (c *Client) serverURL() *url.URL {
	u, err := url.Parse(c.server.URL)
	if err != nil {
		panic(fmt.Sprintf("apitest: parse server url: %v", err))
	}
	return u
}

func (c *Client) SetCookie(name, value string) {
	c.client.Jar.SetCookies(c.serverURL(), []*http.Cookie{{Name: name, Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode}})
}

func (c *Client) Cookie(name string) string {
	for _, ck := range c.client.Jar.Cookies(c.serverURL()) {
		if ck.Name == name {
			return ck.Value
		}
	}
	return ""
}

func (c *Client) ClearCookies() {
	jar, err := cookiejar.New(nil)
	if err != nil {
		panic(fmt.Sprintf("apitest: new cookie jar: %v", err))
	}
	c.client.Jar = jar
}

func (c *Client) SetHeader(key, value string) {
	c.headers[key] = value
}

func (c *Client) Request(t T, method, path string, body any) *Response {
	helper(t)

	var (
		reader      io.Reader
		contentType string
	)
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("apitest: marshal request body: %v", err)
		}
		reader = bytes.NewReader(b)
		contentType = "application/json"
	}

	req, err := http.NewRequestWithContext(context.Background(), method, c.server.URL+path, reader)
	if err != nil {
		t.Fatalf("apitest: new request %s %s: %v", method, path, err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	res, err := c.client.Do(req)
	if err != nil {
		t.Fatalf("apitest: do request %s %s: %v", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()

	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("apitest: read response body: %v", err)
	}

	return &Response{
		t:              t,
		raw:            res,
		body:           respBody,
		method:         method,
		path:           path,
		reqContentType: contentType,
		spec:           c.spec,
	}
}

func (c *Client) Get(t T, path string) *Response {
	return c.Request(t, http.MethodGet, path, nil)
}

func (c *Client) Post(t T, path string, body any) *Response {
	return c.Request(t, http.MethodPost, path, body)
}

func (c *Client) Patch(t T, path string, body any) *Response {
	return c.Request(t, http.MethodPatch, path, body)
}

func (c *Client) Delete(t T, path string) *Response {
	return c.Request(t, http.MethodDelete, path, nil)
}

type Response struct {
	t              T
	raw            *http.Response
	body           []byte
	method         string
	path           string
	reqContentType string
	spec           *Spec
}

func (r *Response) StatusCode() int { return r.raw.StatusCode }

func (r *Response) Header() http.Header { return r.raw.Header }

func (r *Response) Body() []byte { return r.body }

func (r *Response) AssertStatus(want int) *Response {
	helper(r.t)
	if r.raw.StatusCode != want {
		r.t.Fatalf("apitest: %s %s: status = %d, want %d\nbody: %s",
			r.method, r.path, r.raw.StatusCode, want, r.body)
	}
	return r
}

func (r *Response) DecodeJSON(dst any) *Response {
	helper(r.t)
	if err := json.Unmarshal(r.body, dst); err != nil {
		r.t.Fatalf("apitest: %s %s: decode json: %v\nbody: %s", r.method, r.path, err, r.body)
	}
	return r
}

func (r *Response) AssertConformsToSpec() *Response {
	helper(r.t)
	if r.spec == nil {
		r.t.Fatal("apitest: spec が設定されていません（New に *Spec を渡してください）")
	}
	if err := r.spec.validateResponse(r); err != nil {
		r.t.Fatalf("apitest: %s %s: 仕様不一致: %v\nbody: %s", r.method, r.path, err, r.body)
	}
	return r
}
