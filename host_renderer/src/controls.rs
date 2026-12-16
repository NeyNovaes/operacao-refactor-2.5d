//! Teclado -> bitmask de entrada do SIMCORE.
//!
//! Única fonte do mapeamento de teclas, alinhada à tabela do README.
//! Os bits são definidos em `ffi.rs` (espelho de `simcore/contract.go`).

use crate::ffi;
use winit::keyboard::KeyCode;

pub fn input_bit(key: KeyCode) -> u32 {
    match key {
        KeyCode::ArrowLeft | KeyCode::KeyA => ffi::INPUT_LEFT,
        KeyCode::ArrowRight | KeyCode::KeyD => ffi::INPUT_RIGHT,
        KeyCode::Space => ffi::INPUT_JUMP,
        KeyCode::ArrowUp | KeyCode::KeyW => ffi::INPUT_ASCEND,
        KeyCode::KeyJ => ffi::INPUT_ATTACK,
        KeyCode::KeyK => ffi::INPUT_PARRY,
        KeyCode::KeyE => ffi::INPUT_TALK,
        KeyCode::KeyI | KeyCode::Tab => ffi::INPUT_MENU,
        KeyCode::KeyH => ffi::INPUT_ELIXIR,
        KeyCode::KeyC => ffi::INPUT_CINEMATIC,
        KeyCode::KeyR => ffi::INPUT_RESTART,
        _ => 0,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const README_KEYS: [KeyCode; 16] = [
        KeyCode::ArrowLeft,
        KeyCode::KeyA,
        KeyCode::ArrowRight,
        KeyCode::KeyD,
        KeyCode::Space,
        KeyCode::ArrowUp,
        KeyCode::KeyW,
        KeyCode::KeyJ,
        KeyCode::KeyK,
        KeyCode::KeyE,
        KeyCode::KeyI,
        KeyCode::Tab,
        KeyCode::KeyH,
        KeyCode::KeyC,
        KeyCode::KeyR,
        KeyCode::KeyM, // áudio: anunciado no README, sem bit de simulação
    ];

    #[test]
    fn every_simulation_bit_is_reachable_from_the_keyboard() {
        let reachable = README_KEYS.iter().fold(0, |acc, &k| acc | input_bit(k));
        assert_eq!(reachable, (1 << 11) - 1, "bits 0..10 devem ter tecla");
    }

    #[test]
    fn each_key_sends_at_most_one_bit() {
        for k in README_KEYS {
            assert!(input_bit(k).count_ones() <= 1, "{k:?}");
        }
    }

    #[test]
    fn unrelated_keys_send_nothing() {
        for k in [KeyCode::KeyN, KeyCode::KeyB, KeyCode::Escape, KeyCode::KeyZ] {
            assert_eq!(input_bit(k), 0, "{k:?}");
        }
    }
}
