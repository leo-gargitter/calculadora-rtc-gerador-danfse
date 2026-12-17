package service

import (
	"context"
	"danfse-service/internal/domain/enums"
	"danfse-service/internal/domain/localidade"
	"danfse-service/internal/domain/models"
	"fmt"
	"strings"
	"testing"
)

var stubResolverMunicipio = func(codigo int) (nome, uf string, encontrado bool, err error) {
	return "São Paulo", "SP", true, nil
}

func TestServicoPreparacaoDanfsePreservaTextoComplOriginal(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS123" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>1</nNFSe>
			<ambGer>1</ambGer>
			<cStat>100</cStat>
			<DPS>
				<infDPS>
					<nDPS>1</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico de Teste Completo</xDescServ></cServ>
						<infoCompl><xInfComp>Informacao complementar importante</xInfComp></infoCompl>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib><tribMun><tribISSQN>1</tribISSQN></tribMun></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	// TextoComplOriginal deve conter o texto completo antes de qualquer truncamento
	if nota.TextoComplOriginal == "" {
		t.Fatal("TextoComplOriginal não foi preenchido")
	}

	// Deve conter a informação complementar
	if !strings.Contains(nota.TextoComplOriginal, "Informacao complementar importante") {
		t.Fatalf("TextoComplOriginal deveria conter 'Informacao complementar importante', obteve: %q", nota.TextoComplOriginal)
	}
}

func TestServicoPreparacaoDanfseExibicaoDescServTruncada(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS123" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>1</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>1</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Um servico muito longo que deve ser truncado para caber na exibicao do DANFSe conforme as regras de layout</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	// ExibicaoDescServ deve ser truncada
	if nota.ExibicaoDescServ == "" {
		t.Fatal("ExibicaoDescServ não foi preenchido")
	}
}

func TestServicoPreparacaoDanfseQRCode(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS123" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>1</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>1</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(nota.InfNFSe.Qrcode, "https://www.nfse.gov.br/ConsultaPublica/") {
		t.Fatalf("QR code deveria conter URL oficial, obteve: %q", nota.InfNFSe.Qrcode)
	}
	// QR code deve conter a chave sem o prefixo NFS
	if !strings.Contains(nota.InfNFSe.Qrcode, "123") {
		t.Fatalf("QR code deveria conter a chave, obteve: %q", nota.InfNFSe.Qrcode)
	}
}

func TestServicoPreparacaoDanfseTpAmbHomologacao(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS456" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>2</nNFSe>
			<ambGer>2</ambGer>
			<DPS>
				<infDPS>
					<nDPS>2</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>2</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(nota.InfNFSe.Qrcode, "https://www.nfse.gov.br/ConsultaPublica/") {
		t.Fatalf("QR code deveria conter URL oficial, obteve: %q", nota.InfNFSe.Qrcode)
	}
}

func TestServicoPreparacaoDanfseVExclusoesReducoesBC(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS789" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>3</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>3</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<vDescCondIncond><vDescIncond>10</vDescIncond></vDescCondIncond>
						<trib><tribMun><tribISSQN>1</tribISSQN></tribMun></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores>
				<vLiq>100</vLiq>
				<vISSQN>5</vISSQN>
				<vCalcDR>3</vCalcDR>
			</valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	// VExclusoesReducoesBC = vDescIncond + vISSQN = 10 + 5 = 15 (vCalcDR não entra)
	if nota.VExclusoesReducoesBC != 15.0 {
		t.Fatalf("VExclusoesReducoesBC: esperado 15.0, obtido %f", nota.VExclusoesReducoesBC)
	}
}

func TestServicoPreparacaoDanfseXOutInfEmInfNFSe(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS789" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>3</nNFSe>
			<ambGer>1</ambGer>
			<xOutInf>TEXTO FICTICIO DA ADMINISTRACAO TRIBUTARIA MUNICIPAL</xOutInf>
			<DPS>
				<infDPS>
					<nDPS>3</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib><tribMun><tribISSQN>1</tribISSQN></tribMun></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(nota.TextoComplOriginal, "Inf. A. T. Mun.: TEXTO FICTICIO DA ADMINISTRACAO TRIBUTARIA MUNICIPAL") {
		t.Fatalf("TextoComplOriginal deveria conter xOutInf de NFSe/infNFSe, obteve: %q", nota.TextoComplOriginal)
	}
	if !strings.Contains(nota.ExibicaoCompl, "Inf. A. T. Mun.: TEXTO FICTICIO DA ADMINISTRACAO TRIBUTARIA MUNICIPAL") {
		t.Fatalf("ExibicaoCompl deveria conter xOutInf de NFSe/infNFSe, obteve: %q", nota.ExibicaoCompl)
	}
}

func TestServicoPreparacaoDanfseMarcaDagua(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS001" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>4</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>4</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)

	// VALIDA não tem marca d'água
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	if nota.MarcaDagua != "" {
		t.Fatalf("VALIDA deveria ter marca d'agua vazia, obteve %q", nota.MarcaDagua)
	}

	// SUBSTITUIDA tem marca d'água
	nota, err = preparador.Executar(context.Background(), xmlData, enums.SUBSTITUIDA)
	if err != nil {
		t.Fatal(err)
	}
	if nota.MarcaDagua != "SUBSTITUÍDA" {
		t.Fatalf("SUBSTITUIDA deveria ter marca d'agua 'SUBSTITUÍDA', obteve %q", nota.MarcaDagua)
	}

	// CANCELADA tem marca d'água
	nota, err = preparador.Executar(context.Background(), xmlData, enums.CANCELADA)
	if err != nil {
		t.Fatal(err)
	}
	if nota.MarcaDagua != "CANCELADA" {
		t.Fatalf("CANCELADA deveria ter marca d'agua 'CANCELADA', obteve %q", nota.MarcaDagua)
	}
}

func TestServicoPreparacaoDanfsePreservaCPaisPrestacao(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS003" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>6</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>6</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
						<locPrest><cLocPrestacao>3550308</cLocPrestacao><cPaisPrestacao>BR</cPaisPrestacao></locPrest>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	// CPaisPrestacao deve ser preservado (não substituído por "Brasil")
	if nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.CPaisPrestacao != "BR" {
		t.Fatalf("CPaisPrestacao deveria ser preservado como %q, obteve %q", "BR", nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.CPaisPrestacao)
	}
	// UF deve ser enriquecida
	if nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.UF != "SP" {
		t.Fatalf("LocPrest.UF deveria ser %q, obteve %q", "SP", nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.UF)
	}
}

func TestServicoPreparacaoDanfseCatalogoReal(t *testing.T) {
	localidades, err := localidade.Carregar()
	if err != nil {
		t.Fatalf("falha ao carregar catálogo: %v", err)
	}

	nome, uf, encontrado, err2 := localidades.BuscarMunicipio(3550308)
	if err2 != nil {
		t.Fatalf("erro ao buscar município 3550308: %v", err2)
	}
	if !encontrado {
		t.Fatal("município 3550308 deveria existir no catálogo")
	}
	if nome != "São Paulo" {
		t.Fatalf("nome esperado 'São Paulo', obteve %q", nome)
	}
	if uf != "SP" {
		t.Fatalf("UF esperada 'SP', obteve %q", uf)
	}

	resolver := func(codigo int) (nome, uf string, encontrado bool, err error) {
		return localidades.BuscarMunicipio(codigo)
	}

	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS900" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>10</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>10</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(resolver)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if nota.InfNFSe.Emit.EnderNac.XMun != "São Paulo" {
		t.Fatalf("XMun esperado 'São Paulo', obteve %q", nota.InfNFSe.Emit.EnderNac.XMun)
	}
	if nota.InfNFSe.Emit.EnderNac.UF != "SP" {
		t.Fatalf("UF esperada 'SP', obteve %q", nota.InfNFSe.Emit.EnderNac.UF)
	}
}

func TestServicoPreparacaoDanfse_ResolverMunicipio(t *testing.T) {
	const baseXML = `<NFSe versao="1.00">
		<infNFSe Id="NFS800" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>20</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>20</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`

	testes := []struct {
		name     string
		resolver func(codigo int) (nome, uf string, encontrado bool, err error)
		xmlData  []byte
		check    func(t *testing.T, nota models.NFSe)
	}{
		{
			name: "NaoEncontrado",
			resolver: func(codigo int) (nome, uf string, encontrado bool, err error) {
				return "", "", false, nil
			},
			xmlData: []byte(baseXML),
			check: func(t *testing.T, nota models.NFSe) {
				if nota.InfNFSe.Emit.EnderNac.XMun != "" {
					t.Fatalf("XMun deveria permanecer vazio, obteve %q", nota.InfNFSe.Emit.EnderNac.XMun)
				}
				if nota.InfNFSe.Emit.EnderNac.UF != "" {
					t.Fatalf("UF deveria permanecer vazia, obteve %q", nota.InfNFSe.Emit.EnderNac.UF)
				}
			},
		},
		{
			name: "ComErro",
			resolver: func(codigo int) (nome, uf string, encontrado bool, err error) {
				return "", "", false, fmt.Errorf("erro de rede")
			},
			xmlData: []byte(baseXML),
			check: func(t *testing.T, nota models.NFSe) {
				if nota.InfNFSe.Emit.EnderNac.XMun != "" {
					t.Fatalf("XMun deveria permanecer vazio, obteve %q", nota.InfNFSe.Emit.EnderNac.XMun)
				}
				if nota.InfNFSe.Emit.EnderNac.UF != "" {
					t.Fatalf("UF deveria permanecer vazia, obteve %q", nota.InfNFSe.Emit.EnderNac.UF)
				}
			},
		},
		{
			name:     "CodigoXMLNaoNumerico",
			resolver: stubResolverMunicipio,
			xmlData: []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS802" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>22</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>22</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>NAO_NUMERICO</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`),
			check: func(t *testing.T, nota models.NFSe) {
				if nota.InfNFSe.Emit.EnderNac.XMun != "" {
					t.Fatalf("XMun deveria permanecer vazio, obteve %q", nota.InfNFSe.Emit.EnderNac.XMun)
				}
				if nota.InfNFSe.Emit.EnderNac.UF != "" {
					t.Fatalf("UF deveria permanecer vazia, obteve %q", nota.InfNFSe.Emit.EnderNac.UF)
				}
			},
		},
		{
			name:     "Nil",
			resolver: nil,
			xmlData:  []byte(baseXML),
			check: func(t *testing.T, nota models.NFSe) {
				if nota.InfNFSe.Emit.EnderNac.XMun != "" {
					t.Fatalf("XMun deveria permanecer vazio, obteve %q", nota.InfNFSe.Emit.EnderNac.XMun)
				}
				if nota.InfNFSe.Emit.EnderNac.UF != "" {
					t.Fatalf("UF deveria permanecer vazia, obteve %q", nota.InfNFSe.Emit.EnderNac.UF)
				}
			},
		},
		{
			name: "EncontradoNomeVazio",
			resolver: func(codigo int) (nome, uf string, encontrado bool, err error) {
				return "", "SP", true, nil
			},
			xmlData: []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS804" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>24</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>24</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`),
			check: func(t *testing.T, nota models.NFSe) {
				// encontrado=true com nome vazio: campos são aplicados (semântica deliberada)
				if nota.InfNFSe.Emit.EnderNac.UF != "SP" {
					t.Fatalf("UF deveria ser 'SP', obteve %q", nota.InfNFSe.Emit.EnderNac.UF)
				}
			},
		},
	}

	for _, tc := range testes {
		t.Run(tc.name, func(t *testing.T) {
			preparador := NovoServicoPreparacaoDanfse(tc.resolver)
			nota, err := preparador.Executar(context.Background(), tc.xmlData, enums.VALIDA)
			if err != nil {
				t.Fatal("Executar não deveria retornar erro")
			}
			tc.check(t, nota)
		})
	}
}

func TestServicoPreparacaoDanfseLocPrestEncontrado(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS805" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>25</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>25</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
						<locPrest><cLocPrestacao>3550308</cLocPrestacao></locPrest>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.UF != "SP" {
		t.Fatalf("LocPrest.UF deveria ser 'SP', obteve %q", nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.UF)
	}
}

func TestServicoPreparacaoDanfseLocPrestAusente(t *testing.T) {
	resolver := func(codigo int) (nome, uf string, encontrado bool, err error) {
		if codigo == 3550308 {
			return "São Paulo", "SP", true, nil
		}
		return "", "", false, nil
	}

	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS806" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>26</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>26</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
						<locPrest><cLocPrestacao>9999999</cLocPrestacao></locPrest>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(resolver)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	// LocPrest com código não encontrado: UF não é preenchida
	if nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.UF != "" {
		t.Fatalf("LocPrest.UF deveria permanecer vazia, obteve %q", nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.UF)
	}
}

func TestServicoPreparacaoDanfseOriginalTextPreservedForDirectRendering(t *testing.T) {
	// This test verifies that the original description and complementary text
	// are preserved in the model for direct Folio rendering, while the HTML
	// Exibicao* fields are truncated.
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS002" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>5</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>5</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Descricao completa do servico que sera truncada para HTML mas preservada para Folio</xDescServ></cServ>
						<infoCompl><xInfComp>` + strings.Repeat("Texto complementar completo que sera truncado para HTML mas preservado para Folio. ", 80) + `</xInfComp></infoCompl>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	// TextoComplOriginal deve conter o texto completo
	if !strings.Contains(nota.TextoComplOriginal, "Texto complementar completo que sera truncado para HTML mas preservado para Folio") {
		t.Fatalf("TextoComplOriginal deveria conter o texto completo, obteve: %q", nota.TextoComplOriginal)
	}

	// ExibicaoCompl deve ser truncado (menor que o original)
	if nota.ExibicaoCompl == "" {
		t.Fatal("ExibicaoCompl não foi preenchido")
	}
	if len(nota.ExibicaoCompl) >= len(nota.TextoComplOriginal) {
		t.Fatalf("ExibicaoCompl (%d chars) deveria ser menor que TextoComplOriginal (%d chars)", len(nota.ExibicaoCompl), len(nota.TextoComplOriginal))
	}
}

func TestServicoPreparacaoDanfse_OversizedInputReturnsError(t *testing.T) {
	large := make([]byte, MaxXMLInputSize+1)
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	_, err := preparador.Executar(context.Background(), large, enums.VALIDA)
	if err == nil {
		t.Fatal("expected error for oversized input, got nil")
	}
}

func TestServicoPreparacaoDanfse_CustomLimitRaw(t *testing.T) {
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio, 64)
	large := make([]byte, 65) // > 64 e < MaxXMLInputSize
	_, err := preparador.Executar(context.Background(), large, enums.VALIDA)
	if err == nil {
		t.Fatal("expected error for input over custom limit, got nil")
	}
	if !strings.Contains(err.Error(), "input exceeds maximum size") {
		t.Fatalf("esperava erro de tamanho bruto, obteve: %v", err)
	}
}

func TestServicoPreparacaoDanfse_CustomLimitPostSanitization(t *testing.T) {
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio, 16)
	// `<a>` + 4x '&' + `</a>` = 11 bytes crus (dentro do limite); após a
	// sanitização do '&' o conteúdo passa de 16 bytes e deve ser rejeitado.
	xmlData := []byte("<a>&&&&</a>")
	if len(xmlData) > 16 {
		t.Fatalf("fixture inesperada: %d bytes crus", len(xmlData))
	}
	_, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err == nil {
		t.Fatal("expected error for sanitized input over custom limit, got nil")
	}
	if !strings.Contains(err.Error(), "sanitized input exceeds maximum size") {
		t.Fatalf("esperava erro de tamanho pós-sanitização, obteve: %v", err)
	}
}

func TestServicoPreparacaoDanfse_InvalidExplicitLimit(t *testing.T) {
	casos := map[string]int{
		"zero":      0,
		"negativo":  -1,
		"excedente": MaxXMLInputSizeLimit + 1,
	}
	for nome, valor := range casos {
		t.Run(nome, func(t *testing.T) {
			preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio, valor)
			_, err := preparador.Executar(context.Background(), []byte("<a/>"), enums.VALIDA)
			if err == nil {
				t.Fatalf("esperava erro para limite explícito inválido %d, obteve nil", valor)
			}
			if !strings.Contains(err.Error(), "invalid XML max input size") {
				t.Fatalf("esperava erro de limite inválido, obteve: %v", err)
			}
		})
	}
}

func TestServicoPreparacaoDanfse_EmptyNFSeRootReturnsError(t *testing.T) {
	xmlData := []byte(`<NFSe/>`)
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	_, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err == nil {
		t.Fatal("expected error for <NFSe/> without infNFSe, got nil")
	}
}

func TestServicoPreparacaoDanfse_MissingIdReturnsError(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>1</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>1</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	_, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err == nil {
		t.Fatal("expected error for missing Id, got nil")
	}
}

func TestServicoPreparacaoDanfse_XDescServEscapedMarkupPreserved(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS100" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>100</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>100</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>&lt;svg&gt;alert&lt;/svg&gt;</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	// xDescServ deve conter o texto literal (não interpretado como HTML)
	want := "<svg>alert</svg>"
	if nota.InfNFSe.DPS.InfDPS.Serv.CServ.XDescServ != want {
		t.Fatalf("xDescServ deveria ser %q, obteve %q", want, nota.InfNFSe.DPS.InfDPS.Serv.CServ.XDescServ)
	}
}

func TestServicoPreparacaoDanfse_XDescServCDATAAmpersandPreserved(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS102" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>102</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>102</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ><![CDATA[SERVICO A & B]]></xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	want := "SERVICO A & B"
	if got := nota.InfNFSe.DPS.InfDPS.Serv.CServ.XDescServ; got != want {
		t.Fatalf("xDescServ em CDATA deveria ser %q, obteve %q", want, got)
	}
	if got := nota.ExibicaoDescServ; got != want {
		t.Fatalf("ExibicaoDescServ em CDATA deveria ser %q, obteve %q", want, got)
	}
}

func TestServicoPreparacaoDanfse_IdWithSpecialCharsEscapedInQR(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFS+100&amp;test" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>101</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>101</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)
	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	// QR code deve conter a chave URL-escaped (Id sem prefixo NFS)
	// Id="NFS+100&test" -> sem prefixo NFS = "+100&test" -> URL-escaped = %2B100%26test
	if !strings.Contains(nota.InfNFSe.Qrcode, "%2B100") {
		t.Fatalf("QR code deveria conter Id sem prefixo NFS URL-escaped, obteve: %q", nota.InfNFSe.Qrcode)
	}
}

func TestServicoPreparacaoDanfse_Descricao1297CaracteresNaoTruncada(t *testing.T) {
	desc := strings.Repeat("A", 1297)
	xmlData := []byte(fmt.Sprintf(`<NFSe versao="1.00">
		<infNFSe Id="NFS1297" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>1297</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>1297</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>%s</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`, desc))

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(nota.ExibicaoDescServ, "...") {
		t.Fatal("descricao de 1297 caracteres nao deveria conter reticencias")
	}
	if len(nota.ExibicaoDescServ) != 1297 {
		t.Fatalf("ExibicaoDescServ deveria ter 1297 chars, obteve %d", len(nota.ExibicaoDescServ))
	}
}

func TestServicoPreparacaoDanfse_Descricao1301CaracteresTruncada(t *testing.T) {
	desc := strings.Repeat("A", 1301)
	xmlData := []byte(fmt.Sprintf(`<NFSe versao="1.00">
		<infNFSe Id="NFS1301" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>1301</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>1301</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>%s</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`, desc))

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if len(nota.ExibicaoDescServ) != 1300 {
		t.Fatalf("descricao de 1301 caracteres deveria ser limitada a 1300, obteve %d", len(nota.ExibicaoDescServ))
	}
	if !strings.HasSuffix(nota.ExibicaoDescServ, "...") {
		t.Fatal("descricao de 1301 caracteres deveria terminar com reticencias")
	}
}

func TestServicoPreparacaoDanfse_DescricaoMultilineabaixo1300NaoTruncada(t *testing.T) {
	// Multi-line description with ~1183 chars over 16 explicit lines.
	lines := []string{
		"Servico de consultoria tecnica especializada em engenharia civil",
		"com foco em estruturas de concreto armado e protendido",
		"para edificacoes de medio e grande porte",
		"incluindo analise estrutural, calculo de fundacoes",
		"e acompanhamento de execucao em obra",
		"conforme normas ABNT NBR 6118 e 6120",
		"O prestador possui registro ativo no CREA-SP",
		"com qualificacao de engenheiro civil senior",
		"e experiencia comprovada em projetos estruturais",
		"para hospitais, escolas e edificios comerciais",
		"O servico inclui elaboracao de memoria de calculo",
		"plantas estruturais e quadros de armadura",
		"além de suporte tecnico durante a execucao",
		"para garantir conformidade com o projeto aprovado",
		"e normas regulamentadoras aplicaveis",
		"O valor do servico sera pago em parcelas mensais",
	}
	desc := strings.Join(lines, "\n")
	if len(desc) >= 1300 {
		t.Fatalf("descricao de teste deveria ter menos de 1300 chars, obteve %d", len(desc))
	}

	xmlData := []byte(fmt.Sprintf(`<NFSe versao="1.00">
		<infNFSe Id="NFSML" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>500</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>500</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>%s</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`, desc))

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(nota.ExibicaoDescServ, "...") {
		t.Fatal("descricao multi-linha abaixo de 1300 nao deveria conter reticencias")
	}
	if nota.ExibicaoDescServ != desc {
		t.Fatalf("ExibicaoDescServ deveria ser identico ao original, obteve: %q", nota.ExibicaoDescServ)
	}
}

func TestServicoPreparacaoDanfse_Complemento2000CaracteresNaoTruncado(t *testing.T) {
	compl := strings.Repeat("X", 2000)
	xmlData := []byte(fmt.Sprintf(`<NFSe versao="1.00">
		<infNFSe Id="NFS2000" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>2000</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>2000</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
						<infoCompl><xInfComp>%s</xInfComp></infoCompl>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`, compl))

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(nota.ExibicaoCompl, " | Totais aproximados dos Tributos") {
		t.Fatalf("ExibicaoCompl deveria anexar a linha tributaria ao complemento, obteve: %q", nota.ExibicaoCompl)
	}
	if len(nota.ExibicaoCompl) == 0 {
		t.Fatal("ExibicaoCompl deveria ser preenchido")
	}
}

func TestServicoPreparacaoDanfse_Complemento2001CaracteresTruncado(t *testing.T) {
	compl := strings.Repeat("X", 2001)
	xmlData := []byte(fmt.Sprintf(`<NFSe versao="1.00">
		<infNFSe Id="NFS2001" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>2001</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>2001</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
						<infoCompl><xInfComp>%s</xInfComp></infoCompl>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`, compl))

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(nota.ExibicaoCompl, "...") {
		t.Fatal("complemento de 2001 caracteres deveria conter reticencias")
	}
	if !strings.Contains(nota.ExibicaoCompl, "... | Totais aproximados dos Tributos") {
		t.Fatalf("ExibicaoCompl deveria truncar a descricao antes da linha tributaria, obteve: %q", nota.ExibicaoCompl)
	}
}

// --- Testes de composicao das Informacoes Complementares com totais tributarios ---

func TestServicoPreparacaoDanfse_TotaisSemXInfComp(t *testing.T) {
	// NFSe minima sem xInfComp e demais campos de infoCompl:
	// TextoComplOriginal e ExibicaoCompl devem comecar diretamente com
	// "Totais aproximados" e NAO com "|".
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFSTOT0" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>3000</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>3000</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib><tribMun><tribISSQN>1</tribISSQN></tribMun></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	// TextoComplOriginal deve comecar com "Totais aproximados"
	if !strings.HasPrefix(nota.TextoComplOriginal, "Totais aproximados") {
		t.Fatalf("TextoComplOriginal deveria comecar com 'Totais aproximados', obteve: %q", nota.TextoComplOriginal)
	}
	// Nao deve comecar com pipe
	if strings.HasPrefix(nota.TextoComplOriginal, "|") {
		t.Fatalf("TextoComplOriginal nao deveria comecar com pipe, obteve: %q", nota.TextoComplOriginal)
	}

	// ExibicaoCompl deve comecar com "Totais aproximados"
	if !strings.HasPrefix(nota.ExibicaoCompl, "Totais aproximados") {
		t.Fatalf("ExibicaoCompl deveria comecar com 'Totais aproximados', obteve: %q", nota.ExibicaoCompl)
	}
	// Nao deve comecar com pipe
	if strings.HasPrefix(nota.ExibicaoCompl, "|") {
		t.Fatalf("ExibicaoCompl nao deveria comecar com pipe, obteve: %q", nota.ExibicaoCompl)
	}
}

func TestServicoPreparacaoDanfse_TotaisComXInfComp(t *testing.T) {
	// NFSe com xInfComp preenchido:
	// TextoComplOriginal deve conter "Inf. Cont.: <valor> | Totais aproximados..."
	// e a frase "Totais aproximados" deve aparecer exatamente uma vez, no final.
	xmlData := []byte(`<NFSe versao="1.00">
		<infNFSe Id="NFSTOT1" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>3001</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>3001</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
						<infoCompl><xInfComp>Informacao complementar importante</xInfComp></infoCompl>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib><tribMun><tribISSQN>1</tribISSQN></tribMun></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	// Deve conter "Inf. Cont.: Informacao complementar importante | Totais aproximados..."
	if !strings.Contains(nota.TextoComplOriginal, "Inf. Cont.: Informacao complementar importante | Totais aproximados") {
		t.Fatalf("TextoComplOriginal deveria conter 'Inf. Cont.: Informacao complementar importante | Totais aproximados', obteve: %q", nota.TextoComplOriginal)
	}

	// A frase "Totais aproximados" deve aparecer exatamente uma vez
	count := strings.Count(nota.TextoComplOriginal, "Totais aproximados")
	if count != 1 {
		t.Fatalf("frase 'Totais aproximados' deveria aparecer 1 vez, apareceu %d vezes em: %q", count, nota.TextoComplOriginal)
	}

	// A frase "Totais aproximados" deve estar no final do texto
	if !strings.HasSuffix(nota.TextoComplOriginal, "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 0,00; Estaduais: R$ 0,00; Municipais: R$ 0,00;") {
		t.Fatalf("TextoComplOriginal deveria terminar com a frase de totais, obteve: %q", nota.TextoComplOriginal)
	}
}

func TestServicoPreparacaoDanfse_TotaisComplementoLongo(t *testing.T) {
	// NFSe com complemento longo que excede maxCaracteresInfoCompl:
	// ExibicaoCompl deve conter "...", nao exceder maxCaracteresInfoCompl,
	// e conter a frase tributaria completa.
	compl := strings.Repeat("X ", 1100) // ~2200 chars
	xmlData := []byte(fmt.Sprintf(`<NFSe versao="1.00">
		<infNFSe Id="NFSTOT2" dhProc="2026-07-14T10:00:00-03:00">
			<nNFSe>3002</nNFSe>
			<ambGer>1</ambGer>
			<DPS>
				<infDPS>
					<nDPS>3002</nDPS>
					<serie>1</serie>
					<dhEmi>2026-07-14T10:00:00-03:00</dhEmi>
					<dCompet>2026-07-14</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>1</tpAmb>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv>
						<cServ><cTribNac>010101</cTribNac><xDescServ>Servico</xDescServ></cServ>
						<infoCompl><xInfComp>%s</xInfComp></infoCompl>
					</serv>
					<valores>
						<vServPrest><vServ>100</vServ></vServPrest>
						<trib><tribMun><tribISSQN>1</tribISSQN></tribMun></trib>
					</valores>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
			<valores><vLiq>100</vLiq></valores>
		</infNFSe>
	</NFSe>`, compl))

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	// ExibicaoCompl deve conter "..."
	if !strings.Contains(nota.ExibicaoCompl, "...") {
		t.Fatal("ExibicaoCompl deveria conter reticencias quando complemento e longo")
	}

	// Deve conter a frase tributaria completa
	if !strings.Contains(nota.ExibicaoCompl, "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 0,00; Estaduais: R$ 0,00; Municipais: R$ 0,00;") {
		t.Fatalf("ExibicaoCompl deveria conter a frase tributaria completa, obteve: %q", nota.ExibicaoCompl)
	}
}

func TestServicoPreparacaoDanfsePrestEmitenteTomadorExterior(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.01">
		<infNFSe Id="NFS41069022211222333000181000000000000126111234567890">
			<nNFSe>1</nNFSe>
			<ambGer>2</ambGer>
			<cStat>100</cStat>
			<emit>
				<CNPJ>11444777000161</CNPJ>
				<xNome>TOMADORA FICTICIA SA</xNome>
				<enderNac><cMun>3550308</cMun><UF>SP</UF><CEP>01001000</CEP></enderNac>
			</emit>
			<DPS versao="1.01">
				<infDPS Id="DPS410690221122233300018100001000000000001">
					<tpEmit>2</tpEmit>
					<prest>
						<NIF>998877665</NIF>
						<xNome>FOREIGN PROVIDER LLC</xNome>
						<end>
							<endExt><cPais>US</cPais><cEndPost>73301</cEndPost><xCidade>Austin</xCidade></endExt>
							<xLgr>CONGRESS AVENUE</xLgr><nro>500</nro><xBairro>Downtown</xBairro>
						</end>
						<email>billing@provider.example</email>
						<regTrib><opSimpNac>1</opSimpNac></regTrib>
					</prest>
					<toma>
						<CNPJ>11444777000161</CNPJ>
						<xNome>TOMADORA FICTICIA SA</xNome>
						<end>
							<endNac><cMun>3550308</cMun><CEP>01001000</CEP></endNac>
							<xLgr>AVENIDA DO TESTE</xLgr><nro>200</nro><xBairro>Se</xBairro>
						</end>
					</toma>
					<serv>
						<locPrest><cLocPrestacao>4106902</cLocPrestacao></locPrest>
						<cServ><cTribNac>010101</cTribNac><xDescServ>SERVICO DE EXEMPLO</xDescServ></cServ>
					</serv>
					<valores><vServPrest><vServ>1000.00</vServ></vServPrest></valores>
				</infDPS>
			</DPS>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	prest := nota.InfNFSe.DPS.InfDPS.Prest
	if prest == nil {
		t.Fatal("prest deveria ter sido lido")
	}
	if prest.NIF != "998877665" || prest.XNome != "FOREIGN PROVIDER LLC" {
		t.Fatalf("prest incompleto: NIF=%q XNome=%q", prest.NIF, prest.XNome)
	}
	if prest.End == nil || prest.End.EndExt == nil {
		t.Fatal("prest/end/endExt deveria ter sido lido")
	}
	if prest.End.EndExt.XCidade != "Austin" || prest.End.EndExt.CEndPost != "73301" {
		t.Fatalf("prest endExt inesperado: %+v", prest.End.EndExt)
	}
	if prest.End.XLgr != "CONGRESS AVENUE" || prest.End.Nro != "500" || prest.End.XBairro != "Downtown" {
		t.Fatalf("prest endereço inesperado: %+v", prest.End)
	}
	if prest.Email != "billing@provider.example" {
		t.Fatalf("prest email inesperado: %q", prest.Email)
	}
}

func TestServicoPreparacaoDanfseEnriqueceMunicipioDoPrestador(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.01">
		<infNFSe Id="NFS1">
			<DPS>
				<infDPS>
					<tpEmit>3</tpEmit>
					<prest>
						<CNPJ>12345678000195</CNPJ>
						<xNome>PRESTADORA NACIONAL</xNome>
						<end><endNac><cMun>3550308</cMun><CEP>01001000</CEP></endNac></end>
						<regTrib><opSimpNac>1</opSimpNac></regTrib>
					</prest>
				</infDPS>
			</DPS>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	endNac := nota.InfNFSe.DPS.InfDPS.Prest.End.EndNac
	if endNac.XMun != "São Paulo" || endNac.UF != "SP" {
		t.Fatalf("município do prestador não enriquecido: %+v", endNac)
	}
}

func TestServicoPreparacaoDanfseNT009CamposNovos(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.01">
		<infNFSe Id="NFS999" dhProc="2026-11-25T10:15:00-03:00">
			<nNFSe>999</nNFSe>
			<ambGer>2</ambGer>
			<valores>
				<vCalcAjusteBCISSQN>1900.00</vCalcAjusteBCISSQN>
				<vBC>8000.00</vBC>
				<vISSQN>160.00</vISSQN>
				<vLiq>9750.00</vLiq>
			</valores>
			<IBSCBS>
				<valores>
					<vBC>8975.00</vBC>
					<vCalcAjusteBCIBSCBS>400.00</vCalcAjusteBCIBSCBS>
				</valores>
			</IBSCBS>
			<DPS>
				<infDPS>
					<nDPS>999</nDPS>
					<serie>1</serie>
					<dhEmi>2026-11-25T09:30:00-03:00</dhEmi>
					<dCompet>2026-11-25</dCompet>
					<tpEmit>1</tpEmit>
					<tpAmb>2</tpAmb>
					<finNFSe>0</finNFSe>
					<prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
					<serv><cServ><cTribNac>170101</cTribNac><xDescServ>Servico</xDescServ></cServ></serv>
					<valores>
						<vServPrest><vServ>10000.00</vServ></vServPrest>
						<vDescCondIncond><vDescIncond>100.00</vDescIncond></vDescCondIncond>
						<vAjusteBC><vAjusteBCISSQN>300.00</vAjusteBCISSQN></vAjusteBC>
						<trib>
							<tribMun><tribISSQN>1</tribISSQN></tribMun>
							<tribFed><piscofins><vPis>65.00</vPis><vCofins>300.00</vCofins></piscofins></tribFed>
						</trib>
					</valores>
					<IBSCBS>
						<cIndOp>100301</cIndOp>
						<valores><trib><CST>000</CST><cClassTrib>000001</cClassTrib></trib></valores>
					</IBSCBS>
				</infDPS>
			</DPS>
			<emit>
				<CNPJ>12345678000195</CNPJ>
				<xNome>Prestador</xNome>
				<enderNac><cMun>3550308</cMun><CEP>01001000</CEP></enderNac>
			</emit>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}

	dps := nota.InfNFSe.DPS.InfDPS
	if dps.FinNFSe == nil || *dps.FinNFSe != 0 {
		t.Fatalf("finNFSe em infDPS: esperado 0, obtido %v", dps.FinNFSe)
	}
	if d := nota.InfNFSe.Valores.VCalcAjusteBCISSQN; d != 1900 {
		t.Fatalf("vCalcAjusteBCISSQN: esperado 1900, obtido %f", d)
	}
	if d := dps.Valores.VAjusteBC.VAjusteBCISSQN; d != 300 {
		t.Fatalf("vAjusteBCISSQN: esperado 300, obtido %f", d)
	}
	if dps.IBSCBS == nil || dps.IBSCBS.Valores.Trib.CST != "000" || dps.IBSCBS.Valores.Trib.CClassTrib != "000001" {
		t.Fatalf("CST/cClassTrib em trib: %+v", dps.IBSCBS)
	}
	// Exclusoes = vDescIncond(100) + vCalcAjusteBCIBSCBS(400) + vISSQN(160) + vPis(65) + vCofins(300)
	if nota.VExclusoesReducoesBC != 1025 {
		t.Fatalf("VExclusoesReducoesBC: esperado 1025, obtido %f", nota.VExclusoesReducoesBC)
	}
}

func TestServicoPreparacaoDanfseDadosSimplesNacionalValores(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.01">
		<infNFSe Id="NFS103">
			<IBSCBS>
				<valores>
					<vReceitaBrutaSN>120000.00</vReceitaBrutaSN>
					<pIBSSN>1.50</pIBSSN>
					<vIBSSN>1800.00</vIBSSN>
					<pCBSSN>0.90</pCBSSN>
					<vCBSSN>1080.00</vCBSSN>
				</valores>
			</IBSCBS>
			<DPS>
				<infDPS>
					<nDPS>103</nDPS>
					<prest><regTrib><opSimpNac>2</opSimpNac></regTrib></prest>
				</infDPS>
			</DPS>
			<emit><CNPJ>62626262000113</CNPJ></emit>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	if nota.InfNFSe.IBSCBS == nil {
		t.Fatal("IBSCBS não foi lido")
	}
	v := nota.InfNFSe.IBSCBS.Valores
	if v.VReceitaBrutaSN != 120000 || v.PIBSSN != 1.5 || v.VIBSSN != 1800 || v.PCBSSN != 0.9 || v.VCBSSN != 1080 {
		t.Fatalf("valores do Simples Nacional em IBSCBS/valores: %+v", v)
	}
}

func TestServicoPreparacaoDanfseDadosSimplesNacionalGTribSN(t *testing.T) {
	xmlData := []byte(`<NFSe versao="1.01">
		<infNFSe Id="NFS104">
			<IBSCBS>
				<valores>
					<vReceitaBrutaSN>120000.00</vReceitaBrutaSN>
				</valores>
				<totCIBS>
					<gTribSN>
						<pIBSSN>1.50</pIBSSN>
						<vIBSSN>1800.00</vIBSSN>
						<pCBSSN>0.90</pCBSSN>
						<vCBSSN>1080.00</vCBSSN>
					</gTribSN>
				</totCIBS>
			</IBSCBS>
			<DPS>
				<infDPS>
					<nDPS>104</nDPS>
					<prest><regTrib><opSimpNac>2</opSimpNac></regTrib></prest>
				</infDPS>
			</DPS>
			<emit><CNPJ>62626262000113</CNPJ></emit>
		</infNFSe>
	</NFSe>`)

	preparador := NovoServicoPreparacaoDanfse(stubResolverMunicipio)
	nota, err := preparador.Executar(context.Background(), xmlData, enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	if nota.InfNFSe.IBSCBS == nil {
		t.Fatal("IBSCBS não foi lido")
	}
	g := nota.InfNFSe.IBSCBS.TotCIBS.GTribSN
	if nota.InfNFSe.IBSCBS.Valores.VReceitaBrutaSN != 120000 || g.PIBSSN != 1.5 || g.VIBSSN != 1800 || g.PCBSSN != 0.9 || g.VCBSSN != 1080 {
		t.Fatalf("valores do Simples Nacional em totCIBS/gTribSN: valores=%+v gTribSN=%+v", nota.InfNFSe.IBSCBS.Valores, g)
	}
}
