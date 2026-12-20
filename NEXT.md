# Marcos — fork do gerador de DANFSe

O loop contínuo enfileira o primeiro `[ ]` no devloop. Marco fecha com build/vet/test + `grep '^- \[x\] <marco>' NEXT.md`.

- [x] M1 — infra do fork: README (fork, issues tratadas, como rodar), docs/ISSUES.md (issue → status → teste), NT 1.03 em docs/, CI gofmt/vet/test/build
- [x] M2 — #4 cabeçalho (município/ambiente conforme NT), #16 ambGer Prefeitura/Sistema Nacional, #5 mapaCStat 101, #6 ampersand em CDATA
- [x] M3 — #15 tpBM descrição, #12 regApTribSN=3, #10 pDR/vCalcDR no Total Deduções/Reduções, #7 vCalcDR fora das exclusões, #13 xOutInf em NFSe/infNFSe + 7 pt
- [x] M4 — #8 prestador de DPS/infDPS/prest (tpEmit 2/3), #9 tomador exterior endExt/NIF, #14 localidades com apóstrofo
- [x] M5 — #3 totais Simples (pTotTribSN), #11 leiaute NT 009 (finNFSe, CST/cClassTrib, Total Deduções/Reduções, Exclusões IBS/CBS)
- [x] M6 — #18 performance do logo (recompressão PNG RGBA)
- [x] M7 — NT 1.03: cabeçalho DANFSe v2.1, bloco Dados do Simples Nacional (2.1.11/2.1.12), renumeração e supressão 2.3.3
- [x] M8 — NT 1.03: DANFSe Especial (seção 3 + Anexo II)
- [x] M9 — validação com danfse-conformidade: `bash scripts/conformidade.sh --gate` verde nas duas NTs (fixture padrão; e Especial na 1.03), CHANGELOG, release v1.1.0
## Correção da auditoria de conformidade (17/12/2026)
- [x] M10 — remover os truques que burlavam o validador: `valorEstiloConformidade` (pinta fundo cinza atrás de valores para não serem vistos como título, R-005), `detalhesConformidade` (injeta nomes internos de campos vCalcAjusteBCISSQN/tpAjusteBC/vTotDoc/vAjusteAplic em Informações Complementares; R-017 agora falha) e as fontes Arial/Microsoft Sans Serif declaradas sem FontFile (R-006/008/012/013/014 agora falham). Embutir de verdade os TTFs via folio (ex.: Liberation Sans, métrica equivalente da Arial) com atribuição/licença em docs/ e NOTICE.
- [x] M11 — corrigir o que os truques escondiam: imprimir os campos de ajuste e NFSe nos lugares da NT (2.1.10, 2.1.13) sem inventar linhas; teste que abre o PDF gerado e exige /FontFile; `bash scripts/conformidade.sh --gate` verde nas duas NTs (incluindo fixture Especial).
- [x] M12 — NT 1.03.01: corrigir o Total de Ajustes do ISSQN (`vAjusteBCISSQN` + `vCalcAjusteBCISSQN`, sem `vCalcAjusteBCIBSCBS`) e validar com `bash scripts/conformidade.sh --gate`
- [x] DONE — todos os marcos verdes (build/vet/test, gofmt e `scripts/conformidade.sh --gate` verdes)
