// Package assets embeds the static files: the stylesheet and the bundle
// produced by `templrx generate -o assets/dist`.
package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"sync"
)

//go:embed styles.css dist/templrx.gen.js
var files embed.FS

func FS() fs.FS {
	return files
}

var hashes sync.Map

// URL returns the public URL of an asset with a content hash for cache busting.
func URL(path string) string {
	if h, ok := hashes.Load(path); ok {
		return "/assets/" + path + "?v=" + h.(string)
	}
	b, err := files.ReadFile(path)
	if err != nil {
		return "/assets/" + path
	}
	sum := sha256.Sum256(b)
	h := hex.EncodeToString(sum[:4])
	hashes.Store(path, h)
	return "/assets/" + path + "?v=" + h
}
