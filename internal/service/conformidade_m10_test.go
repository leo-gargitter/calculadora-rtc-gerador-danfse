package service

import (
	"strings"
	"testing"

	"danfse-service/internal/domain/models"
)

func TestApresentadorDanfse_SemExibicaoComplTrazAjustesLegiveisSemNomesInternos(t *testing.T) {
	p := NovoServicoApresentacaoDanfse()
	nota := models.NFSe{
		InfNFSe: models.InfNFSe{
			NDFSe:   "900103",
			Valores: models.Valores{VCalcAjusteBCISSQN: 1900},
			DPS: models.DPS{InfDPS: models.InfDPS{
				Valores: models.ValoresDPS{
					VAjusteBC: models.VAjusteBC{
						Documentos: models.DocumentosAjusteBC{
							DocAjusteBC: []models.DocAjusteBC{{
								TpAjusteBC:   "2",
								VTotDoc:      2000,
								VAjusteAplic: 1500,
							}},
						},
					},
				},
			}},
		},
	}
	conteudo := p.Apresentar(nota).InformacoesComplementares.Conteudo
	for _, esperado := range []string{
		"Nº DFSe: 900103",
		"Ajustes da Base de Cálculo ISSQN: R$ 1.900,00",
		"Documento de Ajuste da Base de Cálculo 1: tipo 2; valor do documento R$ 2.000,00; valor aplicado R$ 1.500,00",
	} {
		if !strings.Contains(conteudo, esperado) {
			t.Errorf("complementares sem ExibicaoCompl deveriam conter %q: %s", esperado, conteudo)
		}
	}
	for _, proibido := range []string{
		"vCalcAjusteBCISSQN", "vCalcAjusteBCIBSCBS", "tpAjusteBC", "vTotDoc", "vAjusteAplic", "pAliqPis", "pAliqCofins",
	} {
		if strings.Contains(conteudo, proibido) {
			t.Errorf("complementares sem ExibicaoCompl expõem nome interno %q: %s", proibido, conteudo)
		}
	}
}
