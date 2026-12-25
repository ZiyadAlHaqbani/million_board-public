package handlers

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"million_board/auth"
	"million_board/services"
	"million_board/types"
	"net/http"
	"reflect"
	"sync"

	"github.com/klauspost/compress/zstd"
)

// CheckForNilFields returns true if any pointer field in the provided struct is nil.
func CheckForNilFields_shallow(s interface{}) bool {
	v := reflect.ValueOf(s)

	if v.Kind() != reflect.Ptr {
		panic("CheckForNilFields: expected pointer to struct, got " + v.Kind().String())
	}

	v = v.Elem()
	if v.Kind() != reflect.Struct {
		panic("CheckForNilFields: expected pointer to struct, got pointer to " + v.Kind().String())
	}

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if field.Kind() == reflect.Ptr && field.IsNil() {
			return true
		}
	}

	return false
}

func checkAuth(r *http.Request) (types.Player, error) {

	token := r.Header.Get("Authorization")
	if token == "" {
		return types.Player{}, fmt.Errorf("auth token 'Authorization' couldn't be found")
	}

	claim, err := auth.VerifyToken(token)
	if err != nil {
		return types.Player{}, err
	}

	player, err := services.Mongo.GetPlayer(claim.Name)
	if err != nil {
		return types.Player{}, fmt.Errorf("couldn't fetch player data: %w", err)
	}

	return player, nil
}

func checkAuthLean(r *http.Request) error {
	token := r.Header.Get("Authorization")
	if token == "" {
		return fmt.Errorf("auth token 'Authorization' couldn't be found")
	}

	_, err := auth.VerifyToken(token)
	return err
}

var (
	poolFastest = sync.Pool{
		New: func() interface{} {
			enc, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedFastest))
			return enc
		},
	}
	poolDefault = sync.Pool{
		New: func() interface{} {
			enc, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedDefault))
			return enc
		},
	}
	poolBetter = sync.Pool{
		New: func() interface{} {
			enc, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBetterCompression))
			return enc
		},
	}
	poolBest = sync.Pool{
		New: func() interface{} {
			enc, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBestCompression))
			return enc
		},
	}
)

// CompressZstdFastest compresses using zstd.SpeedFastest. Thread-safe and pooled.
func CompressZstdFastest(src []byte) []byte {
	enc := poolFastest.Get().(*zstd.Encoder)
	defer poolFastest.Put(enc)
	return enc.EncodeAll(src, make([]byte, 0, len(src)))
}

// CompressZstdDefault compresses using zstd.SpeedDefault.
func CompressZstdDefault(src []byte) []byte {
	enc := poolDefault.Get().(*zstd.Encoder)
	defer poolDefault.Put(enc)
	return enc.EncodeAll(src, make([]byte, 0, len(src)))
}

// CompressZstdBetter compresses using zstd.SpeedBetterCompression.
func CompressZstdBetter(src []byte) []byte {
	enc := poolBetter.Get().(*zstd.Encoder)
	defer poolBetter.Put(enc)
	return enc.EncodeAll(src, make([]byte, 0, len(src)))
}

// CompressZstdBest compresses using zstd.SpeedBestCompression.
func CompressZstdBest(src []byte) []byte {
	enc := poolBest.Get().(*zstd.Encoder)
	defer poolBest.Put(enc)
	return enc.EncodeAll(src, make([]byte, 0, len(src)))
}

var gzipPool = sync.Pool{
	New: func() interface{} {
		w, _ := gzip.NewWriterLevel(nil, gzip.BestCompression)
		return w
	},
}

// CompressGzip compresses using standard gzip.BestCompression. Thread-safe and pooled.
func CompressGzip(src []byte) []byte {
	var buf bytes.Buffer
	zw := gzipPool.Get().(*gzip.Writer)
	defer gzipPool.Put(zw)

	zw.Reset(&buf)
	_, _ = zw.Write(src)
	_ = zw.Close()

	return buf.Bytes()
}

// CompressPlain returns the source byte array without any compression.
// Useful for debugging or when the reverse proxy (Nginx) handles compression.
func CompressPlain(src []byte) []byte {
	return src
}
