package qr

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const urlR009 = "https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=35503082262626262000113000000000010326110000001035"

func matrixToStrings(b *Barcode) []string {
	linhas := make([]string, len(b.Modules()))
	for i, linha := range b.Modules() {
		var sb strings.Builder
		for _, escuro := range linha {
			if escuro {
				sb.WriteByte('#')
			} else {
				sb.WriteByte('.')
			}
		}
		linhas[i] = sb.String()
	}
	return linhas
}

func barcodeFromStrings(t *testing.T, linhas []string) *Barcode {
	t.Helper()
	size := len(linhas)
	modules := make([][]bool, size)
	for i, linha := range linhas {
		if len(linha) != size {
			t.Fatalf("linha %d com tamanho %d, esperado %d", i, len(linha), size)
		}
		modules[i] = make([]bool, size)
		for j, c := range linha {
			switch c {
			case '#':
				modules[i][j] = true
			case '.':
				modules[i][j] = false
			default:
				t.Fatalf("caractere inválido %q na linha %d coluna %d", c, i, j)
			}
		}
	}
	return &Barcode{modules: modules, width: size, height: size}
}

func TestNewQRGoldenPayloadConhecido(t *testing.T) {
	barcode, err := NewQR(urlR009)
	if err != nil {
		t.Fatal(err)
	}
	esperadoBytes, err := os.ReadFile(filepath.Join("testdata", "golden_qr_url_r009.txt"))
	if err != nil {
		t.Fatal(err)
	}
	esperado := strings.Split(strings.TrimRight(string(esperadoBytes), "\n"), "\n")
	obtido := matrixToStrings(barcode)
	if len(obtido) != len(esperado) {
		t.Fatalf("dimensão da matriz = %d, golden = %d", len(obtido), len(esperado))
	}
	for i := range esperado {
		if obtido[i] != esperado[i] {
			t.Fatalf("matriz diverge do golden na linha %d:\nobtido:  %s\nesperado:%s", i, obtido[i], esperado[i])
		}
	}
}

func TestDecodificaGoldenR009(t *testing.T) {
	esperadoBytes, err := os.ReadFile(filepath.Join("testdata", "golden_qr_url_r009.txt"))
	if err != nil {
		t.Fatal(err)
	}
	linhas := strings.Split(strings.TrimRight(string(esperadoBytes), "\n"), "\n")
	barcode := barcodeFromStrings(t, linhas)
	texto, err := decodeBarcode(barcode)
	if err != nil {
		t.Fatal(err)
	}
	if texto != urlR009 {
		t.Fatalf("payload decodificado = %q, esperado %q", texto, urlR009)
	}
}

func TestNewQRWithECCTodosOsNiveis(t *testing.T) {
	payloads := []string{
		"1234567890123456789012345678901234567890",
		"HELLO WORLD 123 ABC",
		urlR009,
		"Olá, NFS-e! Ação ção — UTF-8 em modo byte",
		"x",
	}
	for _, level := range []ECCLevel{ECCLevelL, ECCLevelM, ECCLevelQ, ECCLevelH} {
		for i, payload := range payloads {
			barcode, err := NewQRWithECC(payload, level)
			if err != nil {
				t.Fatalf("nível %d payload %d: %v", level, i, err)
			}
			if barcode.Width() != barcode.Height() || barcode.Width() != len(barcode.Modules()) {
				t.Fatalf("matriz não quadrada: %dx%d", barcode.Width(), barcode.Height())
			}
			if (barcode.Width()-17)%4 != 0 {
				t.Fatalf("dimensão %d não corresponde a versão QR", barcode.Width())
			}
			texto, err := decodeBarcode(barcode)
			if err != nil {
				t.Fatalf("nível %d payload %q: %v", level, payload, err)
			}
			if texto != payload {
				t.Fatalf("nível %d payload %q decodificou %q", level, payload, texto)
			}
		}
	}
}

func TestNewQRPayloadVazioEInvalido(t *testing.T) {
	if _, err := NewQR(""); err == nil {
		t.Fatal("esperado erro para payload vazio")
	}
	if _, err := NewQRWithECC("abc", ECCLevel(-1)); err == nil {
		t.Fatal("esperado erro para nível ECC negativo")
	}
	if _, err := NewQRWithECC("abc", ECCLevelH+1); err == nil {
		t.Fatal("esperado erro para nível ECC acima de H")
	}
}

func TestNewQRPayloadsLongos(t *testing.T) {
	casos := []struct {
		nome  string
		data  string
		level ECCLevel
	}{
		{"numerico_longo", strings.Repeat("1234567890", 300), ECCLevelL},
		{"alfanumerico_longo", strings.Repeat("NFS-E 2026 ", 150), ECCLevelM},
		{"byte_longo", strings.Repeat("a", 1000), ECCLevelL},
		{"byte_muito_longo", strings.Repeat("Z", 2500), ECCLevelL},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			barcode, err := NewQRWithECC(tc.data, tc.level)
			if err != nil {
				t.Fatal(err)
			}
			if barcode.Width() < 21 || barcode.Width() > 177 {
				t.Fatalf("dimensão fora do intervalo QR: %d", barcode.Width())
			}
			texto, err := decodeBarcode(barcode)
			if err != nil {
				t.Fatal(err)
			}
			if texto != tc.data {
				t.Fatalf("roundtrip longo falhou: decodificado %d bytes, esperado %d", len(texto), len(tc.data))
			}
		})
	}

	if _, err := NewQRWithECC(strings.Repeat("a", 3000), ECCLevelL); err == nil {
		t.Fatal("esperado erro para payload maior que a capacidade da versão 40-L")
	}
	if _, err := NewQRWithECC(strings.Repeat("1", 7090), ECCLevelL); err == nil {
		t.Fatal("esperado erro para payload numérico maior que a capacidade da versão 40-L")
	}
}

func TestDeteccaoDeModoECapacidade(t *testing.T) {
	casosModo := []struct {
		data string
		want qrMode
	}{
		{"0123456789", qrModeNumeric},
		{"HELLO WORLD $%*+-./:", qrModeAlphanumeric},
		{"hello", qrModeByte},
		{"", qrModeNumeric},
	}
	for _, tc := range casosModo {
		if got := detectMode(tc.data); got != tc.want {
			t.Errorf("detectMode(%q) = %d, esperado %d", tc.data, got, tc.want)
		}
	}
	if !isASCII("abc") || isASCII("ação") {
		t.Fatal("isASCII incorreto")
	}
	if !isNumeric("123") || isNumeric("12a") {
		t.Fatal("isNumeric incorreto")
	}
	if !isAlphanumeric("ABC 123:") || isAlphanumeric("abc") {
		t.Fatal("isAlphanumeric incorreto")
	}
	if charCountBits(qrModeNumeric, 9) != 10 || charCountBits(qrModeNumeric, 10) != 12 || charCountBits(qrModeNumeric, 27) != 14 {
		t.Fatal("charCountBits numérico incorreto")
	}
	if charCountBits(qrModeAlphanumeric, 9) != 9 || charCountBits(qrModeAlphanumeric, 26) != 11 || charCountBits(qrModeAlphanumeric, 27) != 13 {
		t.Fatal("charCountBits alfanumérico incorreto")
	}
	if charCountBits(qrModeByte, 9) != 8 || charCountBits(qrModeByte, 10) != 16 {
		t.Fatal("charCountBits byte incorreto")
	}
	if got := dataCapacity(1, ECCLevelM, qrModeByte, false); got != 14 {
		t.Fatalf("capacidade v1-M byte = %d, esperado 14", got)
	}
	if got := dataCapacity(1, ECCLevelM, qrModeByte, true); got >= 14 {
		t.Fatalf("capacidade com ECI deveria ser menor que %d, obtido %d", 14, got)
	}
}

// --- Decodificador QR independente usado apenas nos testes ---

type leitorBits struct {
	bytes []byte
	pos   int
}

func (l *leitorBits) ler(n int) (int, error) {
	if n < 0 || l.pos+n > len(l.bytes)*8 {
		return 0, fmt.Errorf("fim dos bits ao ler %d bits", n)
	}
	v := 0
	for range n {
		b := l.bytes[l.pos/8]
		bit := (b >> (7 - uint(l.pos%8))) & 1
		v = (v << 1) | int(bit)
		l.pos++
	}
	return v, nil
}

func bchFormatInfo(levelIdx, mask int) uint16 {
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

func decodificaFormato(info uint16) (int, int, bool) {
	for level := 0; level < 4; level++ {
		for mask := 0; mask < 8; mask++ {
			if bchFormatInfo(level, mask) == info {
				return level, mask, true
			}
		}
	}
	return 0, 0, false
}

func leFormato(modulos [][]bool, size int) (int, int, error) {
	posicoes := [][2]int{
		{0, 8}, {1, 8}, {2, 8}, {3, 8}, {4, 8}, {5, 8}, {7, 8}, {8, 8},
		{8, 7}, {8, 5}, {8, 4}, {8, 3}, {8, 2}, {8, 1}, {8, 0},
	}
	var copia1 uint16
	for i, p := range posicoes {
		if modulos[p[0]][p[1]] {
			copia1 |= 1 << uint(i)
		}
	}
	var copia2 uint16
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
		if level, mask, ok := decodificaFormato(info); ok {
			return level, mask, nil
		}
	}
	return 0, 0, fmt.Errorf("formato QR inválido: cópia1=%#04x cópia2=%#04x", copia1, copia2)
}

func mapaReservado(size, version int) [][]bool {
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
	for _, r := range alignmentPositions(version) {
		for _, c := range alignmentPositions(version) {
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
	return reserved
}

func leBitsDeDados(modulos, reserved [][]bool, size, mask int) []bool {
	var bits []bool
	upward := true
	for col := size - 1; col >= 0; col -= 2 {
		if col == 6 {
			col--
		}
		if col < 0 {
			break
		}
		rows := make([]int, size)
		for i := range size {
			if upward {
				rows[i] = size - 1 - i
			} else {
				rows[i] = i
			}
		}
		for _, row := range rows {
			for c := col; c >= max(col-1, 0); c-- {
				if reserved[row][c] {
					continue
				}
				bit := modulos[row][c]
				if qrMaskFunc(mask, row, c) {
					bit = !bit
				}
				bits = append(bits, bit)
			}
		}
		upward = !upward
	}
	return bits
}

func decodeBarcode(b *Barcode) (string, error) {
	if b == nil {
		return "", fmt.Errorf("barcode nulo")
	}
	size := b.Width()
	if size != b.Height() || size != len(b.Modules()) {
		return "", fmt.Errorf("matriz não quadrada")
	}
	if size < 21 || (size-17)%4 != 0 {
		return "", fmt.Errorf("dimensão QR inválida: %d", size)
	}
	version := (size - 17) / 4
	if version < 1 || version > 40 {
		return "", fmt.Errorf("versão QR inválida: %d", version)
	}
	modulos := b.Modules()
	level, mask, err := leFormato(modulos, size)
	if err != nil {
		return "", err
	}
	reserved := mapaReservado(size, version)
	bits := leBitsDeDados(modulos, reserved, size, mask)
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

	bi := qrBlockTable[version][level]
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
	interleaved := codewords[:totalData]
	blocos := make([][]byte, totalBlocks)
	idx := 0
	maxData := bi.group1DataCW
	if bi.group2Blocks > 0 && bi.group2DataCW > maxData {
		maxData = bi.group2DataCW
	}
	for j := 0; j < maxData; j++ {
		for i := 0; i < totalBlocks; i++ {
			if j < blockSize(i) {
				blocos[i] = append(blocos[i], interleaved[idx])
				idx++
			}
		}
	}
	var data []byte
	for _, bloco := range blocos {
		data = append(data, bloco...)
	}
	return interpretaPayload(data, version)
}

func interpretaPayload(data []byte, version int) (string, error) {
	leitor := &leitorBits{bytes: data}
	var sb strings.Builder
	alfanum := make(map[int]byte, len(alphanumericValues))
	for c, v := range alphanumericValues {
		alfanum[v] = c
	}
	for {
		mode, err := leitor.ler(4)
		if err != nil {
			return "", err
		}
		switch mode {
		case 0:
			return sb.String(), nil
		case 7:
			b1, err := leitor.ler(8)
			if err != nil {
				return "", err
			}
			if b1&0x80 == 0 {
				continue
			}
			if b1&0xC0 == 0x80 {
				if _, err := leitor.ler(8); err != nil {
					return "", err
				}
				continue
			}
			if b1&0xE0 == 0xC0 {
				if _, err := leitor.ler(16); err != nil {
					return "", err
				}
				continue
			}
			return "", fmt.Errorf("ECI inválido: %#x", b1)
		case 1:
			count, err := leitor.ler(charCountBits(qrModeNumeric, version))
			if err != nil {
				return "", err
			}
			for restantes := count; restantes > 0; {
				n := min(restantes, 3)
				bitsN := 4
				if n == 2 {
					bitsN = 7
				} else if n == 3 {
					bitsN = 10
				}
				val, err := leitor.ler(bitsN)
				if err != nil {
					return "", err
				}
				sb.WriteString(fmt.Sprintf("%0*d", n, val))
				restantes -= n
			}
		case 2:
			count, err := leitor.ler(charCountBits(qrModeAlphanumeric, version))
			if err != nil {
				return "", err
			}
			for i := 0; i < count; i += 2 {
				if i+1 < count {
					val, err := leitor.ler(11)
					if err != nil {
						return "", err
					}
					c1, ok1 := alfanum[val/45]
					c2, ok2 := alfanum[val%45]
					if !ok1 || !ok2 {
						return "", fmt.Errorf("par alfanumérico inválido: %d", val)
					}
					sb.WriteByte(c1)
					sb.WriteByte(c2)
				} else {
					val, err := leitor.ler(6)
					if err != nil {
						return "", err
					}
					c, ok := alfanum[val]
					if !ok {
						return "", fmt.Errorf("caractere alfanumérico inválido: %d", val)
					}
					sb.WriteByte(c)
				}
			}
		case 4:
			count, err := leitor.ler(charCountBits(qrModeByte, version))
			if err != nil {
				return "", err
			}
			for range count {
				v, err := leitor.ler(8)
				if err != nil {
					return "", err
				}
				sb.WriteByte(byte(v))
			}
		default:
			return "", fmt.Errorf("modo QR não suportado no decoder de teste: %d", mode)
		}
	}
}

func TestPenaltyRules(t *testing.T) {
	size := 21
	modulos := make([][]bool, size)
	for i := range modulos {
		modulos[i] = make([]bool, size)
	}
	if p := penaltyRule1(modulos, size); p == 0 {
		t.Fatal("penaltyRule1 deveria penalizar sequências claras longas")
	}
	if p := penaltyRule4(modulos, size); p != 200 {
		t.Fatalf("penaltyRule4 em matriz clara = %d, esperado 200", p)
	}
	for i := range size {
		modulos[10][i] = true
		modulos[i][10] = true
	}
	if p := penaltyRule1(modulos, size); p == 0 {
		t.Fatal("penaltyRule1 deveria detectar sequência longa")
	}
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			modulos[r][c] = true
		}
	}
	if p := penaltyRule2(modulos, size); p == 0 {
		t.Fatal("penaltyRule2 deveria detectar blocos 2x2")
	}
	modulos = make([][]bool, size)
	for r := range modulos {
		modulos[r] = make([]bool, size)
	}
	padrao := []bool{true, false, true, true, true, false, true, false, false, false, false}
	copy(modulos[0], padrao)
	if p := penaltyRule3(modulos, size); p != 40 {
		t.Fatalf("penaltyRule3 = %d, esperado 40", p)
	}
	for i := range size {
		for j := range size {
			modulos[i][j] = (i+j)%2 == 0
		}
	}
	if p := penaltyRule4(modulos, size); p != 0 {
		t.Fatalf("penaltyRule4 em tabuleiro equilibrado = %d", p)
	}
}

func TestPlaceFinderAlignmentEFormatos(t *testing.T) {
	size := 21
	modulos := make([][]bool, size)
	reserved := make([][]bool, size)
	for i := range size {
		modulos[i] = make([]bool, size)
		reserved[i] = make([]bool, size)
	}
	placeFinder(modulos, reserved, 0, 0)
	if !modulos[0][0] || !modulos[3][3] || modulos[1][1] {
		t.Fatal("padrão localizador inválido")
	}
	placeAlignment(modulos, reserved, 10, 10)
	if !modulos[8][8] || !modulos[10][10] || modulos[9][9] {
		t.Fatal("padrão de alinhamento inválido")
	}
	if got := alignmentPositions(0); got != nil {
		t.Fatalf("alignmentPositions(0) = %v", got)
	}
	if got := alignmentPositions(2); len(got) != 2 || got[0] != 6 || got[1] != 18 {
		t.Fatalf("alignmentPositions(2) = %v", got)
	}
	if got := strconv.Itoa(len(qrFormatInfo[0])); got != "8" {
		t.Fatalf("formato inesperado: %s", got)
	}
}
