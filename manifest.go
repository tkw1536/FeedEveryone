//spellchecker:words feedeveryone
package feedeveryone

//spellchecker:words bytes encoding json http time
import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

type webManifest struct {
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	Description     string         `json:"description"`
	StartURL        string         `json:"start_url"`
	Display         string         `json:"display"`
	BackgroundColor string         `json:"background_color"`
	ThemeColor      string         `json:"theme_color"`
	Icons           []manifestIcon `json:"icons"`
}

type manifestIcon struct {
	Src   string `json:"src"`
	Sizes string `json:"sizes"`
	Type  string `json:"type"`
}

var manifestAsset = buildManifestAsset()

func buildManifestAsset() hashedAsset {
	m := webManifest{
		Name:            "FeedEveryone",
		ShortName:       "FeedEveryone",
		Description:     "Daily lunch menus, prices, nutrition info, and trends across canteens and cafeterias of Friedrich-Alexander-Universität Erlangen-Nürnberg.",
		StartURL:        "/",
		Display:         "standalone",
		BackgroundColor: "#ffffff",
		ThemeColor:      "#04316a",
		Icons: []manifestIcon{
			{Src: logoAsset.url, Sizes: "any", Type: "image/svg+xml"},
			{Src: faviconAsset.url, Sizes: "32x32", Type: "image/png"},
			{Src: appleTouchIconAsset.url, Sizes: "180x180", Type: "image/png"},
		},
	}
	data, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	return newHashedAsset("manifest", "webmanifest", data)
}

func (server *Server) registerManifestRoute() {
	server.mux.HandleFunc("GET "+manifestAsset.url, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
		w.Header().Set("ETag", manifestAsset.etag)
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeContent(w, r, manifestAsset.name, time.Time{}, bytes.NewReader(manifestAsset.data))
	})
}
