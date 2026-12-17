# Fontes embutidas no DANFSe

A NT 008 exige Arial para títulos/rótulos e Microsoft Sans Serif para o conteúdo.
O gerador embute TTFs de verdade via folio (`font.EmbeddedFont`), com subset e
`/FontFile2`, em vez de apenas renomear fontes padrão do PDF.

## Arquivos e atribuição

| arquivo | uso no PDF | origem |
|---|---|---|
| `internal/renderer/assets/fonts/LiberationSans-Bold.ttf` | `/BaseFont /Arial-BoldMT` | Liberation Sans 1.07.4, Bold |
| `internal/renderer/assets/fonts/LiberationSans-Regular.ttf` | `/BaseFont /MicrosoftSansSerif` | Liberation Sans 1.07.4, Regular |

Liberation Sans é metricamente equivalente à Arial. Os arquivos foram obtidos de
`pdfjs-dist/standard_fonts` (Mozilla pdf.js 5.4.296).

Copyright e licença:

- Digitized data copyright (c) 2010 Google Corporation, com Reserved Font Name
  Arimo, Tinos e Cousine.
- Copyright (c) 2012 Red Hat, Inc., com Reserved Font Name Liberation.
- Licenciado sob a SIL Open Font License, Version 1.1 — cópia completa em
  [`LICENSE-LIBERATION-SANS.txt`](LICENSE-LIBERATION-SANS.txt).

A atribuição também está no arquivo [`NOTICE`](../NOTICE) na raiz do repositório.
