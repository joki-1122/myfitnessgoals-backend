package controllers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

// deadlineRecorder is an http.ResponseWriter that records the read/write deadlines
// set on it via http.NewResponseController. It mimics the deadline-capable writer
// the real *http.Server connection exposes.
type deadlineRecorder struct {
	http.ResponseWriter
	readDeadline  time.Time
	writeDeadline time.Time
}

func (d *deadlineRecorder) SetReadDeadline(t time.Time) error {
	d.readDeadline = t
	return nil
}

func (d *deadlineRecorder) SetWriteDeadline(t time.Time) error {
	d.writeDeadline = t
	return nil
}

// TestExtendUploadDeadline verifies the helper pushes both the read and write
// deadlines roughly uploadDeadline into the future. Without the fix the handlers
// keep the global 15s/30s timeouts and large uploads abort as a 502.
func TestExtendUploadDeadline(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/upload", http.NoBody)
	rec := &deadlineRecorder{ResponseWriter: httptest.NewRecorder()}
	c := e.NewContext(req, rec)

	before := time.Now()
	extendUploadDeadline(c)
	after := time.Now()

	if rec.readDeadline.IsZero() {
		t.Fatal("read deadline was not set")
	}
	if rec.writeDeadline.IsZero() {
		t.Fatal("write deadline was not set")
	}

	minExpected := before.Add(uploadDeadline)
	maxExpected := after.Add(uploadDeadline)

	if rec.readDeadline.Before(minExpected) || rec.readDeadline.After(maxExpected) {
		t.Errorf("read deadline %v not within expected window [%v, %v]", rec.readDeadline, minExpected, maxExpected)
	}
	if rec.writeDeadline.Before(minExpected) || rec.writeDeadline.After(maxExpected) {
		t.Errorf("write deadline %v not within expected window [%v, %v]", rec.writeDeadline, minExpected, maxExpected)
	}

	// The deadline must be comfortably beyond the strict global write timeout (30s),
	// otherwise large uploads to object storage would still be cut off.
	if rec.writeDeadline.Sub(before) <= 30*time.Second {
		t.Errorf("write deadline only %v out, must exceed the global 30s WriteTimeout", rec.writeDeadline.Sub(before))
	}
}
