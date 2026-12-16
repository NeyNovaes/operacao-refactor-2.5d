#!/usr/bin/env bash
# Compila e abre o jogo (no WSL2 a janela aparece no Windows via WSLg).
set -euo pipefail
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
WORK="$HOME/work/atual"
source /etc/profile.d/go.sh 2>/dev/null || true
source "$HOME/.cargo/env" 2>/dev/null || true

"$REPO/tools/manutencao/sincronizar.sh" "$WORK"
cd "$WORK"
make build-go
(cd host_renderer && cargo build --release)

cat <<'EOF'

Controles: ←/→ ou A/D mover · Espaço pular · ↑/W ascender · J atacar · K defender
           E conversar · I/Tab menu · H elixir · C cinemática · R reiniciar · N nuvens · B pássaro · Esc sair
EOF
LD_LIBRARY_PATH="$WORK/build" ./host_renderer/target/release/host_renderer
