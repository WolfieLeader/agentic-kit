package a

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
)

func badRequest(r *http.Request) {
	_, _ = io.ReadAll(r.Body) // want "unbounded read of http.Request.Body"

	var v any
	_ = json.NewDecoder(r.Body).Decode(&v) // want "unbounded read of http.Request.Body"
}

func badResponse(resp *http.Response) {
	_, _ = io.ReadAll(resp.Body) // want "unbounded io.ReadAll on http.Response.Body"
}

func badGzip(gz *gzip.Reader) {
	_, _ = io.ReadAll(gz) // want "decompression bombs"

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, gz) // want "decompression bombs"
}

func goodRequest(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	_, _ = io.ReadAll(r.Body)

	var v any
	_ = json.NewDecoder(r.Body).Decode(&v)
}

func goodInline(r *http.Request, resp *http.Response, gz *gzip.Reader) {
	_, _ = io.ReadAll(io.LimitReader(r.Body, 1<<20))
	_, _ = io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	_, _ = io.ReadAll(io.LimitReader(gz, 1<<20))

	var buf bytes.Buffer
	_, _ = io.CopyN(&buf, gz, 1<<20)
	_, _ = io.Copy(io.Discard, resp.Body)
}
