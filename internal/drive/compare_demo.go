//go:build comparefixture

package drive

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/thedavidweng/openkara/internal/cache"
)

type localDrive struct{}

func DemoReader() *Client {
	c := New(func(context.Context) (string, error) { return "fixture", nil })
	c.http.Transport = localDrive{}
	return c
}

func (localDrive) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != "GET" {
		return nil, ErrForbidden
	}
	var payload []byte
	switch path.Base(req.URL.Path) {
	case "about":
		payload = []byte(`{"user":{"permissionId":"fixture"}}`)
	case "files":
		q := req.URL.Query().Get("q")
		switch {
		case strings.Contains(q, "'root'"):
			payload = []byte(`{"files":[{"id":"ok","name":"openkara","mimeType":"application/vnd.google-apps.folder"},{"id":"partial","name":"partial","mimeType":"application/vnd.google-apps.folder"}]}`)
		case strings.Contains(q, "name = 'openkara.db'"):
			b := "b"
			if strings.Contains(q, "'partial'") {
				b = "bad"
			}
			payload = []byte(fmt.Sprintf(`{"files":[{"id":"%s","name":"openkara.db","version":"1","modifiedTime":"2026-12-31T17:42:00Z"},{"id":"a","name":"openkara.db","version":"1","modifiedTime":"2026-12-30T04:18:00Z"}]}`, b))
		default:
			payload = []byte(`{"files":[]}`)
		}
	case "bad":
		payload = []byte("bad database")
	case "a", "b":
		dir, err := os.MkdirTemp("", "comparison-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(dir)
		db, err := cache.Open(dir + "/openkara.db")
		if err != nil {
			return nil, err
		}
		defer db.Close()
		// The two copies hold different songs, so the comparison shows real
		// differences instead of two identical-looking cards.
		songs := []string{"夜航", "星光以北", "远方", "候鸟"}
		artists := []string{"海岸乐队", "小岛电台", "晨光", "夜航乐团"}
		if path.Base(req.URL.Path) == "b" {
			songs = []string{"海边来信", "下个路口"}
			artists = []string{"灯塔组合", "晚班车乐队"}
		}
		for i, title := range songs {
			_, err = db.Exec("INSERT INTO songs(hash,title,artist,imported_at) VALUES(?,?,?,?)", title, title, artists[i], 10-i)
			if err != nil {
				return nil, err
			}
		}
		db.Close()
		payload, err = os.ReadFile(dir + "/openkara.db")
		if err != nil {
			return nil, err
		}
	default:
		return nil, ErrMissing
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(payload)), ContentLength: int64(len(payload)), Header: http.Header{}}, nil
}
