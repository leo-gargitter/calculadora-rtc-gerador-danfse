package renderer

import (
	"bytes"
	"context"
	"image/png"
	"strings"
	"testing"

	"danfse-service/internal/domain/models"
	"danfse-service/internal/service"
)

func TestLogoPNGCompativelComPassthrough(t *testing.T) {
	data, err := directAssets.ReadFile("assets/logo-nfse.png")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 33 || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatal("logo não é um PNG válido")
	}
	if string(data[12:16]) != "IHDR" {
		t.Fatal("logo sem chunk IHDR inicial")
	}
	bitDepth := data[24]
	colorType := data[25]
	interlace := data[28]
	if bitDepth != 8 || colorType != 2 || interlace != 0 {
		t.Fatalf("logo deve ser PNG RGB de 8 bits não entrelaçado; obtido bitDepth=%d colorType=%d interlace=%d",
			bitDepth, colorType, interlace)
	}

	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("logo PNG inválido: %v", err)
	}
	if cfg.Width == 0 || cfg.Height == 0 {
		t.Fatalf("logo com dimensões inválidas: %dx%d", cfg.Width, cfg.Height)
	}
}

func TestRenderer_LogoEmbutidoSemRecompressao(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}

	nota := models.NFSe{}
	nota.InfNFSe.Id = "NFS123456"
	nota.InfNFSe.NNFSe = "1"
	nota.InfNFSe.AmbGer = "1"
	nota.InfNFSe.Emit.EnderNac.XMun = "São Paulo"
	nota.InfNFSe.Emit.EnderNac.UF = "SP"
	nota.InfNFSe.DPS.InfDPS.TpAmb = 1
	nota.InfNFSe.DPS.InfDPS.TpEmit = 1
	nota.InfNFSe.DPS.InfDPS.Serv.CServ.XDescServ = "Serviço de teste"
	nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.UF = "SP"
	nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.Pais = "Brasil"
	nota.InfNFSe.DPS.InfDPS.Valores.VServPrest.VServ = 100
	nota.InfNFSe.Valores.VLiq = 100
	nota.ExibicaoDescServ = "Serviço de teste"
	nota.ExibicaoCompl = "Informações complementares"
	nota.ExibicaoLinhaTributos = "Totais aproximados dos Tributos: -"

	doc := service.NovoServicoApresentacaoDanfse().Apresentar(nota)
	pdf, err := renderer.Renderizar(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}

	conteudo := string(pdf)
	if !strings.Contains(conteudo, "/Predictor 15") {
		t.Fatal("logo deveria ser embutido via PNG IDAT passthrough (Predictor 15), sem recompressão")
	}
	if strings.Contains(conteudo, "/SMask") {
		t.Fatal("logo não deveria gerar /SMask com canal alfa")
	}
}
