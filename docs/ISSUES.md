# Issues do upstream e cobertura no fork

Fork de `ReceitaFederal/calculadora-rtc-gerador-danfse` (release 1.0.0). Cada issue abaixo tem um
marco no [`PLANO.md`](../PLANO.md) e deve ganhar um teste que reproduz o problema **antes** da
correção (falha) e passa **depois**. A coluna **Teste** aponta o teste de reprodução/correção;
os arquivos existentes indicam onde a lógica vive hoje.

| Issue | Resumo | Marco | Status | Teste |
|---|---|---|---|---|
| [#3](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/3) | `pTotTribSN` ignorado; totais do Simples Nacional saem zero | M5 | Corrigido — M5 | `TestMontarLinhaTotaisTributos_SimplesNacional`, `TestMontarLinhaTotaisTributos_SimplesNacionalZeroFallback`, `TestMontarLinhaTotaisTributos_PTotTribZeradoNoXML` |
| [#4](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/4) | Cabeçalho: formato do município e descrição do ambiente divergem da NT 008/leiaute | M2 | Corrigido — M2 | `TestFormatarMunicipioUF`, `TestApresentadorDanfse_DadosCabecalho`, `TestRenderer_TextoMunicipioCabecalho` |
| [#5](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/5) | `mapaCStat` traduz 101 como cancelada; no leiaute 101 é substituição válida | M2 | Corrigido — M2 | `TestMapearCStat`, `TestApresentadorDanfse_AcessoTipoEmitenteSituacao` |
| [#6](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/6) | Sanitização de `&` altera texto válido em CDATA do DANFSe | M2 | Corrigido — M2 | `TestSanitizarAmpersand_CDATAPreserved`, `TestServicoPreparacaoDanfse_XDescServCDATAAmpersandPreserved` |
| [#7](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/7) | Exclusões da base de IBS/CBS incluem indevidamente `vCalcDR` | M3 | Corrigido — M3 | `TestServicoPreparacaoDanfseVExclusoesReducoesBC` |
| [#8](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/8) | Prestador usa dados do emitente quando `tpEmit` é 2 ou 3 (`DPS/infDPS/prest`) | M4 | Corrigido — M4 | `TestApresentadorDanfse_PrestadorViaPrestTpEmit2Exterior`, `TestApresentadorDanfse_PrestadorViaPrestTpEmit3Nacional`, `TestServicoPreparacaoDanfsePrestEmitenteTomadorExterior`, `TestServicoPreparacaoDanfseEnriqueceMunicipioDoPrestador` |
| [#9](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/9) | Tomador exterior: cidade/CEP de `endExt` não impressos; NIF recebe máscara CPF/CNPJ | M4 | Corrigido — M4 | `TestApresentadorDanfse_TomadorExteriorEndExtENIFSemMascara`, `TestApresentadorDanfse_NIFComTamanhoDeCPFCNPJSemMascara` |
| [#10](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/10) | Total Deduções/Reduções sem valor quando dedução informada por `pDR` (`vCalcDR`) | M3 | Corrigido — M3 | `TestApresentadorDanfse_TotalDeducoesComPDREVCalcDR`, `TestApresentadorDanfse_TotalDeducoesSomaReembolso` |
| [#11](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/11) | Leiaute NT 009: Finalidade, CST/cClassTrib, Total Deduções/Reduções, Exclusões IBS/CBS | M5 | Corrigido — M5 | `TestMapearFinalidadeNFSe`, `TestApresentadorDanfse_AcessoFinalidadeNT009`, `TestApresentadorDanfse_CSTClassTribNT009`, `TestApresentadorDanfse_TotalDeducoesNT009`, `TestServicoPreparacaoDanfseNT009CamposNovos` |
| [#12](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/12) | `regApTribSN=3` sai com traço | M3 | Corrigido — M3 | `TestMapearRegimeApuracaoSN` |
| [#13](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/13) | `xOutInf` lido de caminho inexistente (`NFSe/infNFSe`) e impresso em 6,5 pt | M3 | Corrigido — M3 | `TestServicoPreparacaoDanfseXOutInfEmInfNFSe`, `TestLayout_YInfoComplAndYCanhoto` |
| [#14](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/14) | Catálogo de localidades sem os 47 municípios com apóstrofo | M4 | Corrigido — M4 | `TestCarrega_MunicipiosComApostrofo` |
| [#15](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/15) | Benefício Municipal imprime marcadores do leiaute em vez da descrição de `tpBM` | M3 | Corrigido — M3 | `TestMapearTipoBeneficioMunicipal` |
| [#16](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/16) | `ambGer` impresso como Produção/Homologação em vez de Prefeitura/Sistema Nacional | M2 | Corrigido — M2 | `TestMapearAmbienteGerador`, `TestApresentadorDanfse_DadosCabecalho` |
| [#17](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/17) | Integração Docker/MCP independente (multi-arch, PDF por arquivo/hash) | — | Fora do escopo | Não se aplica |
| [#18](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse/issues/18) | Performance: ~97% do tempo do PDF é recompressão do logo (PNG RGBA) | M6 | Corrigido — M6 | `TestLogoPNGCompativelComPassthrough`, `TestRenderer_LogoEmbutidoSemRecompressao`, `BenchmarkRenderer_Renderizar` |
| NT 1.03 | `DANFSe v2.1`, bloco Dados do Simples Nacional, renumeração e supressão 2.3.3 | M7 | Corrigido — M7 | `TestApresentadorDanfse_DadosSimplesNacionalValores`, `TestApresentadorDanfse_DadosSimplesNacionalGTribSN`, `TestApresentadorDanfse_DadosSimplesNacionalSuprimidoNaoOptante`, `TestServicoPreparacaoDanfseDadosSimplesNacionalValores`, `TestServicoPreparacaoDanfseDadosSimplesNacionalGTribSN`, `TestRenderer_CabecalhoDANFSeV21`, `TestRenderer_SimplesNacionalVisivelESuprimido`, `TestLayout_SimplesNacional` |
| NT 1.03 | DANFSe Especial (seção 3 + Anexo II) | M8 | Implementado — M8 | `TestNotaEhDanfseEspecial`, `TestApresentadorDanfse_DanfseEspecialCamposSecao3`, `TestApresentadorDanfse_EspecialSimplesNoXmlEmValores`, `TestApresentadorDanfse_EspecialSupressoesEOpSimpNac`, `TestApresentadorDanfse_EspecialLimitesRegistrosComReticencias`, `TestServicoPreparacaoDanfseEnriqueceMunicipioDoDestinatario`, `TestApresentadorDanfse_EspecialDescricaoNBSVemDeInfNFSe`, `TestRenderer_DanfseEspecialGeraPdfA4UmaPagina`, `TestRenderer_DanfseEspecialLimitesAnexoIICabemNaPagina` |
| NT 1.02/1.03 | Validação de aderência ao PDF gerado | M9/M10/M11 | Corrigido — M10/M11 | `scripts/conformidade.sh --gate`, `docs/CONFORMIDADE.md`, `TestRenderer_ConformidadeFontesEmbutidasEQRCodeImagem`, `TestRotulosAjustesBaseCalculoPorNT`, `TestApresentadorDanfse_DetalhesAjustesENFSeNosComplementares`, `TestApresentadorDanfse_VersaoDANFSePorNT`, `TestApresentadorDanfse_TotalAjustesNaoIncluiAjusteIBSCBS` |
| NT 1.03.01 | Total de Ajustes (Deduções/Reduções) do ISSQN: `vAjusteBCISSQN` + `vCalcAjusteBCISSQN`, sem `vCalcAjusteBCIBSCBS` | M12 | Corrigido — M12 | `TestApresentadorDanfse_TotalAjustesNaoIncluiAjusteIBSCBS`, `TestApresentadorDanfse_TotalDeducoesNT009`, `scripts/conformidade.sh --gate` |

## Medição de performance — M6 (#18)

O logo original era PNG RGBA (colorType 6, 99.427 bytes), o que obrigava o folio v0.10.1 a
decodificar e recomprimir os pixels a cada PDF. O logo foi convertido para PNG RGB de 8 bits
(colorType 2, 68.075 bytes), compondo o canal alfa sobre o mesmo cinza do cabeçalho
(`grayHeaderRGB` = `#F2F2F2`), sem alterar a aparência impressa. Com o folio v0.11.0, o PNG
elegível é embutido por passthrough do IDAT (`/Predictor 15`), sem recompressão e sem `/SMask`.

Benchmark `BenchmarkRenderer_Renderizar` (Go 1.27, linux/arm64; `-benchtime=2s -count=3`,
mediana das 3 execuções, código antes = `9a1a446` com logo RGBA/folio v0.10.1):

| versão | tempo/op | memória/op | alocações/op |
|---|---|---|---|
| antes | 380,85 ms | 7,63 MB | 5015 |
| depois | 1,72 ms | 1,34 MB | 4460 |

Reproduzir: `go test -run=^$ -bench=BenchmarkRenderer_Renderizar -benchtime=2s ./internal/renderer`.

## Como cada issue é fechada

1. Escrever o teste de reprodução (deve falhar no código atual) no arquivo indicado.
2. Implementar a correção sem mudar o contrato HTTP (`POST /api/danfse`, parâmetros, JSON de erro)
   nem o `Dockerfile`.
3. Garantir `go build ./...`, `go vet ./...`, `go test -count=1 ./...` e `gofmt -l .` vazio.
4. Atualizar o status nesta tabela e a coluna **Teste** com o nome do teste real, e marcar o marco
   correspondente no [`NEXT.md`](../NEXT.md).
