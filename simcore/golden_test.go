package main

// Teste de caracterização (golden master) da Operação Refactor 2.5D.
//
// Ele grava uma impressão digital (FNV-1a 64) de TODOS os snapshots que
// StepInternal produz para roteiros fixos de entrada. O roteiro usa apenas a
// fronteira pública da simulação: bitmask de entrada -> []Snapshot (32 bytes).
// Por isso ele independe da organização interna e prova que a refatoração
// preservou o contrato observável, bit a bit.
//
// Gerar o baseline (somente no código ANTES da refatoração):
//   GOLDEN_UPDATE=1 go test -run TestGoldenTrace ./...
// Verificar (antes e depois):
//   go test -run TestGoldenTrace ./...

import (
	"bufio"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

// Bits de entrada usados pelo roteiro. Valores literais de propósito: o teste
// registra o contrato binário existente e não depende de constantes que a
// refatoração venha a criar ou renomear.
const (
	gLeft    uint32 = 1 << 0
	gRight   uint32 = 1 << 1
	gJump    uint32 = 1 << 2
	gParry   uint32 = 1 << 3
	gAscend  uint32 = 1 << 4
	gAttack  uint32 = 1 << 5
	gTalk    uint32 = 1 << 6
	gMenu    uint32 = 1 << 7
	gPotion  uint32 = 1 << 8
	gCine    uint32 = 1 << 9
	gRestart uint32 = 1 << 10
)

type step struct {
	mask   uint32
	repeat int
}

// policy permite roteiros que reagem ao snapshot anterior (como um jogador).
// Recebe somente o que a ABI expõe: o buffer de saída.
type policy func(tick int, out []Snapshot) uint32

type scenario struct {
	name   string
	script []step
	auto   policy
	ticks  int
}

func goldenScenarios() []scenario {
	return []scenario{
		{
			// Movimento, pulo, coyote, dash (toque duplo), ataque no ar,
			// combo de três golpes, defesa e ascensão sob plataforma.
			name: "locomocao_e_combate",
			script: []step{
				{0, 10}, {gRight, 30}, {gRight | gJump, 1}, {gRight, 40},
				{0, 5}, {gLeft, 1}, {0, 2}, {gLeft, 1}, {gLeft, 20},
				{gJump, 1}, {0, 8}, {gAttack, 1}, {0, 40},
				{gAttack, 60}, {0, 20}, {gParry, 1}, {0, 30},
				{gRight, 12}, {gAscend, 1}, {0, 40}, {gLeft, 25}, {0, 30},
			},
		},
		{
			// Aliado Caelum (x=280): conversa, presente único, repetição da
			// conversa (idempotência do presente), menu, elixir e cinemática.
			name: "aliado_menu_elixir_cinematica",
			script: []step{
				{gRight, 30}, {0, 5}, {gTalk, 1}, {0, 5}, {gTalk, 1}, {0, 5},
				{gTalk, 1}, {0, 5}, {gTalk, 1}, {0, 5},
				{gMenu, 1}, {gRight, 20}, {gMenu, 1}, {0, 5},
				{gPotion, 1}, {0, 5},
				{gCine, 1}, {gRight | gAttack, 200}, {gCine, 1}, {0, 5},
				{gCine, 1}, {0, 1100}, {gRight, 20},
			},
		},
		{
			// Derrota: parado diante do primeiro guardião, depois reinício.
			name: "derrota_e_reinicio",
			script: []step{
				{gRight, 125}, {0, 1500}, {gRight, 10}, {gRestart, 1}, {0, 30},
				{gRight, 30},
			},
		},
		{
			// Jornada completa por política reativa (igual à de
			// TestCompleteJourney, mas lendo só o snapshot): oito guardiões,
			// elixires, subida de nível, vitória e reinício.
			name:  "jornada_completa",
			ticks: 4000,
			auto: func(tick int, out []Snapshot) uint32 {
				hud := out[25]
				if hud.State == 5 { // vitória
					return gRestart
				}
				cmd := gRight | gAttack
				if out[16].HP < 62 && tick%2 == 0 {
					cmd |= gPotion
				}
				return cmd
			},
		},
	}
}

func runScenario(s scenario) (hash uint64, ticks int, last [MaxEntities]Snapshot) {
	InitCore()
	var buf [MaxEntities]Snapshot
	h := fnv.New64a()
	const dt float32 = 1.0 / 60.0
	emit := func(mask uint32) {
		n := StepInternal(mask, dt, buf[:])
		fmt.Fprintf(h, "%d|", n)
		h.Write(unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), int(n)*int(unsafe.Sizeof(Snapshot{}))))
		ticks++
	}
	if s.auto != nil {
		// No tick 0 ainda não há snapshot: o jogador começa com 100 HP,
		// então a política equivale a avançar atacando.
		emit(gRight | gAttack)
		for i := 1; i < s.ticks; i++ {
			emit(s.auto(i, buf[:]))
		}
	} else {
		for _, st := range s.script {
			for r := 0; r < st.repeat; r++ {
				emit(st.mask)
			}
		}
	}
	return h.Sum64(), ticks, buf
}

func summary(name string, hash uint64, ticks int, b [MaxEntities]Snapshot) string {
	p, hud := b[16], b[25]
	return fmt.Sprintf("%s hash=%016x ticks=%d player_x=%.3f player_y=%.3f hp=%d xp=%.0f potions=%.0f mode=%d",
		name, hash, ticks, p.X, p.Y, p.HP, hud.X, hud.Y, hud.State)
}

func TestGoldenTrace(t *testing.T) {
	path := filepath.Join("testdata", "golden_trace.txt")
	var got []string
	for _, s := range goldenScenarios() {
		hash, ticks, last := runScenario(s)
		got = append(got, summary(s.name, hash, ticks, last))
	}

	if os.Getenv("GOLDEN_UPDATE") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.Join(got, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("golden atualizado: %s", path)
		for _, l := range got {
			t.Log(l)
		}
		return
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("golden ausente (%v); gere no código de baseline com GOLDEN_UPDATE=1", err)
	}
	defer f.Close()
	var want []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" {
			want = append(want, l)
		}
	}
	if len(want) != len(got) {
		t.Fatalf("número de cenários: golden=%d atual=%d", len(want), len(got))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("REGRESSÃO no cenário %d\n  esperado: %s\n  obtido:   %s", i, want[i], got[i])
		}
	}
}

// Sanidade do próprio teste: a simulação é determinística para a mesma entrada.
func TestGoldenDeterminism(t *testing.T) {
	for _, s := range goldenScenarios() {
		a, _, _ := runScenario(s)
		b, _, _ := runScenario(s)
		if a != b {
			t.Fatalf("%s não determinístico: %x != %x", s.name, a, b)
		}
	}
}
