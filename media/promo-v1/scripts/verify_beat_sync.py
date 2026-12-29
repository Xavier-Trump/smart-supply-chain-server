from __future__ import annotations

import argparse
import json
import shutil
import subprocess
from pathlib import Path

import librosa
import numpy as np


ROOT = Path(__file__).resolve().parents[1]
SR = 48000
FPS = 30
BEAT0 = 0.7084993589965698
BEAT_SEC = 0.4615577666524465
EXCERPT_SOURCE_BEAT = 37
BGM_START_FROM_FRAME = 535
CUT_BEATS = [0, 14, 26, 41, 57, 73, 91]
CUT_FRAMES = [0, 193, 360, 567, 789, 1010, 1260]


def ffmpeg_binary() -> str:
    found = shutil.which("ffmpeg")
    if found:
        return found
    import imageio_ffmpeg

    return imageio_ffmpeg.get_ffmpeg_exe()


def decode_mono(ffmpeg: str, path: Path, sr: int = SR) -> np.ndarray:
    raw = subprocess.check_output(
        [
            ffmpeg,
            "-v",
            "error",
            "-i",
            str(path),
            "-vn",
            "-f",
            "f32le",
            "-ac",
            "1",
            "-ar",
            str(sr),
            "pipe:1",
        ]
    )
    return np.frombuffer(raw, dtype="<f4").astype(np.float64).copy()


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--mp4", default=str(ROOT / "out/promo.mp4"))
    parser.add_argument("--bgm", default=str(ROOT / "public/audio/bgm.mp3"))
    parser.add_argument(
        "--out", default=str(ROOT / "analysis/beat_sync_report.json")
    )
    args = parser.parse_args()

    ffmpeg = ffmpeg_binary()
    output = decode_mono(ffmpeg, Path(args.mp4))
    source = decode_mono(ffmpeg, Path(args.bgm))

    start_sec = BGM_START_FROM_FRAME / FPS
    start_sample = round(start_sec * SR)
    template_len = round(16 * SR)
    template = source[start_sample : start_sample + template_len]
    region_len = min(len(output), round(22 * SR))
    region = output[:region_len]
    nfft = 1 << (len(region) + len(template) - 1).bit_length()
    conv = np.fft.irfft(
        np.fft.rfft(region, nfft) * np.fft.rfft(template[::-1], nfft),
        nfft,
    )
    corr = conv[len(template) - 1 : len(template) - 1 + (len(region) - len(template) + 1)]
    nominal = round(1.28 * SR / FPS)
    low = max(0, nominal - 6000)
    high = min(len(corr), nominal + 6000)
    best = low + int(np.argmax(corr[low:high]))
    # Normalize correlation coefficient at best lag.
    segment = region[best : best + len(template)]
    corr_coef = float(np.corrcoef(segment, template)[0, 1])
    lag_sec = best / SR
    lag_frames = lag_sec * FPS

    alignment = []
    for beat, frame in zip(CUT_BEATS, CUT_FRAMES):
        source_beat_sec = BEAT0 + (EXCERPT_SOURCE_BEAT + beat) * BEAT_SEC
        output_beat_sec = source_beat_sec - start_sec + lag_sec
        measured_beat_frame = output_beat_sec * FPS
        error = frame - measured_beat_frame
        alignment.append(
            {
                "beat": beat,
                "cut_frame": frame,
                "measured_beat_frame": round(measured_beat_frame, 4),
                "error_frames": round(error, 4),
            }
        )

    # Independent beat-track sanity check on the rendered mix.
    tempo_scalar, tracked = librosa.beat.beat_track(
        y=output,
        sr=SR,
        tightness=400,
        units="time",
    )
    tracked = np.asarray(tracked, dtype=float)
    idx = np.arange(len(tracked))
    fit_period, fit_t0 = np.linalg.lstsq(
        np.vstack([idx, np.ones_like(idx)]).T, tracked, rcond=None
    )[0]

    report = {
        "bgm": "Cat Walk — Arulo — Mixkit Stock Music Free License",
        "source_beat0_sec": BEAT0,
        "beat_period_sec": BEAT_SEC,
        "excerpt_source_beat": EXCERPT_SOURCE_BEAT,
        "bgm_start_from_frame": BGM_START_FROM_FRAME,
        "bgm_start_from_sec": round(start_sec, 6),
        "measured_output_audio_lag_samples": best,
        "measured_output_audio_lag_sec": round(lag_sec, 6),
        "measured_output_audio_lag_frames": round(lag_frames, 4),
        "bgm_correlation_coefficient": round(corr_coef, 4),
        "max_abs_cut_error_frames": round(
            max(abs(item["error_frames"]) for item in alignment), 4
        ),
        "pass_le_1f": all(abs(item["error_frames"]) <= 1.0 for item in alignment),
        "pass_le_3f": all(abs(item["error_frames"]) <= 3.0 for item in alignment),
        "cut_alignment": alignment,
        "output_beat_track_check": {
            "tempo_scalar_bpm": round(float(np.asarray(tempo_scalar).reshape(-1)[0]), 3),
            "fitted_bpm": round(60.0 / float(fit_period), 3),
            "fitted_t0_sec": round(float(fit_t0), 4),
            "beats_detected": int(len(tracked)),
        },
    }
    out = Path(args.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps({k: v for k, v in report.items() if k != "cut_alignment"}, ensure_ascii=False, indent=2))
    for item in alignment:
        print(item)


if __name__ == "__main__":
    main()
