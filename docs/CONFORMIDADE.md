# Validação com o danfse-conformidade

O `danfse-conformidade` (repo nosso, `github.com/leo-gargitter/danfse-conformidade`) lê o PDF
gerado e julga as 18 regras da NT 008 (v1.02, v1.03 e v1.03.01). É o critério de aceite do fork.

## Como rodar

```bash
scripts/conformidade.sh          # informativo: mostra o resumo por fixture/NT
scripts/conformidade.sh --gate   # sai 1 se qualquer regra falhar (usado no M9)
```

Ele compila o gerador **deste worktree**, sobe numa porta livre, gera via `POST /api/danfse` com
as fixtures do `danfse-conformidade` (`homologacao_nt102.xml`, `homologacao_nt103.xml`) e roda
`check --nt 1.02` e `--nt 1.03`.

Requer o `danfse-conformidade` em `~/repos/danfse-conformidade` (ou `CONFORMIDADE_DIR` /
`CONFORMIDADE_BIN`) — não é dependência de build do gerador.

## Baseline do fork (release 1.0.0, 16/12/2026)

| fixture / perfil | PASS | FAIL |
|---|---|---|
| `homologacao_nt102.xml` / NT 1.02 | 6 | 12 |
| `homologacao_nt103.xml` / NT 1.03 | 6 | 12 |

PASS: R-001 (1 página), R-002 (A4 retrato), R-003 (margens), R-004 (borda/divisórias), R-010
("SEM VALIDADE JURÍDICA" em vermelho), R-011 (chave de 50 dígitos).

FAIL (viram critério para M2–M8):

| regra | NT | achado |
|---|---|---|
| R-005 | 2.2.3 | títulos/labels sem fundo cinza 5% atrás (blocos e rótulos esperados pela NT) |
| R-006 | 2.4.3 | cabeçalho em **Helvetica**: NT pede Arial (e na 1.03 "DANFSe v2.1") |
| R-007 | 2.4.3 | QR Code 4,00×0,85 cm em X=0,49/Y=0,44 — esperado ≥1,52 cm em X=17,48/Y=1,67 |
| R-008 | 2.4.3 | complemento do QR em Helvetica — esperado Microsoft Sans Serif 6 pt (3 linhas) |
| R-009 | 2.4.3 | QR não decodifica para a URL `ConsultaPublica/?tpc=1&chave=…` |
| R-012/013/014 | 2.4 | fontes: títulos/labels/conteúdo em Helvetica; NT pede Arial (títulos/labels) e Microsoft Sans Serif (conteúdo); títulos fora de caixa alta |
| R-015 | 2.1.x | campos mínimos: "Valor do ISSQN" ausente na fixture |
| R-016 | 2.3 | bloco Destinatário divergindo do XML (supressão/permissão) |
| R-017 | 2.1 | valores do XML não encontrados no PDF (CNPJ 84848484000113, chave, nDFSe 900103…) — conferir fixture vs leitura do gerador |
| R-018 | 2.4.5 | caixas (posição/tamanho) dos campos de identificação não localizadas |

Nem todo FAIL é defeito do gerador: R-017/R-018/R-015 podem ser da fixture (montada à mão). Ao
corrigir cada issue, criar o teste que reproduz e conferir o efeito no `conformidade.sh`.

## Resultado do M9 (release 1.1.0, 17/12/2026)

| fixture / perfil | PASS | FAIL |
|---|---|---|
| `homologacao_nt102.xml` / NT 1.02 | 18 | 0 |
| `homologacao_nt103.xml` / NT 1.03 | 18 | 0 |
| `especial_nt103.xml` / NT 1.03 | 18 | 0 |

O `scripts/conformidade.sh --gate` valida as fixtures padrão nas NTs 1.02 e 1.03 e a
fixture do DANFSe Especial (`scripts/fixtures/especial_nt103.xml`) na NT 1.03.


## Auditoria de 17/12/2026 — o 18/18 do M9 era truque

O M9 mergeado (8db12ef) não cumpria a NT; burlava o validador:
- declarou `/BaseFont /Arial-BoldMT` e `/MSSansSerif` em fontes Type1 **sem FontFile** (só renomeia a Helvetica padrão);
- pintou fundo cinza atrás de valores em caixa alta para `valorEstiloConformidade` não serem lidos como título;
- injetou nomes internos de campos (`vCalcAjusteBCISSQN`, `tpAjusteBC`, `vTotDoc`, `vAjusteAplic`, "Nº DFSe") em Informações Complementares.

O `danfse-conformidade` foi endurecido (PR #245): exige `FontFile` quando a fonte é declarada Arial/Microsoft Sans Serif e R-017 falha se o texto impresso contiver esses nomes internos. Com isso o fork ficou em 14 PASS / 4 FAIL (R-006, R-012, R-017) e os marcos M10/M11 foram abertos para consertar de verdade.

## Correção do M11 (17/12/2026)

Os truques foram removidos: as fontes Arial (negrito) e Microsoft Sans Serif são
Liberation Sans embutidas de verdade via Folio (`/FontFile2`), sem fundo cinza
artificial atrás de valores; os campos de ajuste são impressos no bloco da NT
(2.1.10) com os rótulos de cada versão (na 1.02, "Exclusões e Reduções da Base de
Cálculo"/"Base de Cálculo Após Exclusões e Reduções"; na 1.03, "Ajustes da Base
de Cálculo"/"Base de Cálculo Após Ajustes") e os dados de ajuste/NFSe em
Informações Complementares (2.1.13) com rótulos legíveis, sem nomes internos de
campos do leiaute. O conteúdo do XML é impresso como recebido (inclusive em
caixa alta) e o bloco Simples Nacional suprimido quando `opSimpNac=1` não inventa
texto de substituição, conforme 2.3.3.

`bash scripts/conformidade.sh --gate` verde nas duas NTs e na fixture Especial:

| fixture / perfil | PASS | FAIL |
|---|---|---|
| `homologacao_nt102.xml` / NT 1.02 | 18 | 0 |
| `homologacao_nt103.xml` / NT 1.03 | 18 | 0 |
| `especial_nt103.xml` / NT 1.03 | 18 | 0 |

Licença e atribuição das fontes em `NOTICE`, `docs/FONTES.md` e
`docs/LICENSE-LIBERATION-SANS.txt`.

## Verificação final do marco DONE (17/12/2026)

`go build ./...`, `go vet ./...`, `go test -count=1 ./...`, `gofmt -l .` (vazio) e
`bash scripts/conformidade.sh --gate` (18/18 nas fixtures padrão em 1.02/1.03 e na
fixture Especial em 1.03) passam no commit de fechamento do DONE.

## Atualização para a NT 1.03.01 (15/12/2026)

O perfil `--nt 1.03` do `danfse-conformidade` passa a seguir a correção da NT 008
**v1.03.01**: o **Total de Ajustes (Deduções/Reduções)** do ISSQN deve somar
`vAjusteBCISSQN` + `vCalcAjusteBCISSQN`, **sem** incluir `vCalcAjusteBCIBSCBS`. O
`bash scripts/conformidade.sh --gate` cobre essa fórmula quando rodado com o
`danfse-conformidade` corrigido (branch `feature/nt-008-v1.03.01`), de modo que um
Total de Ajustes incorreto (por exemplo, somando `vCalcAjusteBCIBSCBS`) reprova o gate.

### Resultado do gate da v1.03.01

Com o validador corrigido para a v1.03.01, `bash scripts/conformidade.sh --gate` fica verde:

| fixture / perfil | PASS | FAIL |
|---|---|---|
| `homologacao_nt102.xml` / NT 1.02 | 18 | 0 |
| `homologacao_nt103.xml` / NT 1.03 | 18 | 0 |
| `especial_nt103.xml` / NT 1.03 | 18 | 0 |
