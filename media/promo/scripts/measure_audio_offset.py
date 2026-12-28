from __future__ import annotations

import argparse
import json
import math
import re
import shutil
import subprocess
import wave
from datetime import datetime, timezone
from pathlib import Path

import numpy as np


ROOT = Path(__file__).resolve().parents[1]
FPS = 30
SR = 48000
SAMPLES_PER_FRAME = SR // FPS

OFFSET_PROBES = (
    "request-open",
    "request-scan",
    "request-land",
    "question-window",
    "approval-complete",
    "brand-land",
)


def ffmpeg_binary() -> str:
    found = shutil.which("ffmpeg")
    if found:
        return found
    try:
        import imageio_ffmpeg

        return imageio_ffmpeg.get_ffmpeg_exe()
    except ImportError as exc:
        raise RuntimeError("ffmpeg not found in PATH and imageio_ffmpeg is unavailable") from exc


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


def load_project_data() -> tuple[float, dict[str, float], list[dict]]:
    manifest = json.loads(
        (ROOT / "public/audio/sfx/audio-manifest.json").read_text(encoding="utf-8")
    )
    peak_lag = {
        f"audio/sfx/{asset['file']}": asset["analysis"]["energy_peak_seconds"] * FPS
        for asset in manifest["assets"]
    }
    timeline = (ROOT / "src/sc/timeline.ts").read_text(encoding="utf-8")
    offset_match = re.search(r"OUTPUT_AUDIO_OFFSET_F\s*=\s*([0-9.]+)", timeline)
    if not offset_match:
        raise ValueError("OUTPUT_AUDIO_OFFSET_F not found in timeline.ts")
    output_offset = float(offset_match.group(1))
    aliases = {
        match.group(1): f"audio/sfx/{match.group(2)}"
        for match in re.finditer(r"const\s+(\w+)\s*=\s*'audio/sfx/([^']+)'", timeline)
    }
    shots = {
        match.group(1): int(match.group(2))
        for match in re.finditer(r"\b(\w+):\s*\{\s*from:\s*(\d+),", timeline)
    }
    cues = []
    pattern = re.compile(
        r"cue\('([^']+)',\s*'([^']+)',\s*SHOTS\.(\w+)\.from \+ (\d+),\s*(\w+),\s*([0-9.]+)\)"
    )
    for match in pattern.finditer(timeline):
        cue_id, label, shot, relative, alias, volume = match.groups()
        cues.append(
            {
                "id": cue_id,
                "label": label,
                "target_frame": shots[shot] + int(relative),
                "src": aliases[alias],
                "volume": float(volume),
            }
        )
    if len(cues) != 40:
        raise ValueError(f"expected 40 SFX cues, parsed {len(cues)}")
    return output_offset, peak_lag, cues


def measure_cue(
    output: np.ndarray,
    source: np.ndarray,
    target_frame: int,
    from_frame: int,
    source_peak_lag_frames: float,
    search_frames: float,
    nominal_offset_frames: float,
) -> dict:
    length = len(source)
    nominal_start = (from_frame + nominal_offset_frames) * SAMPLES_PER_FRAME
    radius = round(search_frames * SAMPLES_PER_FRAME)
    begin = max(0, round(nominal_start) - radius)
    end = min(len(output), round(nominal_start) + length + radius)

    correlation_sum = None
    energy_sum = None
    for channel in range(2):
        template = source[:, channel]
        region = output[begin:end, channel]
        nfft = 1 << (len(region) + length - 1).bit_length()
        convolution = np.fft.irfft(
            np.fft.rfft(region, nfft) * np.fft.rfft(template[::-1], nfft), nfft
        )
        corr = convolution[length - 1 : length - 1 + (len(region) - length + 1)]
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
    starts = np.arange(begin, begin + len(normalized))
    valid = (np.abs(starts - nominal_start) <= radius) & (starts + length <= len(output))
    candidate_indices = np.where(valid)[0]
    best_index = int(candidate_indices[np.argmax(normalized[candidate_indices])])
    best_start = int(starts[best_index])

    segment = output[best_start : best_start + length]
    alpha = []
    sfx_power = 0.0
    bed_power = 0.0
    peak = 0.0
    for channel in range(2):
        template = source[:, channel]
        observed = segment[:, channel]
        gain = float(np.dot(observed, template) / np.dot(template, template))
        isolated = gain * template
        residual = observed - isolated
        alpha.append(gain)
        peak = max(peak, float(np.max(np.abs(isolated))))
        sfx_power += float(np.sum(isolated * isolated))
        bed_power += float(np.sum(residual * residual))

    total_samples = length * 2
    offset_frames = (best_start - from_frame * SAMPLES_PER_FRAME) / SAMPLES_PER_FRAME
    predicted_peak_frame = best_start / SAMPLES_PER_FRAME + source_peak_lag_frames
    residual_frames = predicted_peak_frame - target_frame
    sfx_rms_dbfs = 10.0 * math.log10(max(sfx_power / total_samples, 1e-20))
    bed_rms_dbfs = 10.0 * math.log10(max(bed_power / total_samples, 1e-20))
    return {
        "correlation": round(float(normalized[best_index]), 4),
        "measured_start_sample": best_start,
        "measured_offset_samples": best_start - from_frame * SAMPLES_PER_FRAME,
        "measured_offset_frames": round(offset_frames, 4),
        "predicted_peak_frame": round(predicted_peak_frame, 4),
        "residual_frames": round(residual_frames, 4),
        "gain_estimate_left": round(alpha[0], 4),
        "gain_estimate_right": round(alpha[1], 4),
        "rendered_sfx_peak_dbfs_estimate": round(20.0 * math.log10(max(peak, 1e-12)), 2),
        "rendered_sfx_rms_dbfs_estimate": round(sfx_rms_dbfs, 2),
        "bed_rms_dbfs_estimate": round(bed_rms_dbfs, 2),
    }


def read_wav(path: Path) -> np.ndarray:
    with wave.open(str(path), "rb") as wav_in:
        return (
            np.frombuffer(wav_in.readframes(wav_in.getnframes()), dtype="<i2")
            .reshape(-1, 2)
            .astype(np.float64)
            / 32768.0
        )


def audit_cue_in_residual(
    output: np.ndarray,
    voice: np.ndarray,
    bgm: np.ndarray,
    source: np.ndarray,
    from_frame: int,
    primer_delay_samples: int,
) -> dict:
    bed_length = min(len(voice), len(bgm), len(output) - primer_delay_samples)
    residual = (
        output[primer_delay_samples : primer_delay_samples + bed_length]
        - voice[:bed_length]
        - bgm[:bed_length]
    )
    length = len(source)
    nominal_start = from_frame * SAMPLES_PER_FRAME
    radius = 80  # MP3 client decode/resample phase differs from local ffmpeg by <=1 ms.
    begin = max(0, nominal_start - radius)
    end = min(len(residual), nominal_start + length + radius)

    correlation_sum = None
    energy_sum = None
    for channel in range(2):
        template = source[:, channel]
        region = residual[begin:end, channel]
        nfft = 1 << (len(region) + length - 1).bit_length()
        convolution = np.fft.irfft(
            np.fft.rfft(region, nfft) * np.fft.rfft(template[::-1], nfft), nfft
        )
        corr = convolution[length - 1 : length - 1 + (len(region) - length + 1)]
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
    starts = np.arange(begin, begin + len(normalized))
    valid = (
        (np.abs(starts - nominal_start) <= radius)
        & (starts >= 0)
        & (starts + length <= len(residual))
    )
    candidates = np.where(valid)[0]
    best_index = int(candidates[np.argmax(normalized[candidates])])
    best_start = int(starts[best_index])
    observed = residual[best_start : best_start + length]

    gains = []
    sfx_power = 0.0
    peak = 0.0
    for channel in range(2):
        template = source[:, channel]
        gain = float(np.dot(observed[:, channel], template) / np.dot(template, template))
        isolated = gain * template
        gains.append(gain)
        peak = max(peak, float(np.max(np.abs(isolated))))
        sfx_power += float(np.sum(isolated * isolated))

    bed_segment = voice[best_start : best_start + length] + bgm[best_start : best_start + length]
    bed_rms_dbfs = 10.0 * math.log10(max(float(np.mean(bed_segment * bed_segment)), 1e-20))
    sfx_rms_dbfs = 10.0 * math.log10(max(sfx_power / (length * 2), 1e-20))
    sfx_peak_dbfs = 20.0 * math.log10(max(peak, 1e-12))
    return {
        "correlation_in_sfx_residual": round(float(normalized[best_index]), 4),
        "decode_phase_lag_samples": best_start - nominal_start,
        "gain_estimate_left": round(gains[0], 4),
        "gain_estimate_right": round(gains[1], 4),
        "rendered_sfx_peak_dbfs": round(sfx_peak_dbfs, 2),
        "rendered_sfx_rms_dbfs": round(sfx_rms_dbfs, 2),
        "local_bed_rms_dbfs": round(bed_rms_dbfs, 2),
        "sfx_peak_above_bed_rms_db": round(sfx_peak_dbfs - bed_rms_dbfs, 2),
    }


def verify_bgm_difference(
    bgm_version: np.ndarray, no_bgm_version: np.ndarray
) -> dict:
    wav = read_wav(ROOT / "public/audio/bgm.wav")
    # AAC priming places pre-encode sample 0 at decoded sample 2048.
    delay = 2048
    difference = bgm_version[delay : delay + len(wav)] - no_bgm_version[delay : delay + len(wav)]
    correlations = [
        float(np.corrcoef(difference[:, channel], wav[:, channel])[0, 1])
        for channel in range(2)
    ]
    error = difference - wav
    relative_error_db = 10.0 * math.log10(
        float(np.mean(error * error) / np.mean(wav * wav))
    )
    return {
        "bgm_difference_correlation_left": round(correlations[0], 6),
        "bgm_difference_correlation_right": round(correlations[1], 6),
        "bgm_difference_residual_relative_db": round(relative_error_db, 2),
    }


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Measure rendered AAC offset and SFX presence by matched filtering."
    )
    parser.add_argument("--mp4", default=str(ROOT / "out/promo.mp4"))
    parser.add_argument("--nobgm", default="")
    parser.add_argument(
        "--out-json", default=str(ROOT / "out/qa-final/audio-offset-report.json")
    )
    args = parser.parse_args()

    ffmpeg = ffmpeg_binary()
    output_offset, peak_lag, cues = load_project_data()
    output = decode_audio(ffmpeg, Path(args.mp4))
    cache: dict[str, np.ndarray] = {}

    def source_for(path: str) -> np.ndarray:
        if path not in cache:
            cache[path] = decode_audio(ffmpeg, ROOT / "public" / path)
        return cache[path]

    probes = []
    for cue in cues:
        if cue["id"] not in OFFSET_PROBES:
            continue
        from_frame = js_round(
            cue["target_frame"] - peak_lag[cue["src"]] - output_offset
        )
        metrics = measure_cue(
            output,
            source_for(cue["src"]),
            cue["target_frame"],
            from_frame,
            peak_lag[cue["src"]],
            search_frames=4.0,
            nominal_offset_frames=output_offset,
        )
        probes.append(
            {
                "id": cue["id"],
                "src": Path(cue["src"]).name,
                "target_frame": cue["target_frame"],
                "from_frame": from_frame,
                "source_peak_lag_frames": round(peak_lag[cue["src"]], 3),
                **metrics,
            }
        )

    offset_samples = [probe["measured_offset_samples"] for probe in probes]
    offset_frames = [probe["measured_offset_frames"] for probe in probes]
    primer_delay_samples = round(float(np.median(offset_samples)))
    voice = read_wav(ROOT / "public/audio/voice-mix.wav")
    bgm = read_wav(ROOT / "public/audio/bgm.wav")

    audit = []
    for cue in cues:
        from_frame = js_round(
            cue["target_frame"] - peak_lag[cue["src"]] - output_offset
        )
        metrics = audit_cue_in_residual(
            output,
            voice,
            bgm,
            source_for(cue["src"]),
            from_frame,
            primer_delay_samples,
        )
        audit.append(
            {
                "id": cue["id"],
                "src": Path(cue["src"]).name,
                "target_frame": cue["target_frame"],
                "from_frame": from_frame,
                "timeline_volume": cue["volume"],
                **metrics,
            }
        )

    report = {
        "measured_at_utc": datetime.now(timezone.utc).isoformat(),
        "pipeline": "Remotion 4.0.484 + H.264/AAC-LC 48kHz stereo mp4",
        "method": (
            "Decode final MP4 to 48kHz stereo f32 PCM. Match each original Freesound "
            "preview against a local window using channel-normalized cross-correlation; "
            "peak sample position + manifest 10ms energy-peak lag compared with target frame. "
            "For all-cue audibility, subtract the local pre-mix voice and ducked BGM stems "
            "from the decoded mix, then fit each cue gain and contribution level."
        ),
        "configured_output_offset_frames": output_offset,
        "configured_output_offset_samples": round(output_offset * SAMPLES_PER_FRAME),
        "probe_median_offset_samples": float(np.median(offset_samples)),
        "probe_median_offset_frames": round(float(np.median(offset_frames)), 4),
        "probe_mean_offset_frames": round(float(np.mean(offset_frames)), 4),
        "probe_min_offset_frames": min(offset_frames),
        "probe_max_offset_frames": max(offset_frames),
        "max_abs_probe_residual_frames": round(
            max(abs(probe["residual_frames"]) for probe in probes), 4
        ),
        "probe_limit_frames": 0.5,
        "probe_pass": all(abs(probe["residual_frames"]) <= 0.5 for probe in probes),
        "probes": probes,
        "all_cue_audibility_audit": {
            "cue_count": len(audit),
            "min_residual_correlation": min(
                item["correlation_in_sfx_residual"] for item in audit
            ),
            "max_residual_correlation": max(
                item["correlation_in_sfx_residual"] for item in audit
            ),
            "min_gain_ratio_to_timeline_volume": min(
                min(item["gain_estimate_left"], item["gain_estimate_right"])
                / item["timeline_volume"]
                for item in audit
            ),
            "max_gain_ratio_to_timeline_volume": max(
                max(item["gain_estimate_left"], item["gain_estimate_right"])
                / item["timeline_volume"]
                for item in audit
            ),
            "min_sfx_peak_dbfs": min(item["rendered_sfx_peak_dbfs"] for item in audit),
            "min_peak_above_local_bed_rms_db": min(
                item["sfx_peak_above_bed_rms_db"] for item in audit
            ),
            "all_40_cues_recovered": all(
                item["correlation_in_sfx_residual"] > 0.1
                and item["rendered_sfx_peak_dbfs"] > item["local_bed_rms_dbfs"]
                for item in audit
            ),
            "cues": audit,
        },
    }

    if args.nobgm:
        no_bgm = decode_audio(ffmpeg, Path(args.nobgm))
        report["bgm_vs_nobgm_audio_check"] = verify_bgm_difference(output, no_bgm)

    out_path = Path(args.out_json)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    summary = {
        key: report[key]
        for key in (
            "configured_output_offset_frames",
            "probe_median_offset_samples",
            "probe_median_offset_frames",
            "probe_mean_offset_frames",
            "probe_min_offset_frames",
            "probe_max_offset_frames",
            "max_abs_probe_residual_frames",
            "probe_pass",
        )
    }
    summary["all_cue_audibility_audit"] = {
        key: value
        for key, value in report["all_cue_audibility_audit"].items()
        if key != "cues"
    }
    if "bgm_vs_nobgm_audio_check" in report:
        summary["bgm_vs_nobgm_audio_check"] = report["bgm_vs_nobgm_audio_check"]
    print(json.dumps(summary, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
