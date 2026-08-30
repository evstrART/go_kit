package rest

import (
	"bytes"
	"io"
	"net/http"
)

type bufferedWriter struct {
	http.ResponseWriter

	buf    *bytes.Buffer
	status int
	err    error
}

func NewBufferedWriter(w http.ResponseWriter) *bufferedWriter {
	return &bufferedWriter{
		ResponseWriter: w,
		buf:            bytes.NewBuffer(nil),
	}
}

func (bw *bufferedWriter) WriteHeader(status int) {
	bw.status = status
}

func (bw *bufferedWriter) Write(b []byte) (int, error) {
	return bw.buf.Write(b)
}

func (bw *bufferedWriter) Flush() error {
	if bw.err != nil {
		return bw.err
	}

	bw.ResponseWriter.WriteHeader(bw.status)
	_, err := io.Copy(bw.ResponseWriter, bw.buf)
	if err != nil {
		bw.err = err

		return err
	}

	return nil
}
