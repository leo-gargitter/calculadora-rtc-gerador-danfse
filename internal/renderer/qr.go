package renderer

import (
	goimage "image"
	"image/color"

	"danfse-service/internal/qr"

	folioimage "github.com/carlos7ags/folio/image"
)

func gerarImagemQR(codigo string) (*folioimage.Image, error) {
	barcode, err := qr.NewQR(codigo)
	if err != nil {
		return nil, err
	}
	modules := barcode.Modules()
	const (
		quiet = 4
		scale = 8
	)
	ladoModulos := len(modules)
	lado := (ladoModulos + 2*quiet) * scale
	img := goimage.NewRGBA(goimage.Rect(0, 0, lado, lado))
	branco := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	preto := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	for y := 0; y < lado; y++ {
		for x := 0; x < lado; x++ {
			img.SetRGBA(x, y, branco)
		}
	}
	for y, linha := range modules {
		for x, escuro := range linha {
			if !escuro {
				continue
			}
			x0 := (x + quiet) * scale
			y0 := (y + quiet) * scale
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetRGBA(x0+dx, y0+dy, preto)
				}
			}
		}
	}
	return folioimage.NewFromGoImage(img), nil
}
