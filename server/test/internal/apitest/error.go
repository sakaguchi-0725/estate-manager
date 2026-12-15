package apitest

import "github.com/sakaguchi-0725/estate-manager/server/internal/apperr"

type ErrorBody struct {
	Code    apperr.ErrCode `json:"code"`
	Message string         `json:"message"`
}

func (r *Response) DecodeError() ErrorBody {
	helper(r.t)
	var body ErrorBody
	r.DecodeJSON(&body)
	return body
}

func (r *Response) AssertErrorCode(want apperr.ErrCode) *Response {
	helper(r.t)
	if got := r.DecodeError().Code; got != want {
		r.t.Fatalf("apitest: %s %s: error code = %q, want %q\nbody: %s",
			r.method, r.path, got, want, r.body)
	}
	return r
}
