package presentation

import "strings"

var mapaRegimeApuracaoIBSCBSSN = map[string]string{
	"1": "IBS e CBS apurados pelo SN",
	"2": "CBS apurada pelo SN e IBS apurado pelo regime regular",
	"3": "IBS e CBS apurados pelo regime regular",
}

var mapaAtividadeSimplesNacional = map[string]string{
	"07": "Prestação de serviços, cessão de direitos, de uso ou de espaço com incidência do ISS, tributados exclusivamente pelo Anexo III",
	"08": "Prestação de serviços contábeis autorizados a pagar o ISS em valor fixo em guia do Município - Anexo III",
	"09": "Prestação de serviços - Sujeitos ao Fator R - Anexo III ou V",
	"10": "Prestação de serviços de transporte municipal rodoviário, metroviário, ferroviário e aquaviário de passageiros relacionados no subitem 16.01 da lista anexa à LC 116/2003 - Anexo III",
	"11": "Locação de bens móveis e operações com serviços, bens imateriais e direitos, inclusive com bens imóveis, sem incidência de ISS - Anexo III",
	"12": "Prestação de serviços da área da construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo III",
	"13": "Prestação de serviços da área da construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo IV",
	"14": "Prestação de serviços - Anexo IV",
	"90": "Operações não tributadas",
	"99": "Operações não tributadas",
}

// MapearRegimeApuracaoIBSCBSSN retorna a descrição do código regApIBSCBSSN.
func MapearRegimeApuracaoIBSCBSSN(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "-"
	}
	if v, ok := mapaRegimeApuracaoIBSCBSSN[s]; ok {
		return v
	}
	return s
}

// MapearAtividadeSimplesNacional retorna a descrição do código cAtvSN.
func MapearAtividadeSimplesNacional(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "-"
	}
	if len(s) == 1 {
		s = "0" + s
	}
	if v, ok := mapaAtividadeSimplesNacional[s]; ok {
		return v
	}
	return s
}
