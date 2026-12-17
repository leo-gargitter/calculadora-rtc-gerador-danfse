package service

import (
	"context"
	"strings"
	"testing"

	"danfse-service/internal/domain/enums"
)

func xmlDanfseEspecial() []byte {
	return []byte(`<NFSe versao="1.01">
		<infNFSe Id="NFS35503082262626262000113000000000010326110000001035">
			<xLocPrestacao>São Paulo</xLocPrestacao>
			<xNBS>Serviços de consultoria</xNBS>
			<nNFSe>103</nNFSe>
			<xTribNac>Assessoria ou consultoria de qualquer natureza</xTribNac>
			<ambGer>2</ambGer>
			<cStat>100</cStat>
			<dhProc>2026-11-25T10:15:00-03:00</dhProc>
			<emit><CNPJ>62626262000113</CNPJ><IM>12345</IM><xNome>FORNECEDORA LTDA</xNome>
				<enderNac><xLgr>RUA A</xLgr><nro>100</nro><xBairro>CENTRO</xBairro><cMun>3550308</cMun><UF>SP</UF><CEP>01001000</CEP></enderNac>
				<fone>1231230000</fone><email>fiscal@prestadora.example</email></emit>
			<valores><vBC>8975.00</vBC><vTotalRet>30.00</vTotalRet><vLiq>9750.00</vLiq></valores>
			<IBSCBS>
				<cLocalidadeIncid>3550308</cLocalidadeIncid><xLocalidadeIncid>São Paulo</xLocalidadeIncid><uf>SP</uf>
				<valores><vBC>8975.00</vBC><vCalcAjusteBCIBSCBS>400.00</vCalcAjusteBCIBSCBS><vReceitaBrutaSN>120000.00</vReceitaBrutaSN>
					<uf><pIBSUF>0.10</pIBSUF><pAliqEfetUF>0.10</pAliqEfetUF></uf>
					<mun><pIBSMun>0.00</pIBSMun><pAliqEfetMun>0.00</pAliqEfetMun></mun>
					<fed><pCBS>0.90</pCBS><pAliqEfetCBS>0.90</pAliqEfetCBS></fed></valores>
				<totCIBS><vTotNF>9839.76</vTotNF>
					<gIBS><vIBSTot>8.98</vIBSTot><gIBSUFTot><vIBSUF>8.98</vIBSUF></gIBSUFTot><gIBSMunTot><vIBSMun>0.00</vIBSMun></gIBSMunTot></gIBS>
					<gCBS><vCBS>80.78</vCBS></gCBS>
					<gTribSN><pIBSSN>1.50</pIBSSN><vIBSSN>1800.00</vIBSSN><pCBSSN>0.90</pCBSSN><vCBSSN>1080.00</vCBSSN></gTribSN>
				</totCIBS>
			</IBSCBS>
			<DPS versao="1.01"><infDPS>
				<tpAmb>2</tpAmb><dhEmi>2026-11-25T09:30:00-03:00</dhEmi><serie>00001</serie><nDPS>103</nDPS><dCompet>2026-11-25</dCompet><tpEmit>1</tpEmit><finNFSe>0</finNFSe><cLocEmi>3550308</cLocEmi>
				<prest><CNPJ>62626262000113</CNPJ><xNome>FORNECEDORA LTDA</xNome><fone>1231230000</fone><email>fiscal@prestadora.example</email>
					<end><endNac><cMun>3550308</cMun><CEP>01001000</CEP></endNac><xLgr>RUA A</xLgr><nro>100</nro><xBairro>CENTRO</xBairro></end>
					<regTrib><opSimpNac>2</opSimpNac><regApTribSN>1</regApTribSN><regApIBSCBSSN>1</regApIBSCBSSN></regTrib></prest>
				<toma><CNPJ>51515151000113</CNPJ><xNome>ADQUIRENTE LTDA</xNome><end><endNac><cMun>3550308</cMun><CEP>01001000</CEP></endNac><xLgr>AV B</xLgr><nro>200</nro><xBairro>SE</xBairro></end></toma>
				<indDest>1</indDest>
				<dest><CNPJ>84848484000113</CNPJ><xNome>DESTINATARIO LTDA</xNome><end><endNac><cMun>3550308</cMun><CEP>04010000</CEP></endNac><xLgr>RUA C</xLgr><nro>400</nro><xBairro>VM</xBairro></end></dest>
				<interm><CNPJ>73737373000113</CNPJ><xNome>INTERMEDIARIO LTDA</xNome><end><endNac><cMun>3550308</cMun><CEP>01310200</CEP></endNac><xLgr>RUA D</xLgr><nro>300</nro><xBairro>BV</xBairro></end></interm>
				<serv><locPrest><cLocPrestacao>3550308</cLocPrestacao><cPaisPrestacao>BR</cPaisPrestacao></locPrest>
					<cServ><cTribNac>170101</cTribNac><cNBS>118062000</cNBS><xDescServ>Consultoria sobre reforma</xDescServ><cAtvSN>07</cAtvSN></cServ></serv>
				<valores><vServPrest><vServ>10000.00</vServ></vServPrest>
					<vDescCondIncond><vDescIncond>100.00</vDescIncond><vDescCond>50.00</vDescCond></vDescCondIncond>
					<trib><tribMun><tribISSQN>1</tribISSQN><tpRetISSQN>1</tpRetISSQN></tribMun>
						<tribFed><piscofins><vBCPisCofins>10000.00</vBCPisCofins><vPis>65.00</vPis><vCofins>300.00</vCofins><tpRetPisCofins>2</tpRetPisCofins></piscofins><vRetIRRF>10.00</vRetIRRF><vRetCP>20.00</vRetCP><vRetCSLL>30.00</vRetCSLL></tribFed>
						<totTrib><vTotTrib><vTotTribFed>100.00</vTotTribFed><vTotTribEst>0.00</vTotTribEst><vTotTribMun>10.00</vTotTribMun></vTotTrib></totTrib></trib></valores>
				<IBSCBS><cIndOp>100301</cIndOp>
					<valores><trib><CST>000</CST><cClassTrib>000001</cClassTrib></trib></valores>
					<totCIBS><vTotNF>9839.76</vTotNF><gIBS><vIBSTot>8.98</vIBSTot></gIBS><gCBS><vCBS>80.78</vCBS></gCBS></totCIBS>
					<imovel><cMun>3550308</cMun><gLocacao><dVencOrig>2026-12-10</dVencOrig><pCopropr>50.00</pCopropr><vTotOper>10000.00</vTotOper><vDescIncondTot>100.00</vDescIncondTot><vDescCondTot>50.00</vDescCondTot></gLocacao>
						<gUnidImob><cCIB>123456</cCIB><inscImobFisc>98765</inscImobFisc><end><xLgr>RUA IMOVEL</xLgr><nro>10</nro><xBairro>CENTRO</xBairro><CEP>01001000</CEP></end></gUnidImob></imovel>
					<bensMoveis><bemMovel><cNCMBemMovel>84713012</cNCMBemMovel><xNCMBemMovel>Notebook</xNCMBemMovel><qtdNCMBemMovel>2</qtdNCMBemMovel></bemMovel></bensMoveis>
					<condominios><dVencOrig>2026-12-15</dVencOrig><gCobranca><tpCobranca>1</tpCobranca><xTpCobranca>Cota ordinaria</xTpCobranca><vCobranca>500.00</vCobranca></gCobranca><gDesconto><tpDesconto>1</tpDesconto><xTpDesconto>Pontualidade</xTpDesconto><vDesconto>10.00</vDesconto></gDesconto></condominios>
				</IBSCBS>
			</infDPS></DPS>
		</infNFSe>
	</NFSe>`)
}

func TestNotaEhDanfseEspecial(t *testing.T) {
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlDanfseEspecial(), enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	if !notaEhDanfseEspecial(nota) {
		t.Fatal("nota com imóvel/bens/condomínios deveria ser DANFSe Especial")
	}
	normal := []byte(`<NFSe><infNFSe Id="NFS1"><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest></infDPS></DPS></infNFSe></NFSe>`)
	notaNormal, err := preparador.Executar(context.Background(), normal, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	if notaEhDanfseEspecial(notaNormal) {
		t.Fatal("nota sem grupos do Especial não deveria ser DANFSe Especial")
	}
}

func TestApresentadorDanfse_DanfseEspecialCamposSecao3(t *testing.T) {
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlDanfseEspecial(), enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	doc := NovoServicoApresentacaoDanfse().Apresentar(nota)
	if doc.Especial == nil {
		t.Fatal("documento Especial não montado")
	}
	esp := doc.Especial
	if esp.Operacao.CodigoTributacaoNacional != "17.01.01" {
		t.Errorf("código tributação: %q", esp.Operacao.CodigoTributacaoNacional)
	}
	if esp.Operacao.CodigoNBS != "1.1806.20.00" {
		t.Errorf("código NBS: %q", esp.Operacao.CodigoNBS)
	}
	if esp.Operacao.DescricaoTributacaoNacional == "-" || esp.Operacao.DescricaoNBS != "Serviços de consultoria" {
		t.Errorf("descrições da operação: %+v", esp.Operacao)
	}
	if !strings.Contains(strings.ToUpper(esp.Operacao.CodigoAtividadeSN), "ANEXO III") {
		t.Errorf("cAtvSN sem descrição: %q", esp.Operacao.CodigoAtividadeSN)
	}
	if len(esp.Imoveis) != 1 {
		t.Fatalf("imóveis: %d", len(esp.Imoveis))
	}
	im := esp.Imoveis[0]
	if im.PercentualCopropr != "50,00%" || im.ValorTotalOperacao != "R$ 10.000,00" || im.DataVencimento != "10/12/2026" {
		t.Errorf("imóvel: %+v", im)
	}
	if !strings.Contains(im.CIBEnderecos, "123456") || !strings.Contains(im.CIBEnderecos, "RUA IMOVEL") || im.InscricoesImobiliarias != "98765" {
		t.Errorf("CIB/inscrição: %+v", im)
	}
	if len(esp.BensMoveis) != 1 || esp.BensMoveis[0].CodigoNCM != "84713012" || esp.BensMoveis[0].Descricao != "Notebook" {
		t.Errorf("bens móveis: %+v", esp.BensMoveis)
	}
	if len(esp.Condominios) != 1 {
		t.Fatalf("condomínios: %d", len(esp.Condominios))
	}
	cond := esp.Condominios[0]
	if cond.DataVencimento != "15/12/2026" || cond.ValoresCobranca != "R$ 500,00" || cond.ValoresDesconto != "R$ 10,00" {
		t.Errorf("condomínio: %+v", cond)
	}
	if esp.ValorTotal.ValorOperacao != "R$ 10.000,00" || esp.ValorTotal.TotalIBSCBS != "R$ 89,76" || esp.ValorTotal.ValorLiquidoIBSCBS != "R$ 9.839,76" {
		t.Errorf("valor total: %+v", esp.ValorTotal)
	}
	if !esp.SimplesVisivel || esp.ReceitaBrutaSN != "R$ 120.000,00" || esp.AliquotaIBSSN != "1,50%" || esp.ValorIBSSN != "R$ 1.800,00" || esp.AliquotaCBSSN != "0,90%" || esp.ValorCBSSN != "R$ 1.080,00" {
		t.Errorf("simples nacional: %+v", esp)
	}
	if doc.Partes.Emitente.Titulo != "FORNECEDOR" || doc.Partes.Tomador.Titulo != "ADQUIRENTE" {
		t.Errorf("títulos especiais: %q / %q", doc.Partes.Emitente.Titulo, doc.Partes.Tomador.Titulo)
	}
	if !strings.Contains(strings.ToUpper(doc.Partes.Emitente.RegimeApuracaoIBS), "IBS E CBS APURADOS PELO SN") {
		t.Errorf("regApIBSCBSSN não mapeado: %q", doc.Partes.Emitente.RegimeApuracaoIBS)
	}
	if !doc.Partes.Destinatario.Visivel || doc.Partes.Destinatario.Nome != "DESTINATARIO LTDA" {
		t.Errorf("destinatário direto em infDPS não usado: %+v", doc.Partes.Destinatario)
	}
}

func TestApresentadorDanfse_EspecialSimplesNoXmlEmValores(t *testing.T) {
	xml := strings.Replace(string(xmlDanfseEspecial()),
		`<vReceitaBrutaSN>120000.00</vReceitaBrutaSN>`,
		`<vReceitaBrutaSN>120000.00</vReceitaBrutaSN><pIBSSN>1.50</pIBSSN><vIBSSN>1800.00</vIBSSN><pCBSSN>0.90</pCBSSN><vCBSSN>1080.00</vCBSSN>`, 1)
	xml = strings.Replace(xml,
		`<gTribSN><pIBSSN>1.50</pIBSSN><vIBSSN>1800.00</vIBSSN><pCBSSN>0.90</pCBSSN><vCBSSN>1080.00</vCBSSN></gTribSN>`,
		``, 1)
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), []byte(xml), enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	doc := NovoServicoApresentacaoDanfse().Apresentar(nota)
	if doc.Especial == nil {
		t.Fatal("documento Especial não montado")
	}
	if doc.Especial.AliquotaIBSSN != "1,50%" || doc.Especial.ValorIBSSN != "R$ 1.800,00" ||
		doc.Especial.AliquotaCBSSN != "0,90%" || doc.Especial.ValorCBSSN != "R$ 1.080,00" {
		t.Errorf("fallback de IBSCBS/valores não aplicado: %+v", doc.Especial)
	}
}

func TestApresentadorDanfse_EspecialSupressoesEOpSimpNac(t *testing.T) {
	xml := `<NFSe><infNFSe Id="NFS1"><DPS><infDPS>
		<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
		<indDest>0</indDest>
		<IBSCBS><imovel><gLocacao><pCopropr>10.00</pCopropr></gLocacao></imovel></IBSCBS>
	</infDPS></DPS></infNFSe></NFSe>`
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), []byte(xml), enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	doc := NovoServicoApresentacaoDanfse().Apresentar(nota)
	if doc.Especial == nil {
		t.Fatal("documento Especial não montado")
	}
	if doc.Especial.SimplesVisivel {
		t.Fatal("opSimpNac=1 deveria suprimir o bloco Simples Nacional")
	}
	if doc.Partes.Tomador.Visivel || !strings.Contains(doc.Partes.Tomador.MensagemSupressao, "TOMADOR/ADQUIRENTE") {
		t.Errorf("supressão do adquirente: %+v", doc.Partes.Tomador)
	}
	if doc.Partes.Destinatario.Visivel || !strings.Contains(doc.Partes.Destinatario.MensagemSupressao, "PRÓPRIO TOMADOR") {
		t.Errorf("indDest=0 deveria indicar destinatário igual ao tomador: %+v", doc.Partes.Destinatario)
	}
	if doc.Partes.Intermediario.Visivel || !strings.Contains(doc.Partes.Intermediario.MensagemSupressao, "INTERMEDIÁRIO") {
		t.Errorf("supressão do intermediário: %+v", doc.Partes.Intermediario)
	}
}

func TestApresentadorDanfse_EspecialLimitesRegistrosComReticencias(t *testing.T) {
	var imoveis, cobrancas, descontos, bens strings.Builder
	for i := 0; i < 6; i++ {
		imoveis.WriteString("<imovel><gLocacao><vTotOper>100.00</vTotOper></gLocacao></imovel>")
		cobrancas.WriteString("<gCobranca><vCobranca>10.00</vCobranca></gCobranca>")
		descontos.WriteString("<gDesconto><vDesconto>1.00</vDesconto></gDesconto>")
	}
	for i := 0; i < 11; i++ {
		bens.WriteString("<bemMovel><xNCMBemMovel>Bem</xNCMBemMovel></bemMovel>")
	}
	xml := `<NFSe><infNFSe Id="NFS1"><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest><IBSCBS>` +
		imoveis.String() + `<bensMoveis>` + bens.String() + `</bensMoveis><condominios>` + cobrancas.String() + descontos.String() + `</condominios></IBSCBS></infDPS></DPS></infNFSe></NFSe>`
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), []byte(xml), enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	doc := NovoServicoApresentacaoDanfse().Apresentar(nota)
	if doc.Especial == nil {
		t.Fatal("documento Especial não montado")
	}
	if len(doc.Especial.Imoveis) != 5 || !doc.Especial.TemMaisImoveis {
		t.Fatalf("imóveis deveriam ser limitados a 5 com (...): %d, temMais=%v", len(doc.Especial.Imoveis), doc.Especial.TemMaisImoveis)
	}
	all := ""
	if len(doc.Especial.BensMoveis) == 0 {
		t.Fatal("bens móveis não montados")
	}
	all += doc.Especial.BensMoveis[len(doc.Especial.BensMoveis)-1].Descricao
	if len(doc.Especial.Condominios) > 0 {
		all += doc.Especial.Condominios[0].TiposCobranca + doc.Especial.Condominios[0].TiposDesconto
	}
	if !strings.Contains(all, "(...)") {
		t.Fatalf("limites de registros deveriam indicar (...): %q", all)
	}
}

func TestServicoPreparacaoDanfseEnriqueceMunicipioDoDestinatario(t *testing.T) {
	xml := `<NFSe><infNFSe Id="NFS1"><DPS><infDPS>
		<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
		<dest><CNPJ>84848484000113</CNPJ><xNome>DESTINATARIO LTDA</xNome><end><endNac><cMun>3550308</cMun><CEP>04010000</CEP></endNac><xLgr>RUA C</xLgr><nro>400</nro><xBairro>VM</xBairro></end></dest>
		<IBSCBS><imovel><gLocacao><vTotOper>100.00</vTotOper></gLocacao></imovel></IBSCBS>
	</infDPS></DPS></infNFSe></NFSe>`
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), []byte(xml), enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	dest := nota.InfNFSe.DPS.InfDPS.Dest
	if dest == nil || dest.End == nil || dest.End.EndNac == nil {
		t.Fatal("destinatário ausente no modelo preparado")
	}
	if dest.End.EndNac.XMun != "São Paulo" || dest.End.EndNac.UF != "SP" {
		t.Fatalf("município/UF do destinatário não enriquecidos: %+v", dest.End.EndNac)
	}
	doc := NovoServicoApresentacaoDanfse().Apresentar(nota)
	if doc.Partes.Destinatario.MunicipioUF != "São Paulo / SP" {
		t.Fatalf("município/UF do destinatário não impressos: %q", doc.Partes.Destinatario.MunicipioUF)
	}
}

func TestApresentadorDanfse_EspecialDescricaoNBSVemDeInfNFSe(t *testing.T) {
	xml := `<NFSe><infNFSe Id="NFS1">
		<xNBS>Serviços corretos de consultoria</xNBS>
		<DPS><infDPS>
			<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
			<serv><cServ><cTribNac>170101</cTribNac><cNBS>118062000</cNBS><xNBS>valor indevido em cServ</xNBS></cServ></serv>
			<IBSCBS><imovel><gLocacao><vTotOper>100.00</vTotOper></gLocacao></imovel></IBSCBS>
		</infDPS></DPS>
	</infNFSe></NFSe>`
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), []byte(xml), enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	doc := NovoServicoApresentacaoDanfse().Apresentar(nota)
	if doc.Especial == nil {
		t.Fatal("documento Especial não montado")
	}
	if doc.Especial.Operacao.DescricaoNBS != "Serviços corretos de consultoria" {
		t.Fatalf("xNBS deve vir de infNFSe/xNBS, obtido %q", doc.Especial.Operacao.DescricaoNBS)
	}
}
