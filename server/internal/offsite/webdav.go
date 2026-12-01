package offsite

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
)

// WebDAV is a folder on a WebDAV server (Nextcloud, ownCloud, …), reached
// with HTTP Basic authentication over TLS.
type WebDAV struct {
	Folder   *url.URL // https://host/remote.php/dav/files/me/qinqin/ (ParseHTTPS)
	Username string
	Password string
	Net      Net

	http *http.Client
}

func (d *WebDAV) client() *http.Client {
	if d.http == nil {
		d.http = d.Net.client()
	}
	return d.http
}

func (d *WebDAV) folderURL() *url.URL {
	u := *d.Folder
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	u.RawPath = ""
	return &u
}

func (d *WebDAV) objectURL(name string) *url.URL {
	u := d.folderURL()
	u.Path += name
	return u
}

func (d *WebDAV) do(ctx context.Context, method string, u *url.URL, body io.Reader, size int64, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, fail(CodeTarget, err)
	}
	if body != nil {
		req.ContentLength = size
		if size == 0 {
			req.Body = http.NoBody
		}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if d.Username != "" || d.Password != "" {
		req.SetBasicAuth(d.Username, d.Password)
	}
	resp, err := d.client().Do(req)
	if err != nil {
		return nil, netError(strings.ToLower(method), err)
	}
	return resp, nil
}

const propfindBody = `<?xml version="1.0" encoding="utf-8"?><d:propfind xmlns:d="DAV:"><d:prop><d:resourcetype/></d:prop></d:propfind>`

// Prepare checks the folder and creates it (one level: its parent must
// exist) when the server says it is missing.
func (d *WebDAV) Prepare(ctx context.Context) error {
	resp, err := d.do(ctx, "PROPFIND", d.folderURL(), strings.NewReader(propfindBody), int64(len(propfindBody)),
		map[string]string{"Depth": "0", "Content-Type": "application/xml; charset=utf-8"})
	if err != nil {
		return err
	}
	drain(resp.Body)
	switch {
	case resp.StatusCode == http.StatusMultiStatus || resp.StatusCode == http.StatusOK:
		return nil
	case resp.StatusCode != http.StatusNotFound:
		return statusError("propfind", resp.StatusCode)
	}
	resp, err = d.do(ctx, "MKCOL", d.folderURL(), nil, 0, nil)
	if err != nil {
		return err
	}
	drain(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusMethodNotAllowed {
		return statusError("mkcol", resp.StatusCode)
	}
	return nil
}

// Put uploads one file.
func (d *WebDAV) Put(ctx context.Context, name string, body io.Reader, size int64, _ string) error {
	resp, err := d.do(ctx, http.MethodPut, d.objectURL(name), body, size, map[string]string{"Content-Type": "application/octet-stream"})
	if err != nil {
		return err
	}
	defer drain(resp.Body)
	if resp.StatusCode/100 != 2 {
		return statusError("put", resp.StatusCode)
	}
	return nil
}

// Get downloads one file.
func (d *WebDAV) Get(ctx context.Context, name string) (io.ReadCloser, error) {
	resp, err := d.do(ctx, http.MethodGet, d.objectURL(name), nil, 0, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		drain(resp.Body)
		return nil, statusError("get", resp.StatusCode)
	}
	return resp.Body, nil
}

// Delete removes one file (a missing one is not an error).
func (d *WebDAV) Delete(ctx context.Context, name string) error {
	resp, err := d.do(ctx, http.MethodDelete, d.objectURL(name), nil, 0, nil)
	if err != nil {
		return err
	}
	defer drain(resp.Body)
	if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusNotFound {
		return statusError("delete", resp.StatusCode)
	}
	return nil
}

// List names the files directly in the folder (PROPFIND, depth 1).
func (d *WebDAV) List(ctx context.Context) ([]string, error) {
	resp, err := d.do(ctx, "PROPFIND", d.folderURL(), strings.NewReader(propfindBody), int64(len(propfindBody)),
		map[string]string{"Depth": "1", "Content-Type": "application/xml; charset=utf-8"})
	if err != nil {
		return nil, err
	}
	defer drain(resp.Body)
	if resp.StatusCode != http.StatusMultiStatus {
		return nil, statusError("propfind", resp.StatusCode)
	}
	var ms struct {
		Responses []struct {
			Href     string `xml:"DAV: href"`
			Propstat []struct {
				Prop struct {
					ResourceType struct {
						Collection *struct{} `xml:"DAV: collection"`
					} `xml:"DAV: resourcetype"`
				} `xml:"DAV: prop"`
			} `xml:"DAV: propstat"`
		} `xml:"DAV: response"`
	}
	if err := xml.NewDecoder(io.LimitReader(resp.Body, maxListBody)).Decode(&ms); err != nil {
		return nil, fail(CodeTarget, fmt.Errorf("offsite: propfind: %w", err))
	}
	folder := strings.TrimSuffix(d.folderURL().Path, "/")
	var names []string
	for _, r := range ms.Responses {
		collection := false
		for _, ps := range r.Propstat {
			if ps.Prop.ResourceType.Collection != nil {
				collection = true
			}
		}
		h, err := url.Parse(r.Href)
		if err != nil || collection {
			continue
		}
		p := strings.TrimSuffix(h.Path, "/")
		if p == folder || path.Dir(p) != folder {
			continue
		}
		names = append(names, path.Base(p))
	}
	return names, nil
}

// ErrUsername means a WebDAV username is not one line of printable text.
var ErrUsername = errors.New("offsite: invalid username")
