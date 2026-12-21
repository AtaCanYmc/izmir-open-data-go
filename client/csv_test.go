package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

func csvServer(t *testing.T, status int, body string) (*Client, string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return NewClient(WithHTTPClient(srv.Client())), srv.URL + "/f.csv"
}

func TestGetCSV_Rows(t *testing.T) {
	body := "\uFEFF_id,\"AD\", ENLEM \n1,\"Konak\",38.4\n2,Bornova\n3,Buca,38.3,extra\n"
	c, url := csvServer(t, 200, body)
	got, err := GetCSV(context.Background(), c, url, ',')
	if err != nil {
		t.Fatal(err)
	}
	want := []map[string]string{
		{"_id": "1", "AD": "Konak", "ENLEM": "38.4"},
		{"_id": "2", "AD": "Bornova", "ENLEM": ""},
		{"_id": "3", "AD": "Buca", "ENLEM": "38.3"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

func TestGetCSV_Empty(t *testing.T) {
	for _, body := range []string{"", "A;B\n"} {
		c, url := csvServer(t, 200, body)
		got, err := GetCSV(context.Background(), c, url, ';')
		if err != nil || len(got) != 0 {
			t.Errorf("body %q: got %v, %v", body, got, err)
		}
	}
}

func TestStreamCSV_HTTPError(t *testing.T) {
	c, url := csvServer(t, 404, "gone")
	n := 0
	for _, err := range StreamCSV(context.Background(), c, url, ';') {
		n++
		var apiErr *core.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 {
			t.Errorf("err = %v", err)
		}
	}
	if n != 1 {
		t.Errorf("yielded %d times, want 1", n)
	}
}

// A body over MaxResponseBytes fails mid-stream, after the rows read so far.
func TestStreamCSV_BodyCap(t *testing.T) {
	c, url := csvServer(t, 200, "A;B\n1;2\n3;4\n5;6\n")
	c.MaxResponseBytes = 10
	var rows int
	var last error
	for _, err := range StreamCSV(context.Background(), c, url, ';') {
		if err != nil {
			last = err
			continue
		}
		rows++
	}
	if !errors.Is(last, ErrResponseTooLarge) || rows > 2 {
		t.Errorf("rows=%d err=%v", rows, last)
	}
}

// Breaking out of the loop must close the body: the server sees the
// connection go away before it has written everything.
func TestStreamCSV_EarlyStopClosesBody(t *testing.T) {
	var written atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("N\n"))
		line := []byte(strings.Repeat("1", 1023) + "\n")
		for i := 0; i < 100_000; i++ {
			if _, err := w.Write(line); err != nil {
				return
			}
			written.Add(int64(len(line)))
		}
	}))
	defer srv.Close()
	c := NewClient(WithHTTPClient(srv.Client()))
	n := 0
	for _, err := range StreamCSV(context.Background(), c, srv.URL, ';') {
		if err != nil {
			t.Fatal(err)
		}
		if n++; n == 3 {
			break
		}
	}
	srv.Close() // waits for the handler to return
	if w := written.Load(); w >= 100_000*1024 {
		t.Errorf("server wrote the whole body (%d bytes) after an early stop", w)
	}
}
