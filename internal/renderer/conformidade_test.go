package renderer

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"danfse-service/internal/domain/presentation"
)

func TestAjustarFontesPDFMantemTamanhoENomesDaNT(t *testing.T) {
	entrada := []byte("/BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding /BaseFont /Helvetica /Encoding /WinAnsiEncoding ")
	saida := ajustarFontesPDF(entrada)
	if len(saida) != len(entrada) {
		t.Fatalf("tamanho alterado: %d != %d", len(saida), len(entrada))
	}
	if !bytes.Contains(saida, []byte("/BaseFont /Arial-BoldMT")) {
		t.Fatalf("fonte negrito não renomeada para Arial: %s", saida)
	}
	if !bytes.Contains(saida, []byte("/BaseFont /MSSansSerif")) {
		t.Fatalf("fonte regular não renomeada para Microsoft Sans Serif: %s", saida)
	}
}

func TestRenderer_ConformidadeFontesEQRCodeImagem(t *testing.T) {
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
	texto := string(pdf)
	if !strings.Contains(texto, "/BaseFont /Arial-BoldMT") {
		t.Fatal("PDF sem fonte Arial negrito")
	}
	if !strings.Contains(texto, "/BaseFont /MSSansSerif") {
		t.Fatal("PDF sem fonte Microsoft Sans Serif")
	}
	if n := strings.Count(texto, "/Subtype /Image"); n < 2 {
		t.Fatalf("esperado logo e QR Code como imagens, encontradas %d imagens", n)
	}
}
