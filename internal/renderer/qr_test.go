package renderer

import (
	"bytes"
	"compress/zlib"
	"context"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"danfse-service/internal/domain/presentation"
)

const urlConsultaPublicaR009 = "https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=35503082262626262000113000000000010326110000001035"

func TestRenderer_PDFQRCodeDecodificaParaURLR009(t *testing.T) {
	r, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	doc := presentation.DocumentoDanfse{
		Cabecalho: presentation.DadosCabecalho{
			VersaoDANFSe:    "DANFSe v2.1",
			Municipio:       "São Paulo",
			UF:              "SP",
			AmbienteGerador: "Sistema Nacional da NFS-e",
			TipoAmbiente:    "Homologação",
		},
		Acesso: presentation.DadosAcesso{
			ChaveAcesso: "35503082262626262000113000000000010326110000001035",
			CodigoQR:    urlConsultaPublicaR009,
			NumeroNFSe:  "103",
		},
		Partes: presentation.DadosPartes{
			Emitente: presentation.SecaoParte{Visivel: true, Nome: "PRESTADORA FICTICIA LTDA"},
		},
		Canhoto: presentation.DadosCanhoto{Visivel: true},
	}
	pdf, err := r.Renderizar(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}
	texto, err := decodificaQRDoPDF(pdf)
	if err != nil {
		t.Fatal(err)
	}
	if texto != urlConsultaPublicaR009 {
		t.Fatalf("QR do PDF decodificou para %q, esperado %q", texto, urlConsultaPublicaR009)
	}
}

func decodificaQRDoPDF(pdf []byte) (string, error) {
	imagens, err := extraiImagensQuadradas(pdf)
	if err != nil {
		return "", err
	}
	var ultimoErro error
	for _, img := range imagens {
		texto, err := decodificaQRBitmap(img)
		if err == nil && texto != "" {
			return texto, nil
		}
		ultimoErro = err
	}
	if ultimoErro != nil {
		return "", ultimoErro
	}
	return "", fmt.Errorf("nenhuma imagem QR quadrada encontrada no PDF")
}

type imagemRGB struct {
	width, height int
	pixels        []byte
}

func extraiImagensQuadradas(pdf []byte) ([]imagemRGB, error) {
	var imagens []imagemRGB
	reSubtype := regexp.MustCompile(`/Subtype\s*/Image`)
	reWidth := regexp.MustCompile(`/Width\s+(\d+)`)
	reHeight := regexp.MustCompile(`/Height\s+(\d+)`)
	reLength := regexp.MustCompile(`/Length\s+(\d+)`)
	reColor := regexp.MustCompile(`/ColorSpace\s*/(\w+)`)
	pos := 0
	for {
		loc := reSubtype.FindIndex(pdf[pos:])
		if loc == nil {
			break
		}
		pos += loc[0]
		dictStart := bytes.LastIndex(pdf[:pos], []byte("<<"))
		if dictStart < 0 {
			pos += 1
			continue
		}
		streamMarker := bytes.Index(pdf[pos:], []byte("stream\n"))
		if streamMarker < 0 {
			break
		}
		streamMarker += pos
		dict := string(pdf[dictStart:streamMarker])
		w := extraiInteiro(reWidth, dict)
		h := extraiInteiro(reHeight, dict)
		n := extraiInteiro(reLength, dict)
		dataStart := streamMarker + len("stream\n")
		if w <= 0 || h <= 0 || n <= 0 || dataStart+n > len(pdf) {
			pos = dataStart
			continue
		}
		raw := pdf[dataStart : dataStart+n]
		pos = dataStart + n
		if w != h {
			continue
		}
		if !strings.Contains(dict, "/FlateDecode") {
			return nil, fmt.Errorf("imagem QR com filtro não suportado: %s", dict)
		}
		zr, err := zlib.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		pixels, err := io.ReadAll(zr)
		zr.Close()
		if err != nil {
			return nil, err
		}
		cs := reColor.FindStringSubmatch(dict)
		if len(cs) < 2 || cs[1] != "DeviceRGB" {
			return nil, fmt.Errorf("espaço de cor não suportado na imagem QR: %s", dict)
		}
		if len(pixels) != w*h*3 {
			return nil, fmt.Errorf("tamanho de pixels inesperado: %d != %d", len(pixels), w*h*3)
		}
		imagens = append(imagens, imagemRGB{width: w, height: h, pixels: pixels})
	}
	return imagens, nil
}

func extraiInteiro(re *regexp.Regexp, dict string) int {
	m := re.FindStringSubmatch(dict)
	if len(m) < 2 {
		return 0
	}
	v, _ := strconv.Atoi(m[1])
	return v
}

func decodificaQRBitmap(img imagemRGB) (string, error) {
	w, h := img.width, img.height
	preto := func(x, y int) bool {
		i := (y*w + x) * 3
		return img.pixels[i] < 128 && img.pixels[i+1] < 128 && img.pixels[i+2] < 128
	}
	x0, y0 := -1, -1
	for y := 0; y < h && y0 < 0; y++ {
		for x := 0; x < w; x++ {
			if preto(x, y) {
				x0, y0 = x, y
				break
			}
		}
	}
	if x0 < 0 {
		return "", fmt.Errorf("imagem sem módulos escuros")
	}
	run := 0
	for x := x0; x < w && preto(x, y0); x++ {
		run++
	}
	if run < 7 || run%7 != 0 {
		return "", fmt.Errorf("corrida do localizador inválida: %d", run)
	}
	scale := run / 7
	if x0%scale != 0 || y0%scale != 0 {
		return "", fmt.Errorf("margem silenciosa não alinhada ao módulo: x0=%d y0=%d scale=%d", x0, y0, scale)
	}
	quiet := x0 / scale
	if quiet != y0/scale || w != h || w%scale != 0 {
		return "", fmt.Errorf("geometria QR inválida: x0=%d y0=%d scale=%d w=%d", x0, y0, scale, w)
	}
	size := w/scale - 2*quiet
	if size < 21 || (size-17)%4 != 0 {
		return "", fmt.Errorf("dimensão de módulos inválida: %d", size)
	}
	modulos := make([][]bool, size)
	for r := 0; r < size; r++ {
		modulos[r] = make([]bool, size)
		for c := 0; c < size; c++ {
			px := (c+quiet)*scale + scale/2
			py := (r+quiet)*scale + scale/2
			modulos[r][c] = preto(px, py)
		}
	}
	return decodificaMatrizQR(modulos)
}

// --- Decodificador QR mínimo para o teste de integração do PDF ---

type leitorBitsQR struct {
	bytes []byte
	pos   int
}

func (l *leitorBitsQR) ler(n int) (int, error) {
	if n < 0 || l.pos+n > len(l.bytes)*8 {
		return 0, fmt.Errorf("fim dos bits ao ler %d bits", n)
	}
	v := 0
	for range n {
		b := l.bytes[l.pos/8]
		v = (v << 1) | int((b>>(7-uint(l.pos%8)))&1)
		l.pos++
	}
	return v, nil
}

func bchFormato(levelIdx, mask int) uint16 {
	eccBits := [...]int{1, 0, 3, 2}[levelIdx]
	data := (eccBits << 3) | mask
	code := data << 10
	for i := 14; i >= 10; i-- {
		if (code>>uint(i))&1 != 0 {
			code ^= 0x537 << uint(i-10)
		}
	}
	return uint16((data<<10)|(code&0x3FF)) ^ 0x5412
}

func leFormatoQR(modulos [][]bool, size int) (int, int, error) {
	posicoes := [][2]int{
		{0, 8}, {1, 8}, {2, 8}, {3, 8}, {4, 8}, {5, 8}, {7, 8}, {8, 8},
		{8, 7}, {8, 5}, {8, 4}, {8, 3}, {8, 2}, {8, 1}, {8, 0},
	}
	var copia1, copia2 uint16
	for i, p := range posicoes {
		if modulos[p[0]][p[1]] {
			copia1 |= 1 << uint(i)
		}
	}
	for i := 0; i < 7; i++ {
		if modulos[size-1-i][8] {
			copia2 |= 1 << uint(14-i)
		}
	}
	for i := 0; i < 8; i++ {
		if modulos[8][size-8+i] {
			copia2 |= 1 << uint(7-i)
		}
	}
	for _, info := range []uint16{copia1, copia2} {
		for level := 0; level < 4; level++ {
			for mask := 0; mask < 8; mask++ {
				if bchFormato(level, mask) == info {
					return level, mask, nil
				}
			}
		}
	}
	return 0, 0, fmt.Errorf("formato QR inválido")
}

func alinhamentosQR(version int) []int {
	if version < 2 {
		return nil
	}
	num := version/7 + 2
	step := 26
	if version != 32 {
		step = ((version*4 + num*2 + 1) / (num*2 - 2)) * 2
	}
	size := 17 + 4*version
	out := make([]int, num)
	out[0] = 6
	pos := size - 7
	for i := num - 1; i >= 1; i-- {
		out[i] = pos
		pos -= step
	}
	return out
}

func mascaraQR(mask, row, col int) bool {
	switch mask {
	case 0:
		return (row+col)%2 == 0
	case 1:
		return row%2 == 0
	case 2:
		return col%3 == 0
	case 3:
		return (row+col)%3 == 0
	case 4:
		return (row/2+col/3)%2 == 0
	case 5:
		return (row*col)%2+(row*col)%3 == 0
	case 6:
		return ((row*col)%2+(row*col)%3)%2 == 0
	case 7:
		return ((row*col)%3+(row+col)%2)%2 == 0
	}
	return false
}

type blocoQR struct {
	group1Blocks, group1DataCW int
	group2Blocks, group2DataCW int
}

// Estrutura de blocos das versões 1-10 em ordem L, M, Q, H (QR Code spec).
var blocosQR = [11][4]blocoQR{
	{},
	{{1, 19, 0, 0}, {1, 16, 0, 0}, {1, 13, 0, 0}, {1, 9, 0, 0}},
	{{1, 34, 0, 0}, {1, 28, 0, 0}, {1, 22, 0, 0}, {1, 16, 0, 0}},
	{{1, 55, 0, 0}, {1, 44, 0, 0}, {2, 17, 0, 0}, {2, 13, 0, 0}},
	{{1, 80, 0, 0}, {2, 32, 0, 0}, {2, 24, 0, 0}, {4, 9, 0, 0}},
	{{1, 108, 0, 0}, {2, 43, 0, 0}, {2, 15, 2, 16}, {2, 11, 2, 12}},
	{{2, 68, 0, 0}, {4, 27, 0, 0}, {4, 19, 0, 0}, {4, 15, 0, 0}},
	{{2, 78, 0, 0}, {4, 31, 0, 0}, {2, 14, 4, 15}, {4, 13, 1, 14}},
	{{2, 97, 0, 0}, {2, 38, 2, 39}, {4, 18, 2, 19}, {4, 14, 2, 15}},
	{{2, 116, 0, 0}, {3, 36, 2, 37}, {4, 16, 4, 17}, {4, 12, 4, 13}},
	{{2, 68, 2, 69}, {4, 43, 1, 44}, {6, 19, 2, 20}, {6, 15, 2, 16}},
}

func decodificaMatrizQR(modulos [][]bool) (string, error) {
	size := len(modulos)
	if size < 21 || (size-17)%4 != 0 {
		return "", fmt.Errorf("dimensão QR inválida: %d", size)
	}
	version := (size - 17) / 4
	level, mask, err := leFormatoQR(modulos, size)
	if err != nil {
		return "", err
	}
	if version > 10 {
		return "", fmt.Errorf("versão %d não suportada pelo decoder de teste do PDF", version)
	}
	reserved := make([][]bool, size)
	for i := range reserved {
		reserved[i] = make([]bool, size)
	}
	marca := func(r0, r1, c0, c1 int) {
		for r := r0; r <= r1; r++ {
			for c := c0; c <= c1; c++ {
				if r >= 0 && r < size && c >= 0 && c < size {
					reserved[r][c] = true
				}
			}
		}
	}
	marca(0, 8, 0, 8)
	marca(0, 8, size-8, size-1)
	marca(size-8, size-1, 0, 8)
	alinh := alinhamentosQR(version)
	for _, r := range alinh {
		for _, c := range alinh {
			if !reserved[r][c] {
				marca(r-2, r+2, c-2, c+2)
			}
		}
	}
	for i := 8; i < size-8; i++ {
		reserved[6][i] = true
		reserved[i][6] = true
	}
	if version >= 7 {
		for i := 0; i < 6; i++ {
			for j := 0; j < 3; j++ {
				reserved[size-11+j][i] = true
				reserved[i][size-11+j] = true
			}
		}
	}

	var bits []bool
	upward := true
	for col := size - 1; col >= 0; col -= 2 {
		if col == 6 {
			col--
		}
		if col < 0 {
			break
		}
		for i := 0; i < size; i++ {
			row := i
			if upward {
				row = size - 1 - i
			}
			for c := col; c >= max(col-1, 0); c-- {
				if reserved[row][c] {
					continue
				}
				bit := modulos[row][c]
				if mascaraQR(mask, row, c) {
					bit = !bit
				}
				bits = append(bits, bit)
			}
		}
		upward = !upward
	}
	codewords := make([]byte, len(bits)/8)
	for i := range codewords {
		var v byte
		for j := 0; j < 8; j++ {
			if bits[i*8+j] {
				v |= 1 << uint(7-j)
			}
		}
		codewords[i] = v
	}

	bi := blocosQR[version][level]
	totalBlocks := bi.group1Blocks + bi.group2Blocks
	blockSize := func(i int) int {
		if i < bi.group1Blocks {
			return bi.group1DataCW
		}
		return bi.group2DataCW
	}
	totalData := bi.group1Blocks*bi.group1DataCW + bi.group2Blocks*bi.group2DataCW
	if len(codewords) < totalData {
		return "", fmt.Errorf("codewords insuficientes: %d < %d", len(codewords), totalData)
	}
	maxData := bi.group1DataCW
	if bi.group2Blocks > 0 && bi.group2DataCW > maxData {
		maxData = bi.group2DataCW
	}
	blocos := make([][]byte, totalBlocks)
	idx := 0
	for j := 0; j < maxData; j++ {
		for i := 0; i < totalBlocks; i++ {
			if j < blockSize(i) {
				blocos[i] = append(blocos[i], codewords[idx])
				idx++
			}
		}
	}
	var data []byte
	for _, b := range blocos {
		data = append(data, b...)
	}

	leitor := &leitorBitsQR{bytes: data}
	mode, err := leitor.ler(4)
	if err != nil {
		return "", err
	}
	if mode != 4 {
		return "", fmt.Errorf("modo QR inesperado no PDF: %d", mode)
	}
	countBits := 8
	if version >= 10 {
		countBits = 16
	}
	count, err := leitor.ler(countBits)
	if err != nil {
		return "", err
	}
	out := make([]byte, count)
	for i := range out {
		v, err := leitor.ler(8)
		if err != nil {
			return "", err
		}
		out[i] = byte(v)
	}
	return string(out), nil
}
