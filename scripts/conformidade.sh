#!/usr/bin/env bash
# Valida o gerador DESTE worktree com o danfse-conformidade (repo nosso) contra a NT 008 v1.02 e v1.03
# (o perfil 1.03 aplica a correção da v1.03.01 para o Total de Ajustes do ISSQN).
# Uso:
#   scripts/conformidade.sh            # informativo: mostra o resumo, sai 0
#   scripts/conformidade.sh --gate     # gate: sai 1 se alguma regra falhar
# Env: CONFORMIDADE_DIR (default ~/repos/danfse-conformidade) ou CONFORMIDADE_BIN (binário pronto).
set -euo pipefail

GATE=0
for a in "$@"; do case "$a" in --gate) GATE=1;; esac; done

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONFDIR="${CONFORMIDADE_DIR:-$HOME/repos/danfse-conformidade}"
TMP="$(mktemp -d)"
SRV_PID=""
cleanup() { [ -n "$SRV_PID" ] && kill "$SRV_PID" 2>/dev/null || true; rm -rf "$TMP"; }
trap cleanup EXIT

if [ -n "${CONFORMIDADE_BIN:-}" ] && [ -x "$CONFORMIDADE_BIN" ]; then
  CONF="$CONFORMIDADE_BIN"
elif [ -d "$CONFDIR" ]; then
  (cd "$CONFDIR" && go build -o "$TMP/conf" ./cmd/danfse-conformidade)
  CONF="$TMP/conf"
else
  echo "danfse-conformidade nao encontrado (defina CONFORMIDADE_BIN ou CONFORMIDADE_DIR)" >&2
  exit 2
fi
[ -d "$CONFDIR/fixtures" ] || { echo "fixtures do danfse-conformidade ausentes em $CONFDIR/fixtures" >&2; exit 2; }

(cd "$REPO_DIR" && go build -o "$TMP/danfse" ./cmd/danfse)
PORT="$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')"
SERVER_PORT="$PORT" "$TMP/danfse" >"$TMP/server.log" 2>&1 &
SRV_PID=$!
for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$PORT/health/live" >/dev/null 2>&1 && break; sleep 0.25; done
if ! curl -sf "http://127.0.0.1:$PORT/health/live" >/dev/null 2>&1; then
  echo "gerador nao subiu:"; tail -5 "$TMP/server.log"; exit 2
fi

FAIL=0
run() {
  local fx="$1" nt="$2" rotulo="$3" saida xml
  xml="$CONFDIR/fixtures/$fx"
  if [ ! -f "$xml" ]; then
    xml="$REPO_DIR/scripts/fixtures/$fx"
  fi
  set +e
  saida=$("$CONF" check --xml "$xml" --generator "http://127.0.0.1:$PORT" --nt "$nt" \
            --report "$TMP/$rotulo.json" --html "$TMP/$rotulo.html" 2>&1 | tail -1)
  local rc=$?
  set -e
  echo "$fx (NT $nt): ${saida#resumo: }"
  if [ "$rc" -ne 0 ]; then FAIL=1; fi
  if [ "$GATE" = 1 ] && [ "$rc" -ne 0 ]; then
    python3 - "$TMP/$rotulo.json" <<'PY' 2>/dev/null || true
import json,sys
d=json.load(open(sys.argv[1]))
for r in d.get("results",[]):
    if r.get("status")=="FAIL":
        print("  %s | %s" % (r["id"], (r.get("evidence") or "")[:160].replace("\n"," ")))
PY
  fi
}

run homologacao_nt102.xml 1.02 nt102
run homologacao_nt103.xml 1.03 nt103
run especial_nt103.xml 1.03 especial

if [ "$GATE" = 1 ]; then exit "$FAIL"; fi
exit 0
