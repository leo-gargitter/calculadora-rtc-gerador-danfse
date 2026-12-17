package presentation

// DadosOperacaoFornecimento contém os campos do bloco 3.1.1 do DANFSe Especial.
type DadosOperacaoFornecimento struct {
	CodigoTributacaoNacional    string
	CodigoNBS                   string
	LocalPrestacaoUF            string
	DescricaoTributacaoNacional string
	DescricaoNBS                string
	CodigoAtividadeSN           string
	DescricaoOperacao           string
}

// DadosImovelEspecial contém um registro do bloco 3.1.2 do DANFSe Especial.
type DadosImovelEspecial struct {
	CodigoIBGEMunicipioUF  string
	DataVencimento         string
	PercentualCopropr      string
	ValorTotalOperacao     string
	ValorDescontoIncondTot string
	ValorDescontoCondTot   string
	CIBEnderecos           string
	InscricoesImobiliarias string
}

// DadosBemMovelEspecial contém um registro do bloco 3.1.3 do DANFSe Especial.
type DadosBemMovelEspecial struct {
	CodigoNCM  string
	Descricao  string
	Quantidade string
}

// DadosCondominioEspecial contém os dados do bloco 3.1.4 do DANFSe Especial.
type DadosCondominioEspecial struct {
	DataVencimento     string
	TiposCobranca      string
	DescricoesCobranca string
	ValoresCobranca    string
	TiposDesconto      string
	DescricoesDesconto string
	ValoresDesconto    string
}

// DadosValorTotalEspecial contém os campos do bloco 3.1.5 do DANFSe Especial.
type DadosValorTotalEspecial struct {
	ValorOperacao          string
	DescontoIncond         string
	DescontoCond           string
	TotalRetencoesFederais string
	ValorLiquido           string
	TotalIBSCBS            string
	ValorLiquidoIBSCBS     string
}

// DadosEspecial contém os blocos adicionais do DANFSe Especial (NT 008 v1.03,
// seção 3 e Anexo II). Quando presente no documento, o renderer emite o modelo
// especial em vez do DANFSe Padrão.
type DadosEspecial struct {
	Operacao       DadosOperacaoFornecimento
	Imoveis        []DadosImovelEspecial
	TemMaisImoveis bool
	TemBensMoveis  bool
	BensMoveis     []DadosBemMovelEspecial
	Condominios    []DadosCondominioEspecial
	ValorTotal     DadosValorTotalEspecial
	SimplesVisivel bool
	ReceitaBrutaSN string
	AliquotaIBSSN  string
	ValorIBSSN     string
	AliquotaCBSSN  string
	ValorCBSSN     string
}
