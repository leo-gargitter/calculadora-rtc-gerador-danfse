package service

import (
	"strings"
	"testing"

	"danfse-service/internal/domain/models"
)

func TestApresentadorDanfse_VersaoDANFSePorNT(t *testing.T) {
	p := NovoServicoApresentacaoDanfse()

	nt102 := models.NFSe{
		InfNFSe: models.InfNFSe{
			DPS: models.DPS{InfDPS: models.InfDPS{}},
		},
	}
	if got := p.Apresentar(nt102).Cabecalho.VersaoDANFSe; got != "DANFSe v2.0" {
		t.Fatalf("versão NT 1.02: esperado %q, obteve %q", "DANFSe v2.0", got)
	}

	nt103 := models.NFSe{
		InfNFSe: models.InfNFSe{
			IBSCBS: &models.IBSCBS{
				Valores: models.ValoresIBSCBSResp{VReceitaBrutaSN: 120000},
			},
			DPS: models.DPS{InfDPS: models.InfDPS{}},
		},
	}
	if got := p.Apresentar(nt103).Cabecalho.VersaoDANFSe; got != "DANFSe v2.1" {
		t.Fatalf("versão NT 1.03: esperado %q, obteve %q", "DANFSe v2.1", got)
	}
}

func TestApresentadorDanfse_TotalAjustesNaoIncluiAjusteIBSCBS(t *testing.T) {
	p := NovoServicoApresentacaoDanfse()
	nota := models.NFSe{
		InfNFSe: models.InfNFSe{
			Valores: models.Valores{VCalcAjusteBCISSQN: 1900},
			IBSCBS: &models.IBSCBS{
				Valores: models.ValoresIBSCBSResp{VCalcAjusteBCIBSCBS: 400},
			},
			DPS: models.DPS{InfDPS: models.InfDPS{
				Valores: models.ValoresDPS{
					Trib: models.Trib{TribMun: &models.TribMun{TribISSQN: 1}},
				},
			}},
		},
	}
	doc := p.Apresentar(nota)
	if doc.Tributacoes.Municipal.TotalDeducoes != "R$ 1.900,00" {
		t.Fatalf("Total de Ajustes (ajuste IBS/CBS não deve entrar): esperado %q, obteve %q", "R$ 1.900,00", doc.Tributacoes.Municipal.TotalDeducoes)
	}
}

func TestApresentadorDanfse_DetalhesAjustesENFSeNosComplementares(t *testing.T) {
	p := NovoServicoApresentacaoDanfse()
	nota := models.NFSe{
		ExibicaoCompl: "Informação complementar do contribuinte",
		InfNFSe: models.InfNFSe{
			NDFSe: "900103",
			Valores: models.Valores{
				VCalcAjusteBCISSQN: 1900,
			},
			IBSCBS: &models.IBSCBS{
				Valores: models.ValoresIBSCBSResp{VCalcAjusteBCIBSCBS: 400},
			},
			DPS: models.DPS{InfDPS: models.InfDPS{
				Valores: models.ValoresDPS{
					VAjusteBC: models.VAjusteBC{
						Documentos: models.DocumentosAjusteBC{
							DocAjusteBC: []models.DocAjusteBC{{
								TpAjusteBC:   "2",
								VTotDoc:      2000,
								VAjusteAplic: 1500,
								DtEmiDoc:     "2026-11-20",
								DocOutro:     models.DocOutroAjuste{NDoc: "NF 1234", XDoc: "Materiais aplicados"},
								Fornec:       models.FornecedorDoc{CNPJ: "12ABC34501DE35", XNome: "FORNECEDORA SINTETICA"},
							}},
						},
					},
					Trib: models.Trib{TribFed: &models.TribFed{
						PisCofins: &models.PisCofins{
							CST:         "01",
							PAliqPis:    0.65,
							PAliqCofins: 3.00,
						},
					}},
				},
			}},
		},
	}
	doc := p.Apresentar(nota)
	conteudo := doc.InformacoesComplementares.Conteudo
	for _, esperado := range []string{
		"Informação complementar do contribuinte",
		"Nº DFSe: 900103",
		"Ajustes da Base de Cálculo ISSQN: R$ 1.900,00",
		"Ajustes da Base de Cálculo IBS/CBS: R$ 400,00",
		"valor do documento R$ 2.000,00",
		"valor aplicado R$ 1.500,00",
		"emissão 20/11/2026",
		"12ABC34501DE35",
		"alíquota PIS 0,65%",
		"alíquota COFINS 3,00%",
	} {
		if !strings.Contains(conteudo, esperado) {
			t.Errorf("complementares sem %q: %s", esperado, conteudo)
		}
	}
	for _, proibido := range []string{
		"vCalcAjusteBCISSQN", "vCalcAjusteBCIBSCBS", "vTotDoc", "vAjusteAplic", "tpAjusteBC", "pAliqPis", "pAliqCofins",
	} {
		if strings.Contains(conteudo, proibido) {
			t.Errorf("complementares não podem expor nome interno de campo %q: %s", proibido, conteudo)
		}
	}
}

func TestApresentadorDanfse_AjustesVaziosNaoInventamLinhas(t *testing.T) {
	p := NovoServicoApresentacaoDanfse()
	nota := models.NFSe{
		ExibicaoCompl: "Informação complementar do contribuinte",
		InfNFSe: models.InfNFSe{
			DPS: models.DPS{InfDPS: models.InfDPS{
				Valores: models.ValoresDPS{
					VAjusteBC: models.VAjusteBC{
						Documentos: models.DocumentosAjusteBC{
							DocAjusteBC: []models.DocAjusteBC{{}},
						},
					},
					Trib: models.Trib{TribFed: &models.TribFed{PisCofins: &models.PisCofins{}}},
				},
			}},
		},
	}
	conteudo := p.Apresentar(nota).InformacoesComplementares.Conteudo
	if conteudo != nota.ExibicaoCompl {
		t.Fatalf("complementares sem dados de ajuste deveriam permanecer inalteradas: esperado %q, obteve %q", nota.ExibicaoCompl, conteudo)
	}
	for _, inventado := range []string{"Nº DFSe", "tipo -", "valor do documento", "valor aplicado", "Documento de Ajuste", "PIS/COFINS"} {
		if strings.Contains(conteudo, inventado) {
			t.Errorf("complementares inventaram linha/campo %q: %s", inventado, conteudo)
		}
	}

	nota.InfNFSe.DPS.InfDPS.Valores.VAjusteBC.Documentos.DocAjusteBC = []models.DocAjusteBC{
		{},
		{TpAjusteBC: "2", VTotDoc: 2000, VAjusteAplic: 1500},
	}
	conteudo = p.Apresentar(nota).InformacoesComplementares.Conteudo
	if strings.Contains(conteudo, "Documento de Ajuste da Base de Cálculo 2") {
		t.Fatalf("documento vazio não deveria ocupar a numeração: %s", conteudo)
	}
	if !strings.Contains(conteudo, "Documento de Ajuste da Base de Cálculo 1: tipo 2; valor do documento R$ 2.000,00; valor aplicado R$ 1.500,00") {
		t.Fatalf("documento com dados deveria ser impresso uma única vez: %s", conteudo)
	}
}
