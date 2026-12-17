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
- [x] DONE — todos os marcos verdes (build/vet/test, gofmt e `scripts/conformidade.sh --gate` verdes)
