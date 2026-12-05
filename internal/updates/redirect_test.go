package updates

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func request(t *testing.T, url string) *http.Request {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoError(t, err)

	return req
}

// A request over https is not sent on to a server that is not https, which would let anyone
// on the path swap the binary and the checksum it is verified by.
func TestRedirectFromHTTPSToHTTPIsRefused(t *testing.T) {
	via := []*http.Request{request(t, "https://www.lunarfever.com/assets/manifest.json")}

	assert.Error(t, refuseDowngrade(request(t, "http://example.com/manifest.json"), via))
	assert.NoError(t, refuseDowngrade(request(t, "https://example.com/manifest.json"), via))
}

func TestRedirectStopsAfterTenHops(t *testing.T) {
	via := make([]*http.Request, 10)
	for i := range via {
		via[i] = request(t, "https://example.com/")
	}

	assert.Error(t, refuseDowngrade(request(t, "https://example.com/"), via))
}

// A server that was not reached over https to begin with, as a test's is not, may redirect.
func TestRedirectOverPlainHTTPIsFollowed(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("manifest"))
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/manifest.json", http.StatusFound)
	}))
	defer redirector.Close()

	content, err := readFileFromServer(redirector.URL+"/", "manifest.json", time.Second)
	require.NoError(t, err)
	assert.Equal(t, "manifest", string(content))
}
