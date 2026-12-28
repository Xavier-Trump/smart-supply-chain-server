from __future__ import annotations

import argparse
import json
import math
import re
import shutil
import subprocess
from datetime import datetime, timezone
from pathlib import Path

import numpy as np


ROOT = Path(__file__).resolve().parents[1]
FPS = 30
SR = 48000
SAMPLES_PER_FRAME = SR // FPS

PROBE_IDS = (
    "open-switch",
    "open-hero-rise",
    "open-hero-land",
    "approval-finance-pass",
    "approval-merge",
    "outro-impact",
)


def ffmpeg_binary() -> str:
    found = shutil.which("ffmpeg")
    if found:
        return found
    import imageio_ffmpeg

    return imageio_ffmpeg.get_ffmpeg_exe()


def decode_audio(ffmpeg: str, path: Path) -> np.ndarray:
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
            "2",
            "-ar",
            str(SR),
            "pipe:1",
        ]
    )
    return np.frombuffer(raw, dtype="<f4").reshape(-1, 2).astype(np.float64).copy()


def js_round(value: float) -> int:
    return math.floor(value + 0.5)


def beat_f(beat: int) -> int:
    beat0 = 0.7084993589965698
    period = 0.4615577666524465
    relative = beat0 + 37 * period - 534 / FPS
    return js_round((relative + beat * period) * FPS)


def load_project() -> tuple[float, dict[str, float], dict[str, int], list[dict]]:
    manifest = json.loads(
        (ROOT / "public/audio/sfx/audio-manifest.json").read_text(encoding="utf-8")
    )
    peak_lag = {
        asset["file"]: asset["analysis"]["energy_peak_seconds"] * FPS
        for asset in manifest["assets"]
    }
    timeline = (ROOT / "src/timeline.ts").read_text(encoding="utf-8")
    match = re.search(r"OUTPUT_AUDIO_OFFSET_F\s*=\s*([0-9.]+)", timeline)
    if not match:
        raise ValueError("OUTPUT_AUDIO_OFFSET_F not found")
    output_offset = float(match.group(1))

    shots: dict[str, int] = {}
    for key, start_beat, _end_beat in re.findall(
        r"(\w+):\s*\{\s*from:\s*beatF\((\d+)\),\s*to:\s*beatF\((\d+)\)",
        timeline,
    ):
        shots[key] = beat_f(int(start_beat))

    sound = (ROOT / "src/sound.ts").read_text(encoding="utf-8")
    cues: list[dict] = []
    cue_pat = re.compile(
        r"cue\(\s*'([^']+)',\s*SHOTS\.(\w+)\.from \+ (\d+),\s*'([^']+)',\s*([0-9.]+),\s*(\d+),\s*'[^']*'(?:,\s*SHOTS\.\w+\.from \+ (\d+))?,?\s*\)",
        re.S,
    )
    for cid, shot, relative, file, volume, duration, direct in cue_pat.findall(sound):
        target = shots[shot] + int(relative)
        direct_from = shots[shot] + int(direct) if direct else None
        cues.append(
            {
                "id": cid,
                "shot": shot,
                "target_frame": target,
                "file": file,
                "src": f"audio/sfx/{file}",
                "volume": float(volume),
                "duration": int(duration),
                "direct_from": direct_from,
            }
        )
    wipe_pat = re.compile(
        r"wipe\(\s*'([^']+)',\s*SHOTS\.(\w+)\.from,\s*([0-9.]+),\s*'[^']*'\s*\)",
        re.S,
    )
    for cid, shot, volume in wipe_pat.findall(sound):
        cues.append(
            {
                "id": cid,
                "shot": shot,
                "target_frame": shots[shot],
                "file": "fs-179780.mp3",
                "src": "audio/sfx/fs-179780.mp3",
                "volume": float(volume),
                "duration": 42,
                "direct_from": None,
            }
        )
    order = [
        "open-switch",
        "open-hero-rise",
        "open-hero-land",
        "cut-open-request",
        "request-typing",
        "cut-request-functions",
        "functions-select",
        "cut-functions-workflow",
        "workflow-board-in",
        "workflow-check",
        "cut-workflow-approval",
        "approval-finance-pass",
        "approval-purchase-pass",
        "approval-merge",
        "cut-approval-outro",
        "outro-riser",
        "outro-impact",
        "outro-shimmer",
    ]
    by_id = {cue["id"]: cue for cue in cues}
    if set(by_id) != set(order):
        raise ValueError(f"cue mismatch: parsed {sorted(by_id)}")
    return output_offset, peak_lag, shots, [by_id[key] for key in order]


def measure_cue(
    output: np.ndarray,
    source: np.ndarray,
    nominal_start_sample: int,
    search_frames: float,
    duration_frames: int,
) -> dict:
    max_len = duration_frames * SAMPLES_PER_FRAME
    template_full = source[:max_len] if len(source) > max_len else source
    length = len(template_full)
    radius = round(search_frames * SAMPLES_PER_FRAME)
    begin = max(0, nominal_start_sample - radius)
    end = min(len(output), nominal_start_sample + length + radius)
    if end - begin < length:
        return {"error": "window_too_short"}

    correlation_sum = None
    energy_sum = None
    for channel in range(2):
        template = template_full[:, channel]
        region = output[begin:end, channel]
        nfft = 1 << (len(region) + length - 1).bit_length()
        conv = np.fft.irfft(
            np.fft.rfft(region, nfft) * np.fft.rfft(template[::-1], nfft),
            nfft,
        )
        corr = conv[length - 1 : length - 1 + (len(region) - length + 1)]
        cumulative = np.cumsum(np.r_[0.0, region * region])
        energy = cumulative[length:] - cumulative[:-length]
        template_energy = float(np.dot(template, template))
        if correlation_sum is None:
            correlation_sum = np.zeros(len(corr))
            energy_sum = np.zeros(len(corr))
        correlation_sum += corr / math.sqrt(template_energy + 1e-20)
        energy_sum += energy

    normalized = correlation_sum / (
        math.sqrt(2.0) * np.sqrt(np.maximum(energy_sum, 1e-20))
    )
    # Ignore float-noise correlations in digitally silent windows.
    normalized[energy_sum < 1e-7] = 0.0
    normalized = np.clip(normalized, -1.0, 1.0)
    starts = np.arange(begin, begin + len(normalized))
    valid = (np.abs(starts - nominal_start_sample) <= radius) & (
        starts + length <= len(output)
    )
    candidates = np.where(valid)[0]
    best_index = int(candidates[np.argmax(normalized[candidates])])
    best_start = int(starts[best_index])

    segment = output[best_start : best_start + length]
    gains: list[float] = []
    sfx_power = 0.0
    bed_power = 0.0
    peak = 0.0
    for channel in range(2):
        template = template_full[:, channel]
        observed = segment[:, channel]
        denom = float(np.dot(template, template))
        gain = float(np.dot(observed, template) / max(denom, 1e-20))
        isolated = gain * template
        residual = observed - isolated
        gains.append(gain)
        peak = max(peak, float(np.max(np.abs(isolated))))
        sfx_power += float(np.sum(isolated * isolated))
        bed_power += float(np.sum(residual * residual))

    sfx_rms = 10.0 * math.log10(max(sfx_power / (length * 2), 1e-20))
    bed_rms = 10.0 * math.log10(max(bed_power / (length * 2), 1e-20))
    sfx_peak = 20.0 * math.log10(max(peak, 1e-12))
    return {
        "correlation": round(float(normalized[best_index]), 4),
        "measured_start_sample": best_start,
        "measured_offset_samples": best_start - nominal_start_sample,
        "got_frames": round(best_start / SAMPLES_PER_FRAME, 4),
        "gain_left": round(gains[0], 4),
        "gain_right": round(gains[1], 4),
        "sfx_peak_dbfs": round(sfx_peak, 2),
        "sfx_rms_dbfs": round(sfx_rms, 2),
        "residual_bed_rms_dbfs": round(bed_rms, 2),
        "sfx_peak_above_bed_rms_db": round(sfx_peak - bed_rms, 2),
    }


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--mp4", default=str(ROOT / "out/promo.mp4"))
    parser.add_argument(
        "--out-json", default=str(ROOT / "out/qa-final/audio-offset-report.json")
    )
    args = parser.parse_args()

    ffmpeg = ffmpeg_binary()
    output_offset, peak_lag, shots, cues = load_project()
    output = decode_audio(ffmpeg, Path(args.mp4))
    cache: dict[str, np.ndarray] = {}

    def source_for(file: str) -> np.ndarray:
        if file not in cache:
            cache[file] = decode_audio(ffmpeg, ROOT / "public/audio/sfx" / file)
        return cache[file]

    measured = []
    for cue in cues:
        file = cue["file"]
        lag = peak_lag.get(file, 0.0)
        from_frame = (
            cue["direct_from"]
            if cue["direct_from"] is not None
            else js_round(cue["target_frame"] - lag - output_offset)
        )
        cue["from_frame"] = from_frame
        nominal_start = round(from_frame * SAMPLES_PER_FRAME)
        metrics = measure_cue(
            output,
            source_for(file),
            nominal_start,
            search_frames=5.0,
            duration_frames=cue["duration"],
        )
        measured.append(
            {
                **cue,
                "source_peak_lag_frames": round(lag, 3),
                "expected_audio_offset_frames": round(
                    metrics["measured_offset_samples"] / SAMPLES_PER_FRAME, 4
                ),
                **metrics,
            }
        )

    probes = [item for item in measured if item["id"] in PROBE_IDS]
    probe_offsets = [p["measured_offset_samples"] for p in probes]
    median_samples = float(np.median(probe_offsets))
    for item in measured:
        offsets = item.get("measured_offset_samples")
        if offsets is not None:
            from_frame = item["from_frame"]
            lag = item.get("source_peak_lag_frames", 0.0)
            measured_peak = (item["measured_start_sample"] / SAMPLES_PER_FRAME) + lag
            item["measured_peak_frame"] = round(measured_peak, 4)
            item["peak_error_frames"] = round(
                measured_peak - item["target_frame"], 4
            )
            item["audio_offset_error_frames"] = round(
                offsets / SAMPLES_PER_FRAME - output_offset, 4
            )
        item.pop("direct_from", None)

    report = {
        "measured_at_utc": datetime.now(timezone.utc).isoformat(),
        "pipeline": "Remotion 4.0.484 + H.264/AAC-LC 48 kHz stereo MP4",
        "configured_output_offset_frames": output_offset,
        "configured_output_offset_samples": round(output_offset * SAMPLES_PER_FRAME),
        "probe_count": len(probes),
        "probe_median_offset_samples": median_samples,
        "probe_median_offset_frames": round(median_samples / SAMPLES_PER_FRAME, 4),
        "probe_max_abs_audio_offset_error_frames": round(
            max(abs(p["audio_offset_error_frames"]) for p in probes), 4
        ),
        "probe_max_abs_peak_error_frames": round(
            max(abs(p["peak_error_frames"]) for p in probes), 4
        ),
        "probe_pass": all(abs(p["peak_error_frames"]) <= 0.5 for p in probes),
        "cues": measured,
        "audibility": {
            "cue_count": len(measured),
            "min_correlation": min(item["correlation"] for item in measured),
            "max_correlation": max(item["correlation"] for item in measured),
            "min_sfx_peak_dbfs": min(item["sfx_peak_dbfs"] for item in measured),
            "min_peak_above_bed_rms_db": min(
                item["sfx_peak_above_bed_rms_db"] for item in measured
            ),
            "all_cues_recovered": all(
                item["correlation"] > 0.1
                and item["sfx_peak_above_bed_rms_db"] > 0
                for item in measured
            ),
        },
    }
    out = Path(args.out_json)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps({k: v for k, v in report.items() if k != "cues"}, ensure_ascii=False, indent=2))
    for item in measured:
        print(
            f"{item['id']:24} corr={item['correlation']:.3f} "
            f"off={item.get('audio_offset_error_frames', 0):+.3f}f "
            f"peak={item['sfx_peak_dbfs']:.1f}dB "
            f"aboveBed={item['sfx_peak_above_bed_rms_db']:.1f}dB"
        )


if __name__ == "__main__":
    main()
