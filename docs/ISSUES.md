# Issues do fork

Fork de `ReceitaFederal/calculadora-rtc-gerador-danfse` (release 1.0.0, commit `8d79e6b`).
Cada issue corrigida deve ter um teste que reproduz o problema antes da correção (falha) e
passa depois dela. O andamento por marco fica em [`NEXT.md`](../NEXT.md) e o plano em
[`PLANO.md`](../PLANO.md).

## Issues upstream

| Issue | Descrição | Marco | Status | Teste |
|---|---|---|---|---|
| #3 | Totais do Simples Nacional (`pTotTribSN`) | M5 | Aberta — prevista para o M5 | Teste de regressão do Simples Nacional (a criar no M5) |
| #4 | Cabeçalho: formato do município/descrição do ambiente conforme NT | M2 | Aberta — prevista para o M2 | Teste de cabeçalho no domínio/apresentação e renderer (a criar no M2) |
| #5 | `mapaCStat` 101 conforme leiaute | M2 | Aberta — prevista para o M2 | Teste de preparação para `cStat` 101 (a criar no M2) |
| #6 | `&amp;` em CDATA | M2 | Aberta — prevista para o M2 | Teste de segurança/processamento de XML com `&amp;` em CDATA (a criar no M2) |
| #7 | `vCalcDR` fora das exclusões IBS/CBS | M3 | Aberta — prevista para o M3 | Teste de totais de tributos com `vCalcDR` (a criar no M3) |
| #8 | Prestador via `DPS/infDPS/prest` quando `tpEmit` 2/3 | M4 | Aberta — prevista para o M4 | Teste de preparação do prestador para `tpEmit` 2/3 (a criar no M4) |
| #9 | Tomador exterior (`endExt`: cidade/CEP; NIF sem máscara CPF/CNPJ) | M4 | Aberta — prevista para o M4 | Teste de tomador exterior e formatação de NIF (a criar no M4) |
| #10 | `pDR`/`vCalcDR` no Total Deduções/Reduções | M3 | Aberta — prevista para o M3 | Teste dos totais de deduções/reduções (a criar no M3) |
| #11 | Leiaute NT 009 (`finNFSe` em `infDPS`, CST/cClassTrib, totais e exclusões IBS/CBS) | M5 | Aberta — prevista para o M5 | Testes de preparação/apresentação do leiaute NT 009 (a criar no M5) |
| #12 | `regApTribSN=3` | M3 | Aberta — prevista para o M3 | Teste de regra de apuração do Simples Nacional (a criar no M3) |
| #13 | `xOutInf` em `NFSe/infNFSe` + 7 pontos | M3 | Aberta — prevista para o M3 | Teste de leitura de `xOutInf` e renderização em 7 pt (a criar no M3) |
| #14 | Catálogo de localidades com apóstrofo | M4 | Aberta — prevista para o M4 | Teste do catálogo de localidades com apóstrofo (a criar no M4) |
| #15 | Descrição de `tpBM` sem marcadores | M3 | Aberta — prevista para o M3 | Teste de descrição de `tpBM` (a criar no M3) |
| #16 | `ambGer` → Prefeitura/Sistema Nacional da NFS-e | M2 | Aberta — prevista para o M2 | Teste de preparação para `ambGer` (a criar no M2) |
| #17 | MCP | — | Fora do escopo do fork | Não se aplica |
| #18 | Performance do logo (recompressão PNG RGBA) | M6 | Aberta — prevista para o M6 | Benchmark do logo antes/depois (a criar no M6) |

## NT 008 v1.03

O PDF público da norma está em
[`nt-008-se-cgnfse-danfse-v1-03.pdf`](nt-008-se-cgnfse-danfse-v1-03.pdf). A aderência é
medida pelo `danfse-conformidade` nos perfis `--nt 1.02` e `--nt 1.03`; o baseline está em
[`CONFORMIDADE.md`](CONFORMIDADE.md).

| Item | Descrição | Marco | Status | Teste / verificação |
|---|---|---|---|---|
| NT 1.03 — homologação | Cabeçalho `DANFSe v2.1`, bloco Dados do Simples Nacional (2.1.11/2.1.12), renumeração 2.1.13/2.1.14 e supressão 2.3.3 (`opSimpNac=1`) | M7 | Pendente — prevista para o M7 | Testes de apresentação/renderização e `scripts/conformidade.sh --nt 1.03` (M7/M9) |
| NT 1.03 — Especial | DANFSe Especial (seção 3: 3.1.1–3.1.6, 3.2 formulário, 3.3 supressões, 3.4 fontes) e Anexo II | M8 | Pendente — prevista para o M8 | Testes do DANFSe Especial e fixture Especial no `danfse-conformidade` (M8/M9) |

## Validação final

No M9, `bash scripts/conformidade.sh --gate` deve ficar verde nas duas NTs (fixture padrão
e Especial na 1.03), junto com `CHANGELOG` e a release v1.1.0.
