from __future__ import annotations

import json
from pathlib import Path

import librosa
import numpy as np


ROOT = Path(__file__).resolve().parents[1]
BGM = ROOT / "public" / "audio" / "bgm.mp3"
OUT = ROOT / "analysis"
FPS = 30
EXCERPT_SOURCE_BEAT = 37
EXCERPT_BEATS = 91
PICTURE_BEAT_ORIGIN_FRAME = 534


def main() -> None:
    y, sr = librosa.load(BGM, sr=None, mono=True)
    tempo_scalar, beat_times = librosa.beat.beat_track(
        y=y,
        sr=sr,
        tightness=400,
        units="time",
    )
    beats = np.asarray(beat_times, dtype=float)
    indices = np.arange(len(beats))
    period, beat0 = np.linalg.lstsq(
        np.vstack([indices, np.ones_like(indices)]).T,
        beats,
        rcond=None,
    )[0]
    bpm = 60.0 / period
    residual = beats - (beat0 + indices * period)

    rms = librosa.feature.rms(y=y, frame_length=2048, hop_length=512)[0]
    rms_times = librosa.times_like(rms, sr=sr)
    sections = []
    for start in range(0, int(len(y) / sr), 2):
        mask = (rms_times >= start) & (rms_times < start + 2)
        sections.append(
            {
                "start_sec": start,
                "end_sec": start + 2,
                "rms": round(float(np.mean(rms[mask])), 6) if mask.any() else 0.0,
            }
        )

    onsets = librosa.onset.onset_detect(
        y=y,
        sr=sr,
        units="time",
        backtrack=False,
    )
    onset_times = np.asarray(onsets, dtype=float)

    def grid_metrics(multiplier: float) -> dict:
        candidate_period = period * multiplier
        count = int((len(y) / sr - beat0) / candidate_period)
        grid = beat0 + np.arange(max(0, count)) * candidate_period
        distances = []
        for point in grid:
            if len(onset_times) == 0:
                continue
            distances.append(float(np.min(np.abs(onset_times - point))))
        distances_arr = np.asarray(distances, dtype=float)
        return {
            "period_sec": candidate_period,
            "grid_points": int(len(grid)),
            "match_within_15ms": round(
                float(np.mean(distances_arr <= 0.015)) if len(distances_arr) else 0.0,
                4,
            ),
            "mean_abs_ms": round(
                float(np.mean(distances_arr) * 1000) if len(distances_arr) else 0.0,
                2,
            ),
        }

    candidates = {
        "half": grid_metrics(0.5),
        "one": grid_metrics(1.0),
        "double": grid_metrics(2.0),
    }

    excerpt_start = beat0 + EXCERPT_SOURCE_BEAT * period
    excerpt_end = beat0 + (EXCERPT_SOURCE_BEAT + EXCERPT_BEATS) * period
    beat_data = {
        "track": "Cat Walk",
        "artist": "Arulo",
        "license": "Mixkit Stock Music Free License",
        "duration_sec": round(len(y) / sr, 6),
        "tempo_scalar_bpm": round(float(np.asarray(tempo_scalar).reshape(-1)[0]), 4),
        "bpm": round(float(bpm), 4),
        "period_sec": float(period),
        "beat0_sec": float(beat0),
        "residual_ms": {
            "max": round(float(np.max(np.abs(residual))) * 1000, 2),
            "mean": round(float(np.mean(np.abs(residual))) * 1000, 2),
        },
        "excerpt": {
            "source_beat_start": EXCERPT_SOURCE_BEAT,
            "source_beat_end": EXCERPT_SOURCE_BEAT + EXCERPT_BEATS,
            "beats": EXCERPT_BEATS,
            "start_sec": round(float(excerpt_start), 6),
            "end_sec": round(float(excerpt_end), 6),
            "duration_sec": round(float(excerpt_end - excerpt_start), 6),
        },
        "rms_2s": sections,
    }
    grid_drift = {
        "candidate_periods": candidates,
        "chosen": "one",
        "reason": (
            "1x is the fitted beat grid from tightness=400 beat tracking; "
            "its least-squares residual is below half a 30fps frame."
        ),
        "picture_origin_frame": PICTURE_BEAT_ORIGIN_FRAME,
        "fps": FPS,
    }

    OUT.mkdir(parents=True, exist_ok=True)
    (OUT / "beat_data.json").write_text(
        json.dumps(beat_data, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    (OUT / "grid_drift.json").write_text(
        json.dumps(grid_drift, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    print(
        f"BPM={bpm:.4f} t0={beat0:.6f}s T={period:.6f}s "
        f"residual_max={beat_data['residual_ms']['max']}ms "
        f"excerpt={excerpt_start:.4f}-{excerpt_end:.4f}s"
    )


if __name__ == "__main__":
    main()
