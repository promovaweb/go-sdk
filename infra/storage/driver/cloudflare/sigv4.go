package cloudflare

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	sigV4Algorithm    = "AWS4-HMAC-SHA256"
	sigV4Region       = "auto"
	sigV4Service      = "s3"
	sigV4Terminator   = "aws4_request"
	emptyPayloadHash  = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	unsignedPayload   = "UNSIGNED-PAYLOAD"
	maxPresignTTL     = 7 * 24 * time.Hour
	amzDateFormat     = "20060102T150405Z"
	amzDateStampFmt   = "20060102"
)

func signRequest(req *http.Request, payloadHash string, now time.Time, accessKeyID, secretAccessKey string) {
	if payloadHash == "" {
		payloadHash = emptyPayloadHash
	}

	utcNow := now.UTC()
	amzDate := utcNow.Format(amzDateFormat)
	dateStamp := utcNow.Format(amzDateStampFmt)

	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	host := req.Host
	if host == "" {
		host = req.URL.Host
	}

	canonicalURI := canonicalizeURI(req.URL.Path)
	canonicalQuery := canonicalizeQuery(req.URL.Query())
	canonicalHeaders, signedHeaders := canonicalizeHeaders(host, req.Header)

	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI,
		canonicalQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	credentialScope := fmt.Sprintf("%s/%s/%s/%s", dateStamp, sigV4Region, sigV4Service, sigV4Terminator)
	stringToSign := strings.Join([]string{
		sigV4Algorithm,
		amzDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signingKey := deriveSigningKey(secretAccessKey, dateStamp, sigV4Region, sigV4Service)
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))

	authHeader := fmt.Sprintf(
		"%s Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		sigV4Algorithm,
		accessKeyID,
		credentialScope,
		signedHeaders,
		signature,
	)
	req.Header.Set("Authorization", authHeader)
}

func presignURL(method, rawURL string, now time.Time, ttl time.Duration, accessKeyID, secretAccessKey string) (string, error) {
	if ttl <= 0 || ttl > maxPresignTTL {
		return "", ErrInvalidTTL
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	utcNow := now.UTC()
	amzDate := utcNow.Format(amzDateFormat)
	dateStamp := utcNow.Format(amzDateStampFmt)
	credentialScope := fmt.Sprintf("%s/%s/%s/%s", dateStamp, sigV4Region, sigV4Service, sigV4Terminator)

	expiresSeconds := int64(ttl / time.Second)
	if expiresSeconds <= 0 {
		expiresSeconds = 1
	}

	q := u.Query()
	q.Set("X-Amz-Algorithm", sigV4Algorithm)
	q.Set("X-Amz-Credential", accessKeyID+"/"+credentialScope)
	q.Set("X-Amz-Date", amzDate)
	q.Set("X-Amz-Expires", strconv.FormatInt(expiresSeconds, 10))
	q.Set("X-Amz-SignedHeaders", "host")

	canonicalURI := canonicalizeURI(u.Path)
	canonicalQuery := canonicalizeQuery(q)
	canonicalHeaders := "host:" + u.Host + "\n"
	signedHeaders := "host"

	canonicalRequest := strings.Join([]string{
		method,
		canonicalURI,
		canonicalQuery,
		canonicalHeaders,
		signedHeaders,
		unsignedPayload,
	}, "\n")

	stringToSign := strings.Join([]string{
		sigV4Algorithm,
		amzDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signingKey := deriveSigningKey(secretAccessKey, dateStamp, sigV4Region, sigV4Service)
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))

	u.RawQuery = canonicalQuery + "&X-Amz-Signature=" + signature
	return u.String(), nil
}

func deriveSigningKey(secret, dateStamp, region, service string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secret), []byte(dateStamp))
	kRegion := hmacSHA256(kDate, []byte(region))
	kService := hmacSHA256(kRegion, []byte(service))
	return hmacSHA256(kService, []byte(sigV4Terminator))
}

func hmacSHA256(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func canonicalizeURI(path string) string {
	if path == "" {
		return "/"
	}
	segments := strings.Split(path, "/")
	for i, seg := range segments {
		segments[i] = awsURIEncode(seg)
	}
	res := strings.Join(segments, "/")
	if !strings.HasPrefix(res, "/") {
		return "/" + res
	}
	return res
}

func canonicalizeQuery(values url.Values) string {
	if len(values) == 0 {
		return ""
	}
	type pair struct {
		k string
		v string
	}
	pairs := make([]pair, 0, len(values))
	for k, vals := range values {
		ek := awsURIEncode(k)
		if len(vals) == 0 {
			pairs = append(pairs, pair{k: ek, v: ""})
			continue
		}
		for _, v := range vals {
			pairs = append(pairs, pair{k: ek, v: awsURIEncode(v)})
		}
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		if c := cmp.Compare(a.k, b.k); c != 0 {
			return c
		}
		return cmp.Compare(a.v, b.v)
	})

	var b strings.Builder
	for i, p := range pairs {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(p.k)
		b.WriteByte('=')
		b.WriteString(p.v)
	}
	return b.String()
}

func canonicalizeHeaders(host string, headers http.Header) (string, string) {
	normalized := make(map[string][]string, len(headers)+1)
	normalized["host"] = []string{strings.TrimSpace(host)}

	for k, vals := range headers {
		lk := strings.ToLower(k)
		if lk == "authorization" || lk == "user-agent" || lk == "content-length" {
			continue
		}
		cleaned := make([]string, 0, len(vals))
		for _, v := range vals {
			cleaned = append(cleaned, collapseSpaces(v))
		}
		normalized[lk] = append(normalized[lk], cleaned...)
	}

	keys := make([]string, 0, len(normalized))
	for k := range normalized {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var canon strings.Builder
	for _, k := range keys {
		canon.WriteString(k)
		canon.WriteByte(':')
		canon.WriteString(strings.Join(normalized[k], ","))
		canon.WriteByte('\n')
	}

	return canon.String(), strings.Join(keys, ";")
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
}

// awsURIEncode percent-encodes s according to RFC 3986 unreserved characters
// as required by AWS Signature Version 4.
func awsURIEncode(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
