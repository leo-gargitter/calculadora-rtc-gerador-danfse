# Plano — fork do gerador de DANFSe (issues + NT 008 v1.03)

Fork de `ReceitaFederal/calculadora-rtc-gerador-danfse` (release 1.0.0, commit `8d79e6b`, Go 1.27,
MIT) mantido em `leo-gargitter/calculadora-rtc-gerador-danfse`. Objetivo: corrigir as issues abertas
do upstream (exceto a #17, que é de MCP) e implementar a NT 008 **v1.03.01** (15/12/2026),
mantendo a NT 008 **v1.03** (02/12/2026) como base histórica.

## Regras

- Commits atômicos em português; PR pequeno por marco; merge commit.
- Cada correção: teste que reproduz a issue antes (falha) e passa depois.
- Verificação por PR: `go build ./...`, `go vet ./...`, `go test -count=1 ./...`,
  `gofmt -l .` vazio e o marco marcado `[x]` no `NEXT.md`.
- Não mudar contrato HTTP (`POST /api/danfse`, params, JSON de erro) nem o Dockerfile.
- `docs/` ganha a NT v1.03.01 (`nt-008-se-cgnfse-danfse-20261215-v-1-03-01.pdf`, público) para as
  regras citadas; a v1.03 fica como histórico.
- A validação de aderência é feita pelo `danfse-conformidade` (repo nosso) sobre o PDF gerado,
  nos perfis `--nt 1.02` e `--nt 1.03`: `scripts/conformidade.sh` (informativo) e
  `scripts/conformidade.sh --gate` (gate no M9). Baseline em `docs/CONFORMIDADE.md`.

## Marcos

| marco | escopo |
|---|---|
| M1 | infra: README do fork (o que é, issues tratadas, como rodar), `docs/ISSUES.md` com tabela issue → status → teste, NT 1.03 em docs/, CI (gofmt/vet/test/build) |
| M2 | **#4** cabeçalho (formato do município/descrição do ambiente conforme NT), **#16** `ambGer` → Prefeitura/Sistema Nacional da NFS-e, **#5** `mapaCStat` 101 conforme leiaute, **#6** `&amp;` em CDATA |
| M3 | **#15** `tpBM` descrição (sem marcadores), **#12** `regApTribSN=3`, **#10** `pDR`/`vCalcDR` no Total Deduções/Reduções, **#7** `vCalcDR` fora das exclusões IBS/CBS, **#13** `xOutInf` em `NFSe/infNFSe` + 7 pt |
| M4 | **#8** prestador via `DPS/infDPS/prest` quando `tpEmit` 2/3, **#9** tomador exterior (`endExt`: cidade/CEP; NIF sem máscara CPF/CNPJ), **#14** catálogo de localidades com apóstrofo |
| M5 | **#3** `pTotTribSN`/totais do Simples, **#11** leiaute NT 009 (finNFSe em `infDPS`, CST/cClassTrib, Total Deduções/Reduções, Exclusões IBS/CBS) |
| M6 | **#18** performance do logo (97% do tempo em recompressão PNG RGBA do folio; medir antes/depois) |
| M7 | NT 1.03 — cabeçalho `DANFSe v2.1`, bloco **Dados do Simples Nacional** (2.1.11/2.1.12), renumeração 2.1.13/2.1.14, supressão 2.3.3 (`opSimpNac=1`) |
| M8 | NT 1.03 — **DANFSe Especial** (seção 3: 3.1.1–3.1.6, 3.2 formulário, 3.3 supressões, 3.4 fontes) e Anexo II |
| M9 | validação final: gerar PDFs (homologação e especial) e passar `danfse-conformidade --nt 1.02` e `--nt 1.03`; testes/cobertura; CHANGELOG; release v1.1.0 |
| M12 | NT 1.03.01 — correção do **Total de Ajustes do ISSQN** (`vAjusteBCISSQN` + `vCalcAjusteBCISSQN`, sem `vCalcAjusteBCIBSCBS`) |
