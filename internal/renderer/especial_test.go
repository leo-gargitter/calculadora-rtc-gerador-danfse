package renderer

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"danfse-service/internal/domain/presentation"
)

// normalizarTexto converte o texto para maiúsculas e remove os diacríticos
// portugueses, permitindo comparações com tokens ASCII independentemente da
// forma como o extrator de PDF (pdftotext) preserva os acentos.
func normalizarTexto(s string) string {
	return strings.NewReplacer(
		"Á", "A", "Â", "A", "Ã", "A", "À", "A", "Ä", "A",
		"É", "E", "Ê", "E", "È", "E", "Ë", "E",
		"Í", "I", "Ì", "I", "Î", "I", "Ï", "I",
		"Ó", "O", "Ô", "O", "Õ", "O", "Ò", "O", "Ö", "O",
		"Ú", "U", "Û", "U", "Ù", "U", "Ü", "U",
		"Ç", "C",
	).Replace(strings.ToUpper(s))
}

func documentoEspecialTeste() presentation.DocumentoDanfse {
	doc := presentation.DocumentoDanfse{
		Cabecalho: presentation.DadosCabecalho{
			Municipio:    "São Paulo",
			UF:           "SP",
			TipoAmbiente: "Homologação",
		},
		Acesso: presentation.DadosAcesso{
			ChaveAcesso:         "35503082262626262000113000000000010326110000001035",
			CodigoQR:            "https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=35503082262626262000113000000000010326110000001035",
			NumeroNFSe:          "103",
			Competencia:         "25/11/2026",
			DataHoraEmissaoNFSe: "25/11/2026 10:15:00",
			NumeroDPS:           "103",
			SerieDPS:            "00001",
			DataHoraEmissaoDPS:  "25/11/2026 09:30:00",
			TipoEmitente:        "Prestador",
			Situacao:            "NFS-e Regular",
			Finalidade:          "NFS-e regular",
		},
		Partes: presentation.DadosPartes{
			Emitente: presentation.SecaoParte{
				Titulo: "FORNECEDOR", CNPJCPFNIF: "62.626.262/0001-13", Nome: "FORNECEDORA LTDA",
				Telefone: "(12) 3123-0000", Endereco: "RUA A, 100, CENTRO", Email: "fiscal@prestadora.example",
				MunicipioUF: "São Paulo / SP", CodigoIBGECEP: "3550308 / 01.001-000",
				SimplesNacional: "2 - Optante - MEI", RegimeApuracaoSN: "1 - Regime de apuração",
				RegimeApuracaoIBS: "IBS e CBS apurados pelo SN", Visivel: true,
			},
			Tomador: presentation.SecaoParte{
				Titulo: "ADQUIRENTE", CNPJCPFNIF: "51.515.151/0001-13", Nome: "ADQUIRENTE LTDA", Visivel: true,
			},
			Destinatario: presentation.SecaoParte{
				Titulo: "DESTINATÁRIO DA OPERAÇÃO", CNPJCPFNIF: "84.848.484/0001-13", Nome: "DESTINATARIO LTDA", Visivel: true,
			},
			Intermediario: presentation.SecaoParte{
				Titulo: "INTERMEDIÁRIO DA OPERAÇÃO", CNPJCPFNIF: "73.737.373/0001-13", Nome: "INTERMEDIARIO LTDA", Visivel: true,
			},
		},
		Tributacoes: struct {
			Municipal presentation.DadosTributacaoMunicipal
			Federal   presentation.DadosTributacaoFederal
			IBSCBS    presentation.DadosTributacaoIBSCBS
		}{
			Federal: presentation.DadosTributacaoFederal{
				IRRF: "R$ 10,00", ContribPrevidRet: "R$ 20,00", ContribSocRet: "R$ 30,00",
				PISDebito: "R$ 65,00", COFINSDebito: "R$ 300,00", DescContribRet: "PIS/COFINS Não Retidos",
			},
			IBSCBS: presentation.DadosTributacaoIBSCBS{
				CSTcClassTrib: "000 / 000001", IndOpCodIBGELocalidadeUF: "100301 / 3550308 / São Paulo / SP",
				ExclusoesReducoesBC: "R$ 865,00", BCPosExclusoes: "R$ 8.975,00",
				ValorTotalIBS: "R$ 8,98", ValorTotalCBS: "R$ 80,78",
			},
		},
		Totais: presentation.DadosTotais{
			ValorOperacaoServico: "R$ 10.000,00", DescontoIncond: "R$ 100,00", DescontoCond: "R$ 50,00",
			TotalRetencoes: "R$ 30,00", ValorLiquido: "R$ 9.750,00", TotalIBSCBS: "R$ 89,76", ValorLiquidoIBSCBS: "R$ 9.839,76",
		},
		InformacoesComplementares: presentation.DadosInformacoesComplementares{
			Conteudo: "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 100,00; Estaduais: R$ 0,00; Municipais: R$ 10,00;",
		},
		Canhoto: presentation.DadosCanhoto{Visivel: true},
		Especial: &presentation.DadosEspecial{
			Operacao: presentation.DadosOperacaoFornecimento{
				CodigoTributacaoNacional: "17.01.01", CodigoNBS: "1.1806.20.00",
				LocalPrestacaoUF: "São Paulo / SP / BR", DescricaoTributacaoNacional: "Assessoria",
				DescricaoNBS: "Serviços de consultoria", CodigoAtividadeSN: "Prestação de serviços",
				DescricaoOperacao: "Consultoria sobre reforma",
			},
			Imoveis: []presentation.DadosImovelEspecial{{
				CodigoIBGEMunicipioUF: "3550308 / São Paulo / SP", DataVencimento: "10/12/2026",
				PercentualCopropr: "50,00%", ValorTotalOperacao: "R$ 10.000,00",
				ValorDescontoIncondTot: "R$ 100,00", ValorDescontoCondTot: "R$ 50,00",
				CIBEnderecos: "123456 - RUA IMOVEL, 10, CENTRO", InscricoesImobiliarias: "98765",
			}},
			TemBensMoveis: true,
			BensMoveis: []presentation.DadosBemMovelEspecial{{
				CodigoNCM: "84713012", Descricao: "Notebook", Quantidade: "2",
			}},
			Condominios: []presentation.DadosCondominioEspecial{{
				DataVencimento: "15/12/2026", TiposCobranca: "1", DescricoesCobranca: "Cota ordinaria",
				ValoresCobranca: "R$ 500,00", TiposDesconto: "1", DescricoesDesconto: "Pontualidade",
				ValoresDesconto: "R$ 10,00",
			}},
			ValorTotal: presentation.DadosValorTotalEspecial{
				ValorOperacao: "R$ 10.000,00", DescontoIncond: "R$ 100,00", DescontoCond: "R$ 50,00",
				TotalRetencoesFederais: "R$ 30,00", ValorLiquido: "R$ 9.750,00",
				TotalIBSCBS: "R$ 89,76", ValorLiquidoIBSCBS: "R$ 9.839,76",
			},
			SimplesVisivel: true, ReceitaBrutaSN: "R$ 120.000,00", AliquotaIBSSN: "1,50%",
			ValorIBSSN: "R$ 1.800,00", AliquotaCBSSN: "0,90%", ValorCBSSN: "R$ 1.080,00",
		},
	}
	return doc
}

func TestRenderer_DanfseEspecialGeraPdfA4UmaPagina(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := renderer.Renderizar(context.Background(), documentoEspecialTeste())
	if err != nil {
		t.Fatal(err)
	}
	assertPDFBasic(t, pdf)
	path := writePDFToTempDir(t, "especial.pdf", pdf)
	if _, err := exec.LookPath("pdfinfo"); err == nil {
		assertPDFPageCount(t, path)
	}
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return
	}
	text := normalizarTexto(pdfText(t, path))
	for _, token := range []string{
		"DANFSE ESPECIAL V1.0", "OPERACAO NAO SUJEITA AO ISSQN",
		"DADOS DA NFS-E", "FORNECEDOR", "ADQUIRENTE", "DESTINATARIO DA OPERACAO",
		"INTERMEDIARIO DA OPERACAO", "OPERACAO / FORNECIMENTO", "IMOVEIS OBJETO DA OPERACAO",
		"BENS MOVEIS OBJETO DA OPERACAO", "OPERACOES DE CONDOMINIOS",
		"TRIBUTACAO FEDERAL (EXCETO CBS)", "TRIBUTACAO IBS / CBS", "SIMPLES NACIONAL",
		"VALOR TOTAL DA NFS-E", "INFORMACOES COMPLEMENTARES", "TOTAIS APROXIMADOS DOS TRIBUTOS",
	} {
		if !strings.Contains(text, token) {
			t.Errorf("PDF Especial não contém %q", token)
		}
	}
	if strings.Contains(text, "TRIBUTACAO MUNICIPAL") || strings.Contains(text, "INSCRICAO MUNICIPAL") {
		t.Error("PDF Especial não deve conter ISSQN nem Indicador Municipal")
	}
}

func documentoEspecialMaximoTeste() presentation.DocumentoDanfse {
	doc := documentoEspecialTeste()
	imoveis := make([]presentation.DadosImovelEspecial, 6)
	for i := range imoveis {
		imoveis[i] = doc.Especial.Imoveis[0]
		imoveis[i].CodigoIBGEMunicipioUF = "3550308 / São Paulo / SP"
	}
	doc.Especial.Imoveis = imoveis
	doc.Especial.TemMaisImoveis = true
	bens := make([]presentation.DadosBemMovelEspecial, 11)
	for i := range bens {
		bens[i] = presentation.DadosBemMovelEspecial{CodigoNCM: "84713012", Descricao: "Notebook", Quantidade: "2"}
	}
	doc.Especial.BensMoveis = bens
	doc.Especial.Condominios = []presentation.DadosCondominioEspecial{{
		DataVencimento:     "15/12/2026",
		TiposCobranca:      "1 | 2 | 3 | 4 | 5 | (...)",
		DescricoesCobranca: "Cota ordinaria | Fundo | Extra | Multa | Juros",
		ValoresCobranca:    "R$ 500,00 | R$ 100,00 | R$ 50,00 | R$ 20,00 | R$ 10,00",
		TiposDesconto:      "1 | 2 | 3 | 4 | 5 | (...)",
		DescricoesDesconto: "Pontualidade | Antecipacao | Convenio | Especial | Outro",
		ValoresDesconto:    "R$ 10,00 | R$ 5,00 | R$ 4,00 | R$ 3,00 | R$ 2,00",
	}}
	return doc
}

func TestRenderer_DanfseEspecialLimitesAnexoIICabemNaPagina(t *testing.T) {
	doc := documentoEspecialMaximoTeste()
	m := calcularMetricasEspeciais(doc, 4.05, yCanhotoCM)
	if m.scale <= 0 || m.scale > 1 {
		t.Fatalf("escala inválida para o DANFSe Especial: %v", m.scale)
	}
	altura := alturaBlocosEspecial(doc)
	fim := 4.05 + altura*m.scale + complementaryLineStepCM + 0.05
	if fim > yCanhotoCM+1e-6 {
		t.Fatalf("layout Especial estoura o limite da página: fim %.3f cm > %.3f cm (escala %.3f)", fim, yCanhotoCM, m.scale)
	}

	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := renderer.Renderizar(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}
	assertPDFBasic(t, pdf)
	path := writePDFToTempDir(t, "especial-maximo.pdf", pdf)
	if _, err := exec.LookPath("pdfinfo"); err == nil {
		assertPDFPageCount(t, path)
	}
	if _, err := exec.LookPath("pdftotext"); err == nil {
		for _, p := range pdfWords(t, path) {
			if p.yMax >= 29.55 {
				t.Fatalf("texto do DANFSe Especial transbordou a página: %q em yMax=%.2f cm", p.texto, p.yMax)
			}
		}
		texto := normalizarTexto(pdfText(t, path))
		if !strings.Contains(texto, "(...)") {
			t.Error("DANFSe Especial sem indicação (...) para excesso de registros")
		}
	}
}
