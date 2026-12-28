from __future__ import annotations

import re
import subprocess
import wave
from math import pi
from pathlib import Path

import imageio_ffmpeg
import numpy as np


ROOT = Path(__file__).resolve().parents[1]
SR = 48000
FPS = 30
DURATION = 46.0
N = int(DURATION * SR)
FFMPEG = imageio_ffmpeg.get_ffmpeg_exe()
OUT = ROOT / "public" / "audio" / "bgm.wav"
VOICE = ROOT / "public" / "audio" / "voice-mix.wav"
TAU = 2 * pi
rng = np.random.default_rng(1268)
time_all = np.arange(N, dtype=np.float64) / SR


def tone(note: float) -> float:
    return 440.0 * 2 ** ((note - 69) / 12)


def curve(x: np.ndarray) -> np.ndarray:
    q = np.clip(x, 0, 1)
    return q * q * (3 - 2 * q)


def fade_window(length: int, attack: float, release: float) -> np.ndarray:
    t = np.arange(length, dtype=np.float64) / SR
    return curve(t / max(attack, 1e-4)) * curve((t[-1] - t) / max(release, 1e-4))


def add(track: np.ndarray, at: float, sound: np.ndarray, gain: float, pan: float = 0.0) -> None:
    start = round(at * SR)
    length = min(len(sound), N - start)
    if length <= 0:
        return
    track[start : start + length, 0] += gain * np.sqrt(1 - pan) * sound[:length]
    track[start : start + length, 1] += gain * np.sqrt(1 + pan) * sound[:length]


def pad(track: np.ndarray, at: float, note: float, pan: float, gain: float) -> None:
    length = round(3.05 * SR)
    t = np.arange(length, dtype=np.float64) / SR
    f = tone(note)
    env = fade_window(length, 0.34 if at > 1 else 0.12, 0.92)
    attack_shift = 0.11 if at > 1 else 0.015
    env *= curve((t + attack_shift) / 0.4)
    wobble = 0.12 * np.sin(TAU * 0.31 * t + pan * 1.8)
    wave = (
        np.sin(TAU * f * (1 + 0.0018) * t + wobble)
        + 0.42 * np.sin(TAU * f * (1 - 0.0013) * t + 0.7)
        + 0.16 * np.sin(TAU * f * 2.002 * t + 0.2)
        + 0.07 * np.sin(TAU * f * 3.0 * t)
    )
    add(track, at, wave * env, gain, pan)


def mallet(track: np.ndarray, at: float, note: float, pan: float, gain: float) -> None:
    length = round(2.2 * SR)
    t = np.arange(length, dtype=np.float64) / SR
    f = tone(note)
    bell = (
        0.88 * np.sin(TAU * f * t)
        + 0.22 * np.sin(TAU * f * 1.003 * t + 0.4)
        + 0.20 * np.sin(TAU * f * 2.01 * t) * np.exp(-t / 0.16)
        + 0.07 * np.sin(TAU * f * 4.0 * t) * np.exp(-t / 0.075)
    )
    env = fade_window(length, 0.006, 0.35) * np.exp(-t / 0.54)
    add(track, at, bell * env, gain, pan)
    add(track, at + 0.375, bell * env, gain * 0.15, -0.8 * pan)


def sub_bass(track: np.ndarray, at: float, note: float, duration: float, gain: float) -> None:
    length = round(duration * SR)
    t = np.arange(length, dtype=np.float64) / SR
    phase = TAU * tone(note) * t
    wave = np.sin(phase) + 0.26 * np.sin(2 * phase) + 0.06 * np.sin(3 * phase + 0.2)
    env = fade_window(length, 0.045, 0.18) * (0.5 + 0.5 * np.exp(-4.2 * t))
    add(track, at, wave * env, gain)


def noise_sweep(track: np.ndarray, at: float, duration: float, gain: float, pan: float) -> None:
    length = round(duration * SR)
    t = np.arange(length, dtype=np.float64) / SR
    noise = rng.standard_normal(length)
    # Deterministic one-pole band shaping avoids FFT edge artifacts.
    smooth = np.convolve(noise, np.ones(64) / 64, mode="same")
    smooth = smooth - np.convolve(smooth, np.ones(512) / 512, mode="same")
    env = np.sin(np.pi * np.clip(t / duration, 0, 1)) ** 2
    add(track, at, smooth * env, gain, pan)


music = np.zeros((N, 2), dtype=np.float64)

# Original 120-bpm ambient underscore. Soft pulse and glass mallets only; no
# dominant kick/snare layer, so voice remains the timing and information lead.
chords = [
    (53, (57, 60, 64, 67)),
    (50, (57, 62, 65, 69)),
    (48, (55, 60, 64, 67)),
    (55, (59, 62, 64, 67)),
    (57, (57, 64, 69, 72)),
    (50, (57, 62, 64, 69)),
    (53, (57, 60, 65, 69)),
    (55, (59, 62, 67, 71)),
    (48, (55, 60, 64, 67)),
    (57, (57, 64, 69, 72)),
    (53, (57, 60, 65, 69)),
    (50, (57, 62, 65, 69)),
]

for bar in range(23):
    at = bar * 2.0
    root, chord = chords[bar % len(chords)]
    intensity = 0.55 if at < 9.5 or at > 40.8 else 1.0
    for i, note in enumerate(chord):
        pad(music, at + i * 0.022, note, (-0.68, 0.34, -0.3, 0.68)[i], 0.052 * intensity)
    sub_bass(music, at + 0.01, root, 1.94, 0.19 * intensity)
    if 2 <= bar <= 20:
        pattern = ((0, 0.0), (2, 0.5), (1, 1.0), (3, 1.5), (2, 1.78))
        for j, (degree, offset) in enumerate(pattern):
            if (bar + j) % 3 != 0:
                mallet(
                    music,
                    at + offset,
                    chord[degree] + 12,
                    (-0.45, 0.32, 0.08, -0.32, 0.42)[j],
                    0.048 * intensity,
                )
    if bar in (4, 7, 10, 13, 16, 19, 21):
        for offset, degree in ((0.25, 2), (0.75, 3), (1.5, 1)):
            mallet(music, at + offset, chord[degree] + 12, -0.25 if degree % 2 else 0.25, 0.048 * intensity)

for at, duration, pan in (
    (0.0, 1.3, -0.3),
    (5.55, 1.1, 0.35),
    (9.45, 1.2, -0.25),
    (13.75, 1.2, 0.25),
    (24.1, 1.25, -0.25),
    (29.28, 1.2, 0.3),
    (40.95, 1.5, -0.1),
):
    noise_sweep(music, at, duration, 0.085, pan)

# Long final air pad, kept clean for the brand lockup.
for i, note in enumerate((57, 64, 69, 73, 76)):
    pad(music, 43.0 + i * 0.04, note, (-0.6, -0.25, 0.12, 0.46, 0.7)[i], 0.046)

# Read the already mixed narration and duck the music under speech.
with wave.open(str(VOICE), "rb") as wav_in:
    voice = np.frombuffer(wav_in.readframes(wav_in.getnframes()), dtype="<i2").astype(np.float64)
    voice = voice.reshape(-1, 2)[:, 0] / 32768.0
voice_abs = np.abs(voice[:N])
kernel = round(0.33 * SR)
half = kernel // 2
padded = np.pad(voice_abs, (half, kernel - half))
cumulative = np.concatenate(([0.0], np.cumsum(padded)))
envelope = (cumulative[kernel : kernel + N] - cumulative[:N]) / kernel
speaking = curve((envelope - 0.006) / 0.018)
duck = 1.0 - 0.50 * speaking
music *= duck[:, None]

# Gentle edge fades.
fade_in = np.minimum(time_all / 0.55, 1.0)
fade_out = np.minimum((DURATION - time_all) / 1.1, 1.0)
music *= (fade_in * fade_out)[:, None]


def measure(stereo: np.ndarray) -> float:
    result = subprocess.run(
        [
            FFMPEG,
            "-hide_banner",
            "-nostats",
            "-f",
            "f32le",
            "-ar",
            str(SR),
            "-ac",
            "2",
            "-i",
            "-",
            "-af",
            "ebur128=peak=true:framelog=verbose",
            "-f",
            "null",
            "-",
        ],
        input=stereo.astype("<f4").tobytes(),
        capture_output=True,
        check=True,
    )
    summary = result.stderr.decode(errors="replace").split("Summary:")[-1]
    return float(re.search(r"I:\s+([-0-9.]+)\s+LUFS", summary)[1])


target_lufs = -25.5
music *= 10 ** ((target_lufs - measure(music)) / 20)
peak = float(np.max(np.abs(music)))
if peak > 0.45:
    music *= 0.45 / peak
pcm = np.int16(np.clip(music, -1, 1) * 32767)
with wave.open(str(OUT), "wb") as wav:
    wav.setnchannels(2)
    wav.setsampwidth(2)
    wav.setframerate(SR)
    wav.writeframes(pcm.tobytes())
print(
    {
        "output": str(OUT),
        "integrated_lufs": round(measure(music), 2),
        "sample_peak_dbfs": round(20 * np.log10(max(np.max(np.abs(music)), 1e-9)), 2),
    }
)
