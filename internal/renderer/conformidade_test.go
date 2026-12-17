package renderer

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"

	"danfse-service/internal/domain/presentation"
)

func TestRenderer_ConformidadeFontesEmbutidasEQRCodeImagem(t *testing.T) {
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
			CodigoQR:    "https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=35503082262626262000113000000000010326110000001035",
			NumeroNFSe:  "103",
		},
		Partes: presentation.DadosPartes{
			Emitente: presentation.SecaoParte{Visivel: true, Nome: "PRESTADORA FICTICIA LTDA"},
			Tomador:  presentation.SecaoParte{Visivel: false, MensagemSupressao: "TOMADOR/ADQUIRENTE DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e"},
		},
		Canhoto: presentation.DadosCanhoto{Visivel: true},
	}
	pdf, err := r.Renderizar(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}
	path := writePDFToTempDir(t, "fontes.pdf", pdf)
	arquivo, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer arquivo.Close()
	conteudo, err := io.ReadAll(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(conteudo)
	if !strings.Contains(texto, "Arial-BoldMT") {
		t.Fatal("PDF sem fonte Arial negrito")
	}
	if !strings.Contains(texto, "MicrosoftSansSerif") {
		t.Fatal("PDF sem fonte Microsoft Sans Serif")
	}
	if n := strings.Count(texto, "/FontFile"); n < 2 {
		t.Fatalf("esperado /FontFile para as fontes regular e negrito, encontrados %d", n)
	}
	if n := strings.Count(texto, "/FontFile2"); n < 2 {
		t.Fatalf("esperado /FontFile2 (TTF embutido) para as fontes regular e negrito, encontrados %d", n)
	}
	if strings.Contains(texto, "/BaseFont /Helvetica") || strings.Contains(texto, "/Subtype /Type1") {
		t.Fatal("PDF ainda declara fonte padrão Type1 sem embutimento")
	}
	if n := strings.Count(texto, "/Subtype /Image"); n < 2 {
		t.Fatalf("esperado logo e QR Code como imagens, encontradas %d imagens", n)
	}
}

func TestRotulosAjustesBaseCalculoPorNT(t *testing.T) {
	casos := []struct {
		versao          string
		ajustes         string
		baseAposAjustes string
	}{
		{"DANFSe v2.0", "Exclusões e Reduções da Base de Cálculo", "Base de Cálculo Após Exclusões e Reduções"},
		{"DANFSe v2.1", "Ajustes da Base de Cálculo", "Base de Cálculo Após Ajustes"},
		{"", "Ajustes da Base de Cálculo", "Base de Cálculo Após Ajustes"},
	}
	for _, tc := range casos {
		doc := presentation.DocumentoDanfse{Cabecalho: presentation.DadosCabecalho{VersaoDANFSe: tc.versao}}
		ajustes, base := rotulosAjustesBaseCalculo(doc)
		if ajustes != tc.ajustes || base != tc.baseAposAjustes {
			t.Errorf("versão %q: rótulos = (%q, %q), esperado (%q, %q)", tc.versao, ajustes, base, tc.ajustes, tc.baseAposAjustes)
		}
	}
}
