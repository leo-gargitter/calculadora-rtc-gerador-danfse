package renderer

import (
	"math"

	"danfse-service/internal/domain/presentation"

	"github.com/carlos7ags/folio/document"
)

// Dimensões compactas do DANFSe Especial (NT 008 v1.03, seção 3 e Anexo II).
const (
	especialRowHeightCM   = 0.47
	especialTitleHeightCM = 0.28
	especialValueOffsetCM = 0.22
)

const (
	labelEspecialTitulo        = "DANFSe Especial v1.0"
	labelOperacaoNaoSujeitaISS = "Operação Não Sujeita ao ISSQN"
	labelEspecialDadosNfse     = "DADOS DA NFS-E"
	labelEspecialFornecedor    = "FORNECEDOR"
	labelEspecialAdquirente    = "ADQUIRENTE"
	labelEspecialDestinatario  = "DESTINATÁRIO DA OPERAÇÃO"
	labelEspecialIntermediario = "INTERMEDIÁRIO DA OPERAÇÃO"
	labelEspecialOperacao      = "OPERAÇÃO / FORNECIMENTO"
	labelEspecialImoveis       = "IMÓVEIS OBJETO DA OPERAÇÃO"
	labelEspecialBensMoveis    = "BENS MÓVEIS OBJETO DA OPERAÇÃO"
	labelEspecialCondominios   = "OPERAÇÕES DE CONDOMÍNIOS"
	labelEspecialFed           = "TRIBUTAÇÃO FEDERAL (EXCETO CBS)"
	labelEspecialIBSCBS        = "TRIBUTAÇÃO IBS / CBS"
	labelEspecialSimples       = "SIMPLES NACIONAL"
	labelEspecialValorTotal    = "VALOR TOTAL DA NFS-E"
	labelEspecialInfoCompl     = "INFORMAÇÕES COMPLEMENTARES"

	labelEspecialCodTribNac       = "CÓDIGO DE TRIBUTAÇÃO NACIONAL"
	labelEspecialCodNBS           = "CÓDIGO DA NBS"
	labelEspecialLocalPrestacao   = "LOCAL DA PRESTAÇÃO / SIGLA UF / PAÍS"
	labelEspecialDescTribNac      = "DESCRIÇÃO DO CÓDIGO DE TRIBUTAÇÃO NACIONAL"
	labelEspecialDescNBS          = "DESCRIÇÃO DA NBS"
	labelEspecialCodAtividadeSN   = "CÓDIGO DA ATIVIDADE DO SIMPLES NACIONAL"
	labelEspecialDescOperacao     = "DESCRIÇÃO DA OPERAÇÃO"
	labelEspecialCodIBGEMunUF     = "CÓDIGO IBGE / MUNICÍPIO / SIGLA UF"
	labelEspecialDataVenc         = "DATA DE VENCIMENTO ORIGINAL"
	labelEspecialPercentCoprop    = "PERCENTUAL DE COPROPRIEDADE"
	labelEspecialValTotOperImovel = "VALOR TOTAL DA OPERAÇÃO COM BEM IMÓVEL"
	labelEspecialValDescIncondTot = "VALOR TOTAL DO DESCONTO INCONDICIONADO"
	labelEspecialValDescCondTot   = "VALOR TOTAL DO DESCONTO CONDICIONADO"
	labelEspecialCIBEnderecos     = "CIB(S) / ENDEREÇO(S)"
	labelEspecialInscImob         = "INSCRIÇÃO(ÕES) IMOBILIÁRIA(S)"
	labelEspecialCodNCM           = "CÓDIGO NCM DO(S) BEM(NS) MÓVEL(IS)"
	labelEspecialDescBemMovel     = "DESCRIÇÃO DO(S) BEM(NS) MÓVEL(IS)"
	labelEspecialQtdBemMovel      = "QUANTIDADE DO(S) BEM(NS) MÓVEL(IS)"
	labelEspecialTipoCobranca     = "TIPO(S) DE COBRANÇA"
	labelEspecialDescTipoCobranca = "DESCRIÇÃO DO(S) TIPO(S) DE COBRANÇA"
	labelEspecialValorCobranca    = "VALOR DA(S) COBRANÇA(S)"
	labelEspecialTipoDesconto     = "TIPO(S) DE DESCONTO"
	labelEspecialDescTipoDesconto = "DESCRIÇÃO DO(S) TIPO(S) DE DESCONTO"
	labelEspecialValorDesconto    = "VALOR DO(S) DESCONTO(S)"
	labelEspecialContribPrev      = "CONTRIBUIÇÃO PREVIDENCIÁRIA - RETIDA"
	labelEspecialValorOper        = "VALOR DA OPER. / FORNECIMENTO"
	labelEspecialTotalRetFed      = "TOTAL DAS RETENÇÕES FEDERAIS"
	labelEspecialAjustesBC        = "AJUSTES DA BASE DE CÁLCULO"
	labelEspecialBCPosAjustes     = "BASE DE CÁLCULO APÓS AJUSTES"
	labelEspecialReceitaBrutaSN   = "RECEITA BRUTA NO SIMPLES NACIONAL"
	labelEspecialAliqTotalIBSSN   = "ALÍQ. TOTAL DO IBS NO SIMPLES NACIONAL"
	labelEspecialValorApuradoIBS  = "VALOR APURADO DO IBS NO SIMPLES NACIONAL"
	labelEspecialAliqCBSSN        = "ALÍQ. DA CBS NO SIMPLES NACIONAL"
	labelEspecialValorApuradoCBS  = "VALOR APURADO DA CBS NO SIMPLES NACIONAL"
	labelEspecialEmitenteNfse     = "EMITENTE DA NFS-E"
	labelEspecialSituacaoNfse     = "SITUAÇÃO DA NFS-E"
	labelEspecialValorLiquidoIBS  = "VALOR LÍQUIDO DA NFS-E + IBS/CBS"
)

type campoEspecial struct {
	col       int
	span      int
	rotulo    string
	valor     string
	sombreado bool
}

type especialMetrics struct {
	scale         float64
	rowHeightCM   float64
	titleHeightCM float64
	valueOffsetCM float64
	labelSizePt   float64
	valueSizePt   float64
	titleSizePt   float64
}

func novasMetricasEspeciais(scale float64) especialMetrics {
	if scale <= 0 {
		scale = 1
	}
	return especialMetrics{
		scale:         scale,
		rowHeightCM:   especialRowHeightCM * scale,
		titleHeightCM: especialTitleHeightCM * scale,
		valueOffsetCM: especialValueOffsetCM * scale,
		labelSizePt:   labelSizePt * scale,
		valueSizePt:   valueSizePt * scale,
		titleSizePt:   titleSizePt * scale,
	}
}

func alturaBlocosEspecial(doc presentation.DocumentoDanfse) float64 {
	esp := doc.Especial
	if esp == nil {
		esp = &presentation.DadosEspecial{}
	}
	total := 0.0
	parte := func(p presentation.SecaoParte) {
		total += especialTitleHeightCM
		if !p.Visivel {
			total += especialRowHeightCM
			return
		}
		total += 4 * especialRowHeightCM
	}

	parte(doc.Partes.Emitente)
	parte(doc.Partes.Tomador)
	parte(doc.Partes.Destinatario)
	parte(doc.Partes.Intermediario)

	total += especialTitleHeightCM + 4*especialRowHeightCM

	if len(esp.Imoveis) > 0 {
		n := len(esp.Imoveis)
		if n > 5 {
			n = 5
		}
		linhas := 4 + (n-1)*3
		if len(esp.Imoveis) > 5 || esp.TemMaisImoveis {
			linhas++
		}
		total += especialTitleHeightCM + float64(linhas)*especialRowHeightCM
	}
	if esp.TemBensMoveis {
		linhas := len(esp.BensMoveis)
		switch {
		case linhas == 0:
			linhas = 1
		case linhas > 10:
			linhas = 11
		}
		total += especialTitleHeightCM + float64(linhas)*especialRowHeightCM
	}
	if len(esp.Condominios) > 0 {
		total += especialTitleHeightCM + 3*especialRowHeightCM
	}
	total += especialTitleHeightCM + 2*especialRowHeightCM
	total += especialTitleHeightCM + 4*especialRowHeightCM
	if esp.SimplesVisivel {
		total += especialTitleHeightCM + 3*especialRowHeightCM
	}
	total += especialTitleHeightCM + 2*especialRowHeightCM
	total += especialTitleHeightCM
	return total
}

func calcularMetricasEspeciais(doc presentation.DocumentoDanfse, cursorInicial, limite float64) especialMetrics {
	base := alturaBlocosEspecial(doc)
	disponivel := limite - cursorInicial - (complementaryLineStepCM + 0.05)
	if base <= 0 || disponivel <= 0 {
		return novasMetricasEspeciais(1)
	}
	scale := 1.0
	if base > disponivel {
		scale = disponivel / base
	}
	if scale < 0.30 {
		scale = 0.30
	}
	return novasMetricasEspeciais(scale)
}

func (r *Renderer) desenharPaginaEspecial(page *document.Page, doc presentation.DocumentoDanfse) {
	r.desenharCabecalhoEspecial(page, doc)
	r.desenharIdentificacaoEspecial(page, doc)
	r.desenharQRCode(page, doc.Acesso.CodigoQR)
	r.desenharTextoQRCode(page)

	cursor := 4.05
	esp := doc.Especial
	if esp == nil {
		esp = &presentation.DadosEspecial{}
	}
	limite := yCanhotoCM
	if !doc.Canhoto.Visivel {
		limite = canhotoBottomCM
	}
	m := calcularMetricasEspeciais(doc, cursor, limite)

	cursor = r.desenharParteEspecial(page, cursor, labelEspecialFornecedor, doc.Partes.Emitente, true, m)
	cursor = r.desenharParteEspecial(page, cursor, labelEspecialAdquirente, doc.Partes.Tomador, false, m)
	cursor = r.desenharParteEspecial(page, cursor, labelEspecialDestinatario, doc.Partes.Destinatario, false, m)
	cursor = r.desenharParteEspecial(page, cursor, labelEspecialIntermediario, doc.Partes.Intermediario, false, m)

	r.tituloEspecial(page, cursor, labelEspecialOperacao, m)
	cursor += m.titleHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelEspecialCodTribNac, esp.Operacao.CodigoTributacaoNacional, false}, campoEspecial{1, 1, labelEspecialCodNBS, esp.Operacao.CodigoNBS, false}, campoEspecial{2, 2, labelEspecialLocalPrestacao, esp.Operacao.LocalPrestacaoUF, false})
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 2, labelEspecialDescTribNac, esp.Operacao.DescricaoTributacaoNacional, false}, campoEspecial{2, 2, labelEspecialDescNBS, esp.Operacao.DescricaoNBS, false})
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 4, labelEspecialCodAtividadeSN, esp.Operacao.CodigoAtividadeSN, false})
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 4, labelEspecialDescOperacao, esp.Operacao.DescricaoOperacao, false})
	cursor += m.rowHeightCM

	if len(esp.Imoveis) > 0 {
		r.tituloEspecial(page, cursor, labelEspecialImoveis, m)
		cursor += m.titleHeightCM
		nImoveis := len(esp.Imoveis)
		if nImoveis > 5 {
			nImoveis = 5
		}
		for i := 0; i < nImoveis; i++ {
			im := esp.Imoveis[i]
			if i == 0 {
				r.linhaEspecial(page, cursor, m, campoEspecial{0, 2, labelEspecialCodIBGEMunUF, im.CodigoIBGEMunicipioUF, false}, campoEspecial{2, 1, labelEspecialPercentCoprop, im.PercentualCopropr, false}, campoEspecial{3, 1, labelEspecialDataVenc, im.DataVencimento, false})
				cursor += m.rowHeightCM
				r.linhaEspecial(page, cursor, m, campoEspecial{0, 2, labelEspecialValTotOperImovel, im.ValorTotalOperacao, false}, campoEspecial{2, 2, labelEspecialValDescIncondTot, im.ValorDescontoIncondTot, false})
				cursor += m.rowHeightCM
				r.linhaEspecial(page, cursor, m, campoEspecial{0, 2, labelEspecialValDescCondTot, im.ValorDescontoCondTot, false}, campoEspecial{2, 2, labelEspecialInscImob, im.InscricoesImobiliarias, false})
				cursor += m.rowHeightCM
				r.linhaEspecial(page, cursor, m, campoEspecial{0, 4, labelEspecialCIBEnderecos, im.CIBEnderecos, false})
				cursor += m.rowHeightCM
			} else {
				r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, "", im.CodigoIBGEMunicipioUF, false}, campoEspecial{1, 1, "", im.PercentualCopropr, false}, campoEspecial{2, 1, "", im.ValorTotalOperacao, false}, campoEspecial{3, 1, "", im.DataVencimento, false})
				cursor += m.rowHeightCM
				r.linhaEspecial(page, cursor, m, campoEspecial{0, 2, "", im.ValorDescontoIncondTot, false}, campoEspecial{2, 1, "", im.ValorDescontoCondTot, false}, campoEspecial{3, 1, "", im.CIBEnderecos, false})
				cursor += m.rowHeightCM
				r.linhaEspecial(page, cursor, m, campoEspecial{0, 4, "", im.InscricoesImobiliarias, false})
				cursor += m.rowHeightCM
			}
		}
		if len(esp.Imoveis) > 5 || esp.TemMaisImoveis {
			r.textoSimplesEspecial(page, cursor, "(...)", m)
			cursor += m.rowHeightCM
		}
	}

	if esp.TemBensMoveis {
		r.tituloEspecial(page, cursor, labelEspecialBensMoveis, m)
		cursor += m.titleHeightCM
		if len(esp.BensMoveis) == 0 {
			r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelEspecialCodNCM, "-", false}, campoEspecial{1, 2, labelEspecialDescBemMovel, "-", false}, campoEspecial{3, 1, labelEspecialQtdBemMovel, "-", false})
			cursor += m.rowHeightCM
		} else {
			nBens := len(esp.BensMoveis)
			if nBens > 10 {
				nBens = 10
			}
			for i := 0; i < nBens; i++ {
				bem := esp.BensMoveis[i]
				if i == 0 {
					r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelEspecialCodNCM, bem.CodigoNCM, false}, campoEspecial{1, 2, labelEspecialDescBemMovel, bem.Descricao, false}, campoEspecial{3, 1, labelEspecialQtdBemMovel, bem.Quantidade, false})
				} else {
					r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, "", bem.CodigoNCM, false}, campoEspecial{1, 2, "", bem.Descricao, false}, campoEspecial{3, 1, "", bem.Quantidade, false})
				}
				cursor += m.rowHeightCM
			}
			if len(esp.BensMoveis) > 10 {
				r.textoSimplesEspecial(page, cursor, "(...)", m)
				cursor += m.rowHeightCM
			}
		}
	}

	if len(esp.Condominios) > 0 {
		r.tituloEspecial(page, cursor, labelEspecialCondominios, m)
		cursor += m.titleHeightCM
		cond := esp.Condominios[0]
		r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelEspecialDataVenc, cond.DataVencimento, false}, campoEspecial{1, 1, labelEspecialTipoCobranca, cond.TiposCobranca, false}, campoEspecial{2, 2, labelEspecialValorCobranca, cond.ValoresCobranca, false})
		cursor += m.rowHeightCM
		r.linhaEspecial(page, cursor, m, campoEspecial{0, 2, labelEspecialDescTipoCobranca, cond.DescricoesCobranca, false}, campoEspecial{2, 1, labelEspecialTipoDesconto, cond.TiposDesconto, false}, campoEspecial{3, 1, labelEspecialValorDesconto, cond.ValoresDesconto, false})
		cursor += m.rowHeightCM
		r.linhaEspecial(page, cursor, m, campoEspecial{0, 2, labelEspecialDescTipoDesconto, cond.DescricoesDesconto, false})
		cursor += m.rowHeightCM
	}

	fed := doc.Tributacoes.Federal
	r.tituloEspecial(page, cursor, labelEspecialFed, m)
	cursor += m.titleHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelIRRF, fed.IRRF, false}, campoEspecial{1, 1, labelEspecialContribPrev, fed.ContribPrevidRet, false}, campoEspecial{2, 2, labelContribSocRet, fed.ContribSocRet, false})
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelPISDebito, fed.PISDebito, false}, campoEspecial{1, 1, labelCOFINSDebito, fed.COFINSDebito, false}, campoEspecial{2, 2, labelDescricaoContribRet, fed.DescContribRet, false})
	cursor += m.rowHeightCM

	ibs := doc.Tributacoes.IBSCBS
	r.tituloEspecial(page, cursor, labelEspecialIBSCBS, m)
	cursor += m.titleHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelCSTcClassTrib, ibs.CSTcClassTrib, false}, campoEspecial{1, 3, labelIndOpCodIBGELocalidadeUF, ibs.IndOpCodIBGELocalidadeUF, false})
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelEspecialAjustesBC, ibs.ExclusoesReducoesBC, false}, campoEspecial{1, 1, labelEspecialBCPosAjustes, ibs.BCPosExclusoes, false}, campoEspecial{2, 1, labelRedAliqIBSRedAliqCBS, ibs.RedAliqIBSRedAliqCBS, false}, campoEspecial{3, 1, labelAliqIBSUFIBSMun, ibs.AliqIBSUFIBSMun, false})
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelAliqEfetMunIBS, ibs.AliqEfetMunIBS, false}, campoEspecial{1, 1, labelValorMunIBS, ibs.ValorMunIBS, false}, campoEspecial{2, 1, labelAliqEfetEstIBS, ibs.AliqEfetEstIBS, false}, campoEspecial{3, 1, labelValorEstIBS, ibs.ValorEstIBS, false})
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelValorTotalIBS, ibs.ValorTotalIBS, false}, campoEspecial{1, 1, labelAliqCBS, ibs.AliqCBS, false}, campoEspecial{2, 1, labelAliqEfetCBS, ibs.AliqEfetCBS, false}, campoEspecial{3, 1, labelValorTotalCBS, ibs.ValorTotalCBS, false})
	cursor += m.rowHeightCM

	if esp.SimplesVisivel {
		r.tituloEspecial(page, cursor, labelEspecialSimples, m)
		cursor += m.titleHeightCM
		r.linhaEspecial(page, cursor, m, campoEspecial{0, 4, labelEspecialReceitaBrutaSN, esp.ReceitaBrutaSN, false})
		cursor += m.rowHeightCM
		r.linhaEspecial(page, cursor, m, campoEspecial{0, 2, labelEspecialAliqTotalIBSSN, esp.AliquotaIBSSN, false}, campoEspecial{2, 2, labelEspecialValorApuradoIBS, esp.ValorIBSSN, false})
		cursor += m.rowHeightCM
		r.linhaEspecial(page, cursor, m, campoEspecial{0, 2, labelEspecialAliqCBSSN, esp.AliquotaCBSSN, false}, campoEspecial{2, 2, labelEspecialValorApuradoCBS, esp.ValorCBSSN, false})
		cursor += m.rowHeightCM
	}

	vt := esp.ValorTotal
	r.tituloEspecial(page, cursor, labelEspecialValorTotal, m)
	cursor += m.titleHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelEspecialValorOper, vt.ValorOperacao, false}, campoEspecial{1, 1, labelDescontoIncondicionado, vt.DescontoIncond, false}, campoEspecial{2, 1, labelDescontoCondicionado, vt.DescontoCond, false}, campoEspecial{3, 1, labelEspecialTotalRetFed, vt.TotalRetencoesFederais, false})
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m, campoEspecial{0, 1, labelValorLiquidoNfse, vt.ValorLiquido, false}, campoEspecial{1, 1, labelTotalIBSCBS, vt.TotalIBSCBS, false}, campoEspecial{2, 2, labelEspecialValorLiquidoIBS, vt.ValorLiquidoIBSCBS, true})
	cursor += m.rowHeightCM

	r.tituloEspecial(page, cursor, labelEspecialInfoCompl, m)
	cursor += m.titleHeightCM
	available := limite - cursor - 0.05
	lines := int(math.Floor(available/complementaryLineStepCM + 1e-9))
	if lines < 1 {
		lines = 1
	}
	content := r.selecionarConteudoComplementar(doc)
	content = r.ajustarInformacoesComplementares(content, doc.InformacoesComplementares.LinhaTributos, bodyRight()-bodyLeft()-3, complementaryFontSizePt, lines)
	r.wrapText(page, content, bodyLeft()+cm(fieldTextInsetCM), cursor, bodyRight()-bodyLeft()-2*cm(fieldTextInsetCM), complementaryFontSizePt, r.regular, lines)

	r.desenharCanhoto(page, doc)
}

func (r *Renderer) desenharCabecalhoEspecial(page *document.Page, doc presentation.DocumentoDanfse) {
	page.AddRectFilled(bodyLeft(), topToPDFY(0.30+1.16), cm(20.40), cm(1.16), grayHeaderRGB)
	page.AddImage(r.logo, cm(0.49), topToPDFY(0.44+0.85), cm(4.00), cm(0.85))
	r.centerText(page, labelEspecialTitulo, 5.41*cmPt, 0.35, 10.19*cmPt, titleSizePt+2, r.bold)
	r.centerText(page, labelDocumentoAuxiliar, 5.41*cmPt, 0.65, 10.19*cmPt, titleSizePt+2, r.bold)
	if doc.Cabecalho.TipoAmbiente == "Homologação" {
		r.centerText(page, labelNFSemValidadeJuridica, 5.41*cmPt, 0.95, 10.19*cmPt, 9, r.bold, redRGB)
	}
	r.textTop(page, labelOperacaoNaoSujeitaISS, 15.62*cmPt+cm(fieldTextInsetCM), 0.36, 8, r.regular)
	r.textTop(page, doc.Cabecalho.TipoAmbiente, 15.62*cmPt+cm(fieldTextInsetCM), 0.94, 6, r.regular)
	page.AddLine(bodyLeft(), topToPDFY(1.46), bodyRight(), topToPDFY(1.46), 0.5, blackRGB)
}

func (r *Renderer) desenharIdentificacaoEspecial(page *document.Page, doc presentation.DocumentoDanfse) {
	r.tituloEspecial(page, 1.48, labelEspecialDadosNfse, novasMetricasEspeciais(1))

	r.desenharCelula(page, bodyLeft(), 1.78, 15.30, labelChaveAcessoNfse, doc.Acesso.ChaveAcesso, estiloAcesso)
	cols := []struct {
		col    int
		span   int
		rotulo string
		valor  string
	}{
		{0, 1, labelNumeroNFSe, doc.Acesso.NumeroNFSe},
		{1, 1, labelCompetenciaNFSe, doc.Acesso.Competencia},
		{2, 1, labelDataHoraEmissaoNFSe, doc.Acesso.DataHoraEmissaoNFSe},
	}
	r.desenharLinhaIdentificacaoEspecial(page, 2.26, cols)
	r.desenharLinhaIdentificacaoEspecial(page, 2.74, []struct {
		col    int
		span   int
		rotulo string
		valor  string
	}{
		{0, 1, labelNumeroDPS, doc.Acesso.NumeroDPS},
		{1, 1, labelSerieDPS, doc.Acesso.SerieDPS},
		{2, 1, labelDataHoraEmissaoDPS, doc.Acesso.DataHoraEmissaoDPS},
	})
	r.desenharCampoIdentificacao(page, colunaX(0), 3.22, larguraColunas(0, 1)/cmPt, labelEspecialEmitenteNfse, doc.Acesso.TipoEmitente, true)
	r.desenharCampoIdentificacao(page, colunaX(1), 3.22, larguraColunas(1, 1)/cmPt, labelEspecialSituacaoNfse, doc.Acesso.Situacao, false)
	r.desenharCampoIdentificacao(page, colunaX(2), 3.22, larguraColunas(2, 1)/cmPt, labelFinalidade, doc.Acesso.Finalidade, false)
}

func (r *Renderer) desenharLinhaIdentificacaoEspecial(page *document.Page, top float64, cols []struct {
	col    int
	span   int
	rotulo string
	valor  string
}) {
	estilo := estiloCelula{
		tamanhoRotuloPt: valueSizePt,
		tamanhoValorPt:  valueSizePt,
		recuoEsquerdoCM: fieldTextInsetCM,
		recuoDireitoCM:  fieldTextInsetCM,
		offsetValorCM:   especialValueOffsetCM,
	}
	for _, c := range cols {
		width := larguraColunas(c.col, c.span) / cmPt
		r.desenharCelula(page, colunaX(c.col), top, width, c.rotulo, c.valor, estilo)
	}
}

func (r *Renderer) tituloEspecial(page *document.Page, top float64, titulo string, m especialMetrics) {
	y := topToPDFY(top)
	h := m.titleHeightCM * cmPt
	page.AddRectFilled(bodyLeft(), y-h, col1CM*cmPt, h, grayHeaderRGB)
	r.textTop(page, titulo, bodyLeft()+cm(fieldTextInsetCM), top+0.02*m.scale, m.titleSizePt, r.bold)
	page.AddLine(bodyLeft(), y, bodyRight(), y, 0.5, blackRGB)
}

func (r *Renderer) linhaEspecial(page *document.Page, top float64, m especialMetrics, campos ...campoEspecial) {
	for _, c := range campos {
		if c.col < 0 || c.span <= 0 || c.col+c.span > 4 {
			continue
		}
		widthCM := larguraColunas(c.col, c.span) / cmPt
		estilo := estiloCampo
		estilo.tamanhoRotuloPt = m.labelSizePt
		estilo.tamanhoValorPt = m.valueSizePt
		estilo.offsetRotuloCM = 0
		estilo.offsetValorCM = m.valueOffsetCM
		estilo.sombreado = c.sombreado
		if c.sombreado {
			estilo.sombreadoTopCM = 0.01 * m.scale
			estilo.sombreadoAlturaCM = m.rowHeightCM - 0.02*m.scale
		}
		if c.rotulo == labelEspecialValorLiquidoIBS {
			estilo.tamanhoRotuloPt = m.titleSizePt
		}
		if c.rotulo == "" {
			estilo.offsetValorCM = 0.10 * m.scale
		}
		r.desenharCelula(page, colunaX(c.col), top, widthCM, c.rotulo, c.valor, estilo)
	}
}

func (r *Renderer) textoSimplesEspecial(page *document.Page, top float64, texto string, m especialMetrics) {
	r.textTop(page, texto, bodyLeft()+cm(fieldTextInsetCM), top+0.10*m.scale, m.valueSizePt, r.regular)
}

func (r *Renderer) desenharParteEspecial(page *document.Page, cursor float64, titulo string, p presentation.SecaoParte, fornecedor bool, m especialMetrics) float64 {
	r.tituloEspecial(page, cursor, titulo, m)
	cursor += m.titleHeightCM
	if !p.Visivel {
		r.textoSimplesEspecial(page, cursor, p.MensagemSupressao, m)
		return cursor + m.rowHeightCM
	}
	r.linhaEspecial(page, cursor, m,
		campoEspecial{0, 2, labelCNPJCPFNIF, p.CNPJCPFNIF, false},
		campoEspecial{2, 1, labelTelefone, p.Telefone, false},
		campoEspecial{3, 1, labelSimplesNacional, p.SimplesNacional, false},
	)
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m,
		campoEspecial{0, 2, labelNomeNomeEmpresarial, p.Nome, false},
		campoEspecial{2, 2, labelRegimeApuracaoSN, p.RegimeApuracaoSN, false},
	)
	cursor += m.rowHeightCM
	r.linhaEspecial(page, cursor, m,
		campoEspecial{0, 2, labelEndereco, p.Endereco, false},
		campoEspecial{2, 2, labelEmail, p.Email, false},
	)
	cursor += m.rowHeightCM
	if fornecedor {
		r.linhaEspecial(page, cursor, m,
			campoEspecial{0, 1, labelMunicipioUF, p.MunicipioUF, false},
			campoEspecial{1, 1, labelCodigoIBGECEP, p.CodigoIBGECEP, false},
			campoEspecial{2, 2, "REG. APUR. TRIBUTÁRIA PELO SN PARA IBS/CBS", p.RegimeApuracaoIBS, false},
		)
		cursor += m.rowHeightCM
	} else {
		r.linhaEspecial(page, cursor, m,
			campoEspecial{0, 1, labelMunicipioUF, p.MunicipioUF, false},
			campoEspecial{1, 1, labelCodigoIBGECEP, p.CodigoIBGECEP, false},
		)
		cursor += m.rowHeightCM
	}
	return cursor
}
