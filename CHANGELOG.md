# Changelog

As mudanças notáveis deste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/).

## [Unreleased]

### Adicionado

- PDF oficial da NT 008 v1.03.01 (15/12/2026) em
  `docs/nt-008-se-cgnfse-danfse-20261215-v-1-03-01.pdf`; a v1.03 permanece como histórico.

### Corrigido

- Fórmula do "Total de Ajustes (Deduções/Reduções)" conforme a NT 008 v1.03.01:
  passa a somar `vAjusteBCISSQN` + `vCalcAjusteBCISSQN`, sem `vCalcAjusteBCIBSCBS`.
- Conformidade da NT 1.03.01: gate verde — `homologacao_nt103.xml` e `especial_nt103.xml`
  (NT 1.03) e `homologacao_nt102.xml` (NT 1.02) com **18 PASS / 0 FAIL** cada.

## [1.1.0] - 2026-12-17

Release do fork com as correções das issues do upstream e o suporte à NT 008 v1.03.

### Adicionado

- Suporte à NT 008 v1.03: cabeçalho `DANFSe v2.1`, bloco Dados do Simples Nacional,
  renumeração e supressão 2.3.3, e DANFSe Especial (seção 3 e Anexo II).
- Validação de conformidade com `danfse-conformidade` para as NTs 1.02 e 1.03,
  incluindo fixture do DANFSe Especial, via `scripts/conformidade.sh --gate`.
- Documentação do fork: `docs/ISSUES.md`, `docs/CONFORMIDADE.md` e NT 1.03 em `docs/`.

### Corrigido

- Cabeçalho (município/ambiente/versão), `ambGer`, `mapaCStat` 101 e `&` em CDATA.
- `tpBM`, `regApTribSN=3`, `pDR`/`vCalcDR`, exclusões IBS/CBS e `xOutInf`.
- Prestador via `DPS/infDPS/prest`, tomador exterior (`endExt`/NIF) e localidades com apóstrofo.
- Totais do Simples (`pTotTribSN`), leiaute NT 009 e performance do logo (#18).
- Tipografia e layout do DANFSe (Arial/Microsoft Sans Serif, QR Code como imagem,
  caixas do bloco de identificação, fundos cinza e rótulos da NT).
- Preenchimento de valores de ajustes da base de cálculo, PIS/COFINS e `nDFSe`
  exigidos pela conferência com o XML.

### Conformidade

- `homologacao_nt102.xml` (NT 1.02): 18 PASS, 0 FAIL.
- `homologacao_nt103.xml` (NT 1.03): 18 PASS, 0 FAIL.
- `especial_nt103.xml` (NT 1.03): 18 PASS, 0 FAIL.
