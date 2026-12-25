// Package thumbs fetches an image from an address that a user has entered, and returns a
// small version of it.
package thumbs

import (
	"bytes"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
)

var cache = map[string][]byte{}

// Handler answers GET /thumb?url=...
func Handler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if small, ok := cache[url]; ok {
		_, _ = w.Write(small)
		return
	}
	resp, err := http.Get(url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	var small bytes.Buffer
	if err := jpeg.Encode(&small, shrink(img, 100), nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	cache[url] = small.Bytes()
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(small.Bytes())
}

// shrink returns a version of img that is width pixels wide.
func shrink(img image.Image, width int) image.Image {
	b := img.Bounds()
	height := b.Dy() * width / b.Dx()
	small := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			small.Set(x, y, img.At(x*b.Dx()/width, y*b.Dy()/height))
		}
	}
	return small
}
