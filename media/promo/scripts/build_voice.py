from __future__ import annotations

import json
import re
import subprocess
import wave
from pathlib import Path

import imageio_ffmpeg
import numpy as np


ROOT = Path(__file__).resolve().parents[1]
RAW = ROOT / "public" / "audio" / "voice"
OUT = ROOT / "public" / "audio" / "voice-mix.wav"
SR = 48000
FPS = 30
TOTAL_SECONDS = 46.0
TOTAL_SAMPLES = int(SR * TOTAL_SECONDS)
FFMPEG = imageio_ffmpeg.get_ffmpeg_exe()

LINES = [
    (0.44, 4.95, "华东仓要采购十六台扫码器，预算一共是一万两千八百元。"),
    (5.74, 3.58, "那么我们怎么知道这笔申请走到哪一步了？"),
    (9.64, 3.94, "打开工作台，您可以查看最新待办和办理趋势。"),
    (13.94, 3.04, "这里有四个模块，二十四个功能入口。"),
    (17.32, 6.48, "从权限管理、系统监控，到代码生成和流程管理，都能从左侧菜单进入。"),
    (24.29, 4.76, "打开流程定义，您可以把审批步骤连成一张流程图。"),
    (29.48, 5.79, "部门审批通过后，财务会核对预算，采购同步复核设备需求。"),
    (35.78, 4.96, "支持并行审批，同级部门全部通过后才会继续放行。"),
    (41.15, 4.32, "智慧供应链管理系统，让审批进度一目了然。"),
]


def ffmpeg_run(args: list[str], input_bytes: bytes | None = None) -> bytes:
    return subprocess.check_output(
        [FFMPEG, "-hide_banner", "-loglevel", "error", *args],
        input=input_bytes,
    )


def decode(index: int, audio_filter: str = "anull") -> np.ndarray:
    raw = ffmpeg_run(
        [
            "-i",
            str(RAW / f"{index:02d}.mp3"),
            "-af",
            audio_filter,
            "-ar",
            str(SR),
            "-ac",
            "1",
            "-f",
            "f32le",
            "-",
        ]
    )
    samples = np.frombuffer(raw, dtype="<f4").astype(np.float64)
    active = np.flatnonzero(np.abs(samples) > 0.003)
    return samples[max(active[0] - 1100, 0) : active[-1] + 4800].copy()


def fade(x: np.ndarray) -> np.ndarray:
    y = np.clip(x, 0, 1)
    return y * y * (3 - 2 * y)


def loudness(stereo: np.ndarray) -> float:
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


def stamp(seconds: float) -> str:
    millis = round(seconds * 1000)
    whole, ms = divmod(millis, 1000)
    hours, rem = divmod(whole, 3600)
    mins, secs = divmod(rem, 60)
    return f"{hours:02d}:{mins:02d}:{secs:02d},{ms:03d}"


track = np.zeros(TOTAL_SAMPLES, dtype=np.float64)
cues = []
timing = []

for index, (at, slot, text) in enumerate(LINES):
    raw_duration = len(decode(index)) / SR
    tempo = max(1.0, raw_duration / slot)
    filters = (
        "highpass=f=83,"
        "equalizer=f=6500:t=q:w=1.1:g=-1.7,"
        "acompressor=threshold=0.105:ratio=2.4:attack=9:release=95:knee=3"
    )
    if tempo > 1:
        filters += f",atempo={tempo:.5f}"
    speech = decode(index, filters)
    speech *= fade(np.arange(len(speech)) / SR / 0.01)
    speech *= fade((len(speech) - 1 - np.arange(len(speech))) / SR / 0.05)
    start = round(at * SR)
    end = min(TOTAL_SAMPLES, start + len(speech))
    track[start:end] += speech[: end - start]
    timing.append(
        {
            "index": index,
            "start": at,
            "end": round(at + len(speech) / SR, 3),
            "frames": [round(at * FPS, 2), round((at + len(speech) / SR) * FPS, 2)],
            "tempo": round(tempo, 4),
            "text": text,
        }
    )

stereo = np.column_stack([track, track])
current = loudness(stereo)
stereo *= 10 ** ((-17.0 - current) / 20)
pcm = np.int16(np.clip(stereo, -1, 1) * 32767)
OUT.parent.mkdir(parents=True, exist_ok=True)
with wave.open(str(OUT), "wb") as wav:
    wav.setnchannels(2)
    wav.setsampwidth(2)
    wav.setframerate(SR)
    wav.writeframes(pcm.tobytes())

for item in timing:
    text = item["text"]
    if len(text) > 21:
        breaks = [i + 1 for i, ch in enumerate(text) if ch in "，。" and i < len(text) - 1]
        if breaks:
            split = min(breaks, key=lambda i: abs(i - len(text) / 2))
            text = text[:split] + "\n" + text[split:]
    cues.append(
        "\n".join(
            [
                str(item["index"] + 1),
                f"{stamp(item['start'])} --> {stamp(item['end'])}",
                text,
            ]
        )
    )

srt = "\n\n".join(cues) + "\n"
(ROOT / "public" / "audio" / "voice.srt").write_text(srt, encoding="utf-8")
(ROOT / "docs").mkdir(exist_ok=True)
(ROOT / "docs" / "voiceover.srt").write_text(srt, encoding="utf-8")
(ROOT / "docs" / "voice-timing.json").write_text(
    json.dumps(timing, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
)
print(json.dumps({"loudness_lufs": round(loudness(stereo), 2), "timing": timing}, ensure_ascii=False, indent=2))
