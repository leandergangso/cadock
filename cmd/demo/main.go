package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"log"
	"os"
	"strings"
)

func main() {
	ref_vs_ptr()
}

func ref_vs_ptr() {
	var fn = func() *string {
		s := "my string"
		return &s
	}
	v := fn()
	fmt.Println(fn(), *fn(), &v, *v)
}

func parse_gobl_err() {
	msg := "validation: (doc: (customer: (addresses: (0: (country: must be a valid ISO country code.).).).).)."
	idxS := strings.LastIndex(msg, "(")
	idxE := strings.Index(msg, ")")
	out := msg[idxS+1 : idxE] // country: must be a valid ISO country code.
	strings.Index(out, ": ")
	fmt.Println(out)
}

func image_scaling() {
	format := "png"
	file, err := os.Open("./templates/brand-logo.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		log.Fatal(err)
	}

	bounds := img.Bounds()
	w, h := 250, 250
	x0 := (bounds.Dx() - w) / 2
	y0 := (bounds.Dy() - h) / 2
	cropRect := image.Rect(x0, y0, x0+w, y0+h)

	//dst := image.NewRGBA(image.Rect(0, 0, 200, 200))
	//dst := image.NewRGBA(bounds)
	//draw.CatmullRom.Scale(dst, dst.Rect, img, img.Bounds(), draw.Over, nil)

	dst := img.(interface {
		SubImage(image.Rectangle) image.Image
	}).SubImage(cropRect)

	var buf bytes.Buffer
	switch format {
	case "jpeg", "jpg":
		jpeg.Encode(&buf, dst, nil)
	case "png":
		png.Encode(&buf, dst)
	default:
		return
	}
	if buf.Len() == 0 {
		return
	}

	os.WriteFile("./templates/other.png", buf.Bytes(), 0644)

	// Now buf.Bytes() can be stored in PostgreSQL bytea
	log.Printf("Resized image: %d bytes", buf.Len())
}
