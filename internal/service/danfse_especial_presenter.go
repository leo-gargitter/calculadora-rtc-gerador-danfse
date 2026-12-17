package service

import (
	"strings"

	"danfse-service/internal/domain/models"
	"danfse-service/internal/domain/presentation"
)

func notaEhDanfseEspecial(nota models.NFSe) bool {
	ibs := nota.InfNFSe.DPS.InfDPS.IBSCBS
	if ibs == nil {
		return false
	}
	return len(ibs.Imoveis) > 0 || ibs.BensMoveis != nil || len(ibs.Condominios) > 0
}

func (p *ServicoApresentacaoDanfse) ajustarDocumentoEspecial(documento *presentation.DocumentoDanfse, nota models.NFSe) {
	dps := nota.InfNFSe.DPS.InfDPS
	documento.Partes.Emitente.Titulo = "FORNECEDOR"
	documento.Partes.Tomador.Titulo = "ADQUIRENTE"
	if dps.Prest != nil {
		documento.Partes.Emitente.RegimeApuracaoIBS = presentation.MapearRegimeApuracaoIBSCBSSN(dps.Prest.RegTrib.RegApIBSCBSSN)
	} else {
		documento.Partes.Emitente.RegimeApuracaoIBS = "-"
	}
	if dps.IndDest != nil && *dps.IndDest == 0 {
		documento.Partes.Destinatario = presentation.SecaoParte{
			Titulo:            "DESTINATÁRIO DA OPERAÇÃO",
			Visivel:           false,
			MensagemSupressao: "O DESTINATÁRIO É O PRÓPRIO TOMADOR/ADQUIRENTE DA OPERAÇÃO",
		}
	}
}

func (p *ServicoApresentacaoDanfse) montarEspecial(nota models.NFSe, base presentation.DocumentoDanfse) presentation.DadosEspecial {
	dps := nota.InfNFSe.DPS.InfDPS
	especial := presentation.DadosEspecial{
		Operacao: p.montarOperacaoEspecial(nota),
	}

	if ibs := dps.IBSCBS; ibs != nil {
		for i, im := range ibs.Imoveis {
			if i >= 5 {
				especial.TemMaisImoveis = true
				break
			}
			especial.Imoveis = append(especial.Imoveis, p.montarImovelEspecial(im))
		}

		if ibs.BensMoveis != nil {
			especial.TemBensMoveis = true
			for i, bem := range ibs.BensMoveis.BemMovel {
				if i >= 10 {
					if len(especial.BensMoveis) > 0 {
						especial.BensMoveis[len(especial.BensMoveis)-1].Descricao += " (...)"
					}
					break
				}
				especial.BensMoveis = append(especial.BensMoveis, presentation.DadosBemMovelEspecial{
					CodigoNCM:  presentation.TracoSeVazio(bem.CNCMBemMovel),
					Descricao:  presentation.TracoSeVazio(bem.XNCMBemMovel),
					Quantidade: presentation.TracoSeVazio(bem.QtdNCMBemMovel),
				})
			}
		}

		if len(ibs.Condominios) > 0 {
			especial.Condominios = append(especial.Condominios, p.montarCondominiosEspecial(ibs.Condominios))
		}
	}

	especial.ValorTotal = presentation.DadosValorTotalEspecial{
		ValorOperacao:          base.Totais.ValorOperacaoServico,
		DescontoIncond:         base.Totais.DescontoIncond,
		DescontoCond:           base.Totais.DescontoCond,
		TotalRetencoesFederais: base.Totais.TotalRetencoes,
		ValorLiquido:           base.Totais.ValorLiquido,
		TotalIBSCBS:            base.Totais.TotalIBSCBS,
		ValorLiquidoIBSCBS:     base.Totais.ValorLiquidoIBSCBS,
	}

	opSimpNac := 0
	if dps.Prest != nil {
		opSimpNac = dps.Prest.RegTrib.OpSimpNac
	}
	especial.SimplesVisivel = opSimpNac != 1
	receita := 0.0
	var pIBS, vIBS, pCBS, vCBS float64
	if ibs := nota.InfNFSe.IBSCBS; ibs != nil {
		receita = ibs.Valores.VReceitaBrutaSN
		pIBS = ibs.TotCIBS.GTribSN.PIBSSN
		vIBS = ibs.TotCIBS.GTribSN.VIBSSN
		pCBS = ibs.TotCIBS.GTribSN.PCBSSN
		vCBS = ibs.TotCIBS.GTribSN.VCBSSN
		if pIBS == 0 {
			pIBS = ibs.Valores.PIBSSN
		}
		if vIBS == 0 {
			vIBS = ibs.Valores.VIBSSN
		}
		if pCBS == 0 {
			pCBS = ibs.Valores.PCBSSN
		}
		if vCBS == 0 {
			vCBS = ibs.Valores.VCBSSN
		}
	}
	especial.ReceitaBrutaSN = presentation.FormatarValorMonetarioOuTraco(receita)
	especial.AliquotaIBSSN = presentation.FormatarPercentualOuTraco(pIBS)
	especial.ValorIBSSN = presentation.FormatarValorMonetarioOuTraco(vIBS)
	especial.AliquotaCBSSN = presentation.FormatarPercentualOuTraco(pCBS)
	especial.ValorCBSSN = presentation.FormatarValorMonetarioOuTraco(vCBS)

	return especial
}

func (p *ServicoApresentacaoDanfse) montarOperacaoEspecial(nota models.NFSe) presentation.DadosOperacaoFornecimento {
	dps := nota.InfNFSe.DPS.InfDPS
	cs := dps.Serv.CServ
	descTrib := presentation.PrimeiroNaoVazio(cs.XTribNac, nota.InfNFSe.XTribNac, nota.InfNFSe.XTribMun)
	descNBS := presentation.PrimeiroNaoVazio(nota.InfNFSe.XNBS)
	descOperacao := nota.ExibicaoDescServ
	if strings.TrimSpace(descOperacao) == "" {
		descOperacao = nota.ExibicaoDescServ
	}
	if strings.TrimSpace(descOperacao) == "" {
		descOperacao = nota.TextoDescServOriginal
	}
	return presentation.DadosOperacaoFornecimento{
		CodigoTributacaoNacional:    presentation.TracoSeVazio(presentation.FormatarCodigoTributacaoNacional(cs.CTribNac)),
		CodigoNBS:                   presentation.TracoSeVazio(presentation.FormatarNBS(cs.CNBS)),
		LocalPrestacaoUF:            presentation.TracoSeVazio(p.combinarComBarra(nota.InfNFSe.XLocPrestacao, dps.Serv.LocPrest.UF, p.codigoPaisOuBR(dps.Serv.LocPrest.CPaisPrestacao))),
		DescricaoTributacaoNacional: presentation.TracoSeVazio(descTrib),
		DescricaoNBS:                presentation.TracoSeVazio(descNBS),
		CodigoAtividadeSN:           presentation.TracoSeVazio(presentation.MapearAtividadeSimplesNacional(cs.CAtvSN)),
		DescricaoOperacao:           presentation.TracoSeVazio(descOperacao),
	}
}

func (p *ServicoApresentacaoDanfse) montarImovelEspecial(im models.Imovel) presentation.DadosImovelEspecial {
	var cibParts []string
	totalUnidades := 0
	for _, u := range im.GUnidImob {
		totalUnidades++
		if totalUnidades > 5 {
			continue
		}
		var partes []string
		if v := strings.TrimSpace(u.CCIB); v != "" {
			partes = append(partes, v)
		}
		end := presentation.MontarEndereco(u.End.XLgr, u.End.Nro, u.End.XCpl, u.End.XBairro)
		if end == "-" {
			end = ""
		}
		if cep := strings.TrimSpace(u.End.CEP); cep != "" {
			cepFmt := presentation.FormatarCEP(cep)
			if end != "" {
				end += " / " + cepFmt
			} else {
				end = cepFmt
			}
		}
		if end != "" {
			partes = append(partes, end)
		}
		if len(partes) > 0 {
			cibParts = append(cibParts, strings.Join(partes, " - "))
		}
	}
	if totalUnidades > 5 {
		cibParts = append(cibParts, "(...)")
	}

	inscricoes := uniqueNonEmpty(strings.TrimSpace(im.InscImobFisc))
	for _, u := range im.GUnidImob {
		if v := strings.TrimSpace(u.InscImobFisc); v != "" {
			inscricoes = append(inscricoes, v)
		}
	}
	inscricoes = uniqueStrings(inscricoes)

	return presentation.DadosImovelEspecial{
		CodigoIBGEMunicipioUF:  presentation.TracoSeVazio(p.combinarValoresComBarra(im.CMun, im.XMun, im.UF)),
		DataVencimento:         presentation.FormatarData(im.GLocacao.DVencOrig),
		PercentualCopropr:      presentation.FormatarPercentual(im.GLocacao.PCopropr),
		ValorTotalOperacao:     presentation.FormatarValorMonetarioOuTraco(im.GLocacao.VTotOper),
		ValorDescontoIncondTot: presentation.FormatarValorMonetarioOuTraco(im.GLocacao.VDescIncondTot),
		ValorDescontoCondTot:   presentation.FormatarValorMonetarioOuTraco(im.GLocacao.VDescCondTot),
		CIBEnderecos:           presentation.TracoSeVazio(strings.Join(cibParts, " | ")),
		InscricoesImobiliarias: presentation.TracoSeVazio(strings.Join(inscricoes, " | ")),
	}
}

func (p *ServicoApresentacaoDanfse) montarCondominiosEspecial(conds []models.Condominio) presentation.DadosCondominioEspecial {
	var data string
	var tiposCob, descCob, valCob []string
	var tiposDesc, descDesc, valDesc []string
	for _, c := range conds {
		if data == "" {
			data = presentation.FormatarData(c.DVencOrig)
		}
		for _, cob := range c.GCobranca {
			if len(tiposCob) >= 5 {
				break
			}
			tiposCob = append(tiposCob, presentation.TracoSeVazio(cob.TpCobranca))
			descCob = append(descCob, presentation.TracoSeVazio(cob.XTpCobranca))
			valCob = append(valCob, presentation.FormatarValorMonetarioOuTraco(cob.VCobranca))
		}
		for _, des := range c.GDesconto {
			if len(tiposDesc) >= 5 {
				break
			}
			tiposDesc = append(tiposDesc, presentation.TracoSeVazio(des.TpDesconto))
			descDesc = append(descDesc, presentation.TracoSeVazio(des.XTpDesconto))
			valDesc = append(valDesc, presentation.FormatarValorMonetarioOuTraco(des.VDesconto))
		}
	}
	totalCobrancas := 0
	totalDescontos := 0
	for _, c := range conds {
		totalCobrancas += len(c.GCobranca)
		totalDescontos += len(c.GDesconto)
	}
	if totalCobrancas > 5 {
		tiposCob = append(tiposCob, "(...)")
	}
	if totalDescontos > 5 {
		tiposDesc = append(tiposDesc, "(...)")
	}
	if data == "" {
		data = "-"
	}
	return presentation.DadosCondominioEspecial{
		DataVencimento:     data,
		TiposCobranca:      presentation.TracoSeVazio(strings.Join(tiposCob, " | ")),
		DescricoesCobranca: presentation.TracoSeVazio(strings.Join(descCob, " | ")),
		ValoresCobranca:    presentation.TracoSeVazio(strings.Join(valCob, " | ")),
		TiposDesconto:      presentation.TracoSeVazio(strings.Join(tiposDesc, " | ")),
		DescricoesDesconto: presentation.TracoSeVazio(strings.Join(descDesc, " | ")),
		ValoresDesconto:    presentation.TracoSeVazio(strings.Join(valDesc, " | ")),
	}
}

func uniqueNonEmpty(v string) []string {
	if v == "" {
		return nil
	}
	return []string{v}
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range values {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}
