package offsite

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// S3 is an S3-compatible bucket (AWS, Backblaze B2, MinIO, Hetzner, …):
// four operations signed with Signature Version 4.
type S3 struct {
	Endpoint  *url.URL // https://s3.example.com (ParseHTTPS)
	Region    string
	Bucket    string
	Prefix    string // "" or "folder/sub/" (NormalisePrefix)
	PathStyle bool   // https://endpoint/bucket/key instead of https://bucket.endpoint/key
	AccessKey string
	SecretKey string
	Net       Net
	Now       func() time.Time

	http *http.Client
}

var (
	bucketPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)
	regionPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	prefixPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*$`)
	accessPattern = regexp.MustCompile(`^[\x21-\x7e]{1,256}$`)
)

// Field errors of the S3 and WebDAV settings.
var (
	ErrBucket = errors.New("offsite: invalid bucket name")
	ErrRegion = errors.New("offsite: invalid region")
	ErrPrefix = errors.New("offsite: invalid prefix")
	ErrAccess = errors.New("offsite: invalid access key id or username")
)

// ValidBucket, ValidRegion and ValidAccessKey check the S3 fields.
func ValidBucket(b string) bool { return bucketPattern.MatchString(b) && !strings.Contains(b, "..") }

// ValidRegion checks an S3 region name.
func ValidRegion(r string) bool { return regionPattern.MatchString(r) }

// ValidAccessKey checks an access key id (or WebDAV username).
func ValidAccessKey(k string) bool { return accessPattern.MatchString(k) }

// NormalisePrefix returns the prefix as stored: "" or segments of
// [A-Za-z0-9._-] joined by "/", ending in "/". No "." or ".." segment.
func NormalisePrefix(p string) (string, error) {
	p = strings.Trim(strings.TrimSpace(p), "/")
	if p == "" {
		return "", nil
	}
	if len(p) > 200 || !prefixPattern.MatchString(p) {
		return "", ErrPrefix
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "." || seg == ".." {
			return "", ErrPrefix
		}
	}
	return p + "/", nil
}

func (s *S3) client() *http.Client {
	if s.http == nil {
		s.http = s.Net.client()
	}
	return s.http
}

func (s *S3) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// bucketURL is the URL of the bucket's root ("/" path).
func (s *S3) bucketURL() *url.URL {
	u := *s.Endpoint
	u.RawQuery, u.Fragment = "", ""
	base := strings.TrimSuffix(u.Path, "/")
	if s.PathStyle {
		u.Path = base + "/" + s.Bucket + "/"
	} else {
		u.Host = s.Bucket + "." + u.Host
		u.Path = base + "/"
	}
	u.RawPath = ""
	return &u
}

func (s *S3) objectURL(name string) *url.URL {
	u := s.bucketURL()
	u.Path += s.Prefix + name
	return u
}

const emptySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func (s *S3) do(ctx context.Context, method string, u *url.URL, body io.Reader, size int64, sha string) (*http.Response, error) {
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
	if sha == "" {
		sha = emptySHA256
	}
	signV4(req, sha, s.AccessKey, s.SecretKey, s.Region, s.now())
	resp, err := s.client().Do(req)
	if err != nil {
		return nil, netError(strings.ToLower(method), err)
	}
	return resp, nil
}

// Prepare lists the prefix once: it proves the bucket exists and the
// credentials may list it.
func (s *S3) Prepare(ctx context.Context) error {
	_, err := s.list(ctx, 1)
	return err
}

// Put uploads one object with its SHA-256 as the signed payload hash.
func (s *S3) Put(ctx context.Context, name string, body io.Reader, size int64, sha string) error {
	if size > MaxObject {
		return fail(CodeTooLarge, fmt.Errorf("offsite: %d bytes is over the 5 GiB of one upload", size))
	}
	resp, err := s.do(ctx, http.MethodPut, s.objectURL(name), body, size, sha)
	if err != nil {
		return err
	}
	defer drain(resp.Body)
	if resp.StatusCode/100 != 2 {
		return statusError("put", resp.StatusCode)
	}
	return nil
}

// Get downloads one object.
func (s *S3) Get(ctx context.Context, name string) (io.ReadCloser, error) {
	resp, err := s.do(ctx, http.MethodGet, s.objectURL(name), nil, 0, "")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		drain(resp.Body)
		return nil, statusError("get", resp.StatusCode)
	}
	return resp.Body, nil
}

// Delete removes one object (a missing one is not an error).
func (s *S3) Delete(ctx context.Context, name string) error {
	resp, err := s.do(ctx, http.MethodDelete, s.objectURL(name), nil, 0, "")
	if err != nil {
		return err
	}
	defer drain(resp.Body)
	if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusNotFound {
		return statusError("delete", resp.StatusCode)
	}
	return nil
}

// List names the objects directly under the prefix (ListObjectsV2 with a
// delimiter, every page).
func (s *S3) List(ctx context.Context) ([]string, error) { return s.list(ctx, 0) }

// maxListBody bounds one ListObjectsV2 page (1000 keys of up to 1 KiB).
const maxListBody = 4 << 20

// maxListPages bounds the pages of one listing.
const maxListPages = 100

func (s *S3) list(ctx context.Context, limit int) ([]string, error) {
	var names []string
	token := ""
	for page := 0; page < maxListPages; page++ {
		u := s.bucketURL()
		q := url.Values{"list-type": {"2"}, "delimiter": {"/"}}
		if s.Prefix != "" {
			q.Set("prefix", s.Prefix)
		}
		if limit > 0 {
			q.Set("max-keys", strconv.Itoa(limit))
		}
		if token != "" {
			q.Set("continuation-token", token)
		}
		u.RawQuery = strings.ReplaceAll(q.Encode(), "+", "%20")
		resp, err := s.do(ctx, http.MethodGet, u, nil, 0, "")
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			drain(resp.Body)
			return nil, statusError("list", resp.StatusCode)
		}
		var out struct {
			Contents []struct {
				Key string `xml:"Key"`
			} `xml:"Contents"`
			IsTruncated           bool   `xml:"IsTruncated"`
			NextContinuationToken string `xml:"NextContinuationToken"`
		}
		err = xml.NewDecoder(io.LimitReader(resp.Body, maxListBody)).Decode(&out)
		drain(resp.Body)
		if err != nil {
			return nil, fail(CodeTarget, fmt.Errorf("offsite: list: %w", err))
		}
		for _, c := range out.Contents {
			if n, ok := strings.CutPrefix(c.Key, s.Prefix); ok && n != "" && !strings.Contains(n, "/") {
				names = append(names, n)
			}
		}
		if limit > 0 || !out.IsTruncated || out.NextContinuationToken == "" {
			return names, nil
		}
		token = out.NextContinuationToken
	}
	return nil, fail(CodeTarget, errors.New("offsite: list: too many pages"))
}
