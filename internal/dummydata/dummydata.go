//spellchecker:words dummydata
package dummydata

//spellchecker:words bytes embed http strings feedeveryone internal plan
import (
	"bytes"
	"embed"
	"io"
	"net/http"
	"strings"

	"go.tkw01536.de/feedeveryone/internal/plan"
)

//go:embed *.xml en/*.xml
var files embed.FS

type client struct{}

// Client returns a plan.ClientLike backed by the embedded dummy XML files.
func Client() plan.ClientLike {
	return client{}
}

func (client) Do(req *http.Request) (*http.Response, error) {
	// PlanURL ends with /xml/<loc>.xml or /xml/en/<loc>.xml.
	const marker = "/xml/"
	idx := strings.Index(req.URL.Path, marker)
	if idx == -1 {
		return &http.Response{
			StatusCode: http.StatusNotFound,
			Body:       io.NopCloser(bytes.NewReader(nil)),
			Header:     make(http.Header),
		}, nil
	}

	rel := req.URL.Path[idx+len(marker):]
	data, err := files.ReadFile(rel)
	if err != nil {
		return &http.Response{
			StatusCode: http.StatusNotFound,
			Body:       io.NopCloser(bytes.NewReader(nil)),
			Header:     make(http.Header),
		}, nil
	}

	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(bytes.NewReader(data)),
		Header:     http.Header{"Content-Type": []string{"application/xml"}},
	}, nil
}
