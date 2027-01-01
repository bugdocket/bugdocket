package httpapi

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

const maxIngestBytes = 2 << 20

var (
	errIngestTooLarge     = errors.New("Event is too large (2 MB max).")
	errUnsupportedCoding  = errors.New("This server accepts gzip, deflate, br, or zstd.")
	errDecompressFailed   = errors.New("The event payload could not be decompressed.")
	errIngestReadFailed   = errors.New("The event payload could not be read.")
	errIncompleteEnvelope = errors.New("The envelope is incomplete. Send the full payload.")
)

func readIngestBody(r *http.Request) ([]byte, error) {
	raw, err := readCapped(r.Body, maxIngestBytes)
	if err != nil {
		return nil, err
	}
	enc := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Encoding")))
	if enc == "" || enc == "identity" {
		return raw, nil
	}
	if strings.Contains(enc, ",") {
		return nil, errUnsupportedCoding
	}
	decoded, err := decompressBody(enc, raw)
	if err != nil {
		return nil, err
	}
	return decoded, nil
}

func decompressBody(enc string, raw []byte) ([]byte, error) {
	var reader io.ReadCloser
	switch enc {
	case "gzip", "x-gzip":
		zr, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, errDecompressFailed
		}
		reader = zr
	case "deflate":
		zr, err := zlib.NewReader(bytes.NewReader(raw))
		if err != nil {
			reader = flate.NewReader(bytes.NewReader(raw))
		} else {
			reader = zr
		}
	case "br":
		reader = io.NopCloser(brotli.NewReader(bytes.NewReader(raw)))
	case "zstd":
		zr, err := zstd.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, errDecompressFailed
		}
		reader = zr.IOReadCloser()
	default:
		return nil, errUnsupportedCoding
	}
	defer reader.Close()
	out, err := readCapped(reader, maxIngestBytes)
	if err != nil {
		if errors.Is(err, errIngestTooLarge) {
			return nil, err
		}
		return nil, errDecompressFailed
	}
	return out, nil
}

func readCapped(r io.Reader, max int) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, int64(max)+1))
	if err != nil {
		return nil, errIngestReadFailed
	}
	if len(body) > max {
		return nil, errIngestTooLarge
	}
	return body, nil
}

func ingestReadStatus(err error) (int, string) {
	switch {
	case errors.Is(err, errIngestTooLarge):
		return http.StatusRequestEntityTooLarge, errIngestTooLarge.Error()
	case errors.Is(err, errUnsupportedCoding):
		return http.StatusUnsupportedMediaType, errUnsupportedCoding.Error()
	case errors.Is(err, errDecompressFailed):
		return http.StatusBadRequest, errDecompressFailed.Error()
	default:
		return http.StatusBadRequest, err.Error()
	}
}
