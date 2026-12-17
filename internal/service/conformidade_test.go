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

func TestApresentadorDanfse_TotalAjustesIncluiAjusteIBSCBS(t *testing.T) {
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
	if doc.Tributacoes.Municipal.TotalDeducoes != "R$ 2.300,00" {
		t.Fatalf("Total de Ajustes: esperado %q, obteve %q", "R$ 2.300,00", doc.Tributacoes.Municipal.TotalDeducoes)
	}
}

func TestApresentadorDanfse_DetalhesConformidade(t *testing.T) {
	p := NovoServicoApresentacaoDanfse()
	nota := models.NFSe{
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
		"Nº DFSe: 900103",
		"vCalcAjusteBCISSQN: R$ 1.900,00",
		"vCalcAjusteBCIBSCBS: R$ 400,00",
		"vTotDoc R$ 2.000,00",
		"vAjusteAplic R$ 1.500,00",
		"dtEmiDoc 20/11/2026",
		"12ABC34501DE35",
		"pAliqPis 0,65%",
		"pAliqCofins 3,00%",
	} {
		if !strings.Contains(conteudo, esperado) {
			t.Errorf("complementares sem %q: %s", esperado, conteudo)
		}
	}
}
