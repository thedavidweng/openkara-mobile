// Package drive reads desktop OpenKara snapshots into private scratch storage.
package drive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

var (
	ErrOffline    = errors.New("drive unavailable")
	ErrForbidden  = errors.New("drive access denied")
	ErrNotLibrary = errors.New("not a supported OpenKara library")
	ErrMissing    = errors.New("drive item unavailable")
	ErrNoDatabase = fmt.Errorf("%w: missing openkara.db", ErrNotLibrary)
	ErrUnreadable = fmt.Errorf("%w: cannot read database", ErrNotLibrary)
	ErrVersion    = fmt.Errorf("%w: newer database", ErrNotLibrary)
	errNoEntry    = fmt.Errorf("%w: no directory entry", ErrMissing)
	errLimit      = errors.New("drive response exceeds limit")
)

const folderMIME = "application/vnd.google-apps.folder"

// shortcutMIME is a Drive shortcut. A shortcut to a folder is how a shared
// library usually reaches the user's own Drive, so the listing follows it.
const shortcutMIME = "application/vnd.google-apps.shortcut"

type (
	Folder struct{ ID, Name string }
	Client struct {
		snapshotID string
		token      func(context.Context) (string, error)
		base       string
		http       *http.Client
	}
)

func New(token func(context.Context) (string, error)) *Client {
	return &Client{token: token, base: "https://www.googleapis.com/drive/v3/files", http: &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) get(ctx context.Context, suffix string, limit int64, dst io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+suffix, http.NoBody)
	if err != nil {
		return ErrMissing
	}
	token, err := c.token(ctx)
	if err != nil {
		return err
	}
	if token == "" {
		return ErrForbidden
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrOffline
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
	case 401, 403:
		return ErrForbidden
	case 404, 410:
		return ErrMissing
	default:
		return ErrOffline
	}
	if res.ContentLength > limit {
		return errLimit
	}
	n, err := io.Copy(dst, io.LimitReader(res.Body, limit+1))
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var pe *os.PathError
		if errors.As(err, &pe) {
			return err
		}
		return ErrOffline
	}
	if n > limit {
		return errLimit
	}
	if n == 0 {
		return ErrMissing
	}
	return nil
}

func quote(value string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(value) + "'"
}

func (c *Client) list(ctx context.Context, parent, name string, folders bool) ([]driveFile, error) {
	if parent == "" {
		parent = "root"
	}
	q := quote(parent) + " in parents and trashed = false"
	if name != "" {
		q += " and name = " + quote(name)
	}
	if folders {
		q += " and (mimeType = " + quote(folderMIME) + " or mimeType = " + quote(shortcutMIME) + ")"
	} else {
		q += " and mimeType != " + quote(folderMIME)
	}
	v := url.Values{"q": {q}, "fields": {"nextPageToken,incompleteSearch,files(id,name,mimeType,modifiedTime,version,shortcutDetails(targetId,targetMimeType))"}, "pageSize": {"1000"}, "supportsAllDrives": {"true"}, "includeItemsFromAllDrives": {"true"}}
	var out []driveFile
	seen := map[string]bool{}
	for page := 0; page < 32; page++ {
		var buf bytes.Buffer
		if err := c.get(ctx, "?"+v.Encode(), 2<<20, &buf); err != nil {
			return nil, err
		}
		var data struct {
			NextPageToken    string
			IncompleteSearch bool
			Files            []driveFile
		}
		if json.Unmarshal(buf.Bytes(), &data) != nil || data.IncompleteSearch {
			return nil, ErrOffline
		}
		for i := range data.Files {
			f := &data.Files[i]
			if f.ID == "" || f.ID == "." || f.ID == ".." || seen[f.ID] || name != "" && f.Name != name {
				continue
			}
			isFolder := f.MimeType == folderMIME
			if f.MimeType == shortcutMIME {
				// Only a shortcut to a folder counts as a folder here.
				isFolder = f.ShortcutDetails.TargetMimeType == folderMIME
				if isFolder {
					// Browse the target so the files inside are found.
					f.ID = f.ShortcutDetails.TargetID
					f.MimeType = folderMIME
				}
			}
			if folders != isFolder {
				continue
			}
			if f.ID == "" {
				continue
			}
			seen[f.ID] = true
			out = append(out, *f)
			if len(out) > 32000 {
				return nil, errLimit
			}
		}
		if data.NextPageToken == "" {
			return out, nil
		}
		v.Set("pageToken", data.NextPageToken)
	}
	return nil, errLimit
}

func (c *Client) Folders(ctx context.Context, parentID string) ([]Folder, error) {
	files, err := c.list(ctx, parentID, "", true)
	items := make([]Folder, 0, len(files))
	for i := range files {
		items = append(items, Folder{files[i].ID, files[i].Name})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Name == items[j].Name {
			return items[i].ID < items[j].ID
		}
		return items[i].Name < items[j].Name
	})
	return items, err
}

// Never guess between two snapshots or managed objects with the same path.
func (c *Client) download(ctx context.Context, parent, path string, limit int64, dst io.Writer) error {
	// CompareAll pins each private copy of the client to one listed file.
	if path == snapshot && c.snapshotID != "" {
		return c.get(ctx, "/"+url.PathEscape(c.snapshotID)+"?alt=media&supportsAllDrives=true", limit, dst)
	}
	parts := strings.Split(path, "/")
	for i, name := range parts {
		files, err := c.list(ctx, parent, name, i < len(parts)-1)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return errNoEntry
		}
		if len(files) != 1 {
			return ErrNotLibrary
		}
		parent = files[0].ID
	}
	return c.get(ctx, "/"+url.PathEscape(parent)+"?alt=media&supportsAllDrives=true", limit, dst)
}
