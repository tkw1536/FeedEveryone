//spellchecker:words feedeveryone
package feedeveryone

//spellchecker:words bytes crypto embed encoding http time
import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"net/http"
	"time"
)

//go:embed images/logo/logo.svg
var logoSVG []byte

//go:embed images/logo/favicon-32.png
var faviconPNG []byte

//go:embed images/logo/apple-touch-icon.png
var appleTouchIconPNG []byte

type hashedAsset struct {
	name string
	data []byte
	etag string
	url  string
}

func newHashedAsset(prefix, ext string, data []byte) hashedAsset {
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:6])
	return hashedAsset{
		name: prefix + "." + ext,
		data: data,
		etag: `"` + hash + `"`,
		url:  "/" + prefix + "-" + hash + "." + ext,
	}
}

var (
	logoAsset           = newHashedAsset("logo", "svg", logoSVG)
	faviconAsset        = newHashedAsset("favicon-32", "png", faviconPNG)
	appleTouchIconAsset = newHashedAsset("apple-touch-icon", "png", appleTouchIconPNG)
)

func (server *Server) registerLogoRoute() {
	for _, asset := range []hashedAsset{logoAsset, faviconAsset, appleTouchIconAsset} {
		server.mux.HandleFunc("GET "+asset.url, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("ETag", asset.etag)
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			http.ServeContent(w, r, asset.name, time.Time{}, bytes.NewReader(asset.data))
		})
	}
}
