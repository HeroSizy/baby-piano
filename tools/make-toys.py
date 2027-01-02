#!/usr/bin/env python3
"""Draws sound/toys/*.wav, the big keys' sounds, from sine waves: nothing
sampled, so nothing to license.

  drum.wav  the space bar: a soft hand drum, "dum", its skin falling from
            about 240 Hz to 131 Hz (C3) as it rings down, with the overtones
            a phone's or laptop's small speaker needs to be heard.
  bell.wav  the return key: a little bell, "ding", on C6 with a tuned
            bell's overtones (octave, twelfth, double octave), two voices a
            hair apart so it shimmers.

Both are mono 16-bit 44.1 kHz with their peak at -3 dBFS, as the notes.

Usage: python3 tools/make-toys.py
"""
import os
import wave

import numpy as np

RATE = 44100
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "sound", "toys")


def envelope(t, attack, decay):
    return np.minimum(t / attack, 1.0) * np.exp(-t / decay)


def drum():
    t = np.arange(int(RATE * 0.7)) / RATE
    # The skin's pitch drops fast after the hit, as a tom's does.
    freq = 131 + 110 * np.exp(-t / 0.035)
    phase = 2 * np.pi * np.cumsum(freq) / RATE
    body = np.sin(phase) * envelope(t, 0.004, 0.17)
    overtone = (0.4 * np.sin(2 * phase) * envelope(t, 0.003, 0.09)
                + 0.18 * np.sin(3 * phase) * envelope(t, 0.003, 0.05))
    # The palm on the skin: a few milliseconds of soft, low-passed noise.
    rng = np.random.default_rng(7)
    noise = rng.standard_normal(len(t))
    kernel = np.ones(24) / 24
    thump = 0.18 * np.convolve(noise, kernel, "same") * envelope(t, 0.001, 0.012)
    return body + overtone + thump


def bell():
    t = np.arange(int(RATE * 2.0)) / RATE
    f = 1046.5  # C6
    s = np.zeros_like(t)
    # ratio, level, ring (s): a tuned bell's partials, the high ones dying first.
    for ratio, level, ring in [(1, 1.0, 0.55), (2, 0.38, 0.32), (3, 0.16, 0.2), (4.02, 0.07, 0.12)]:
        s += level * np.sin(2 * np.pi * f * ratio * t) * envelope(t, 0.002, ring)
    s += 0.45 * np.sin(2 * np.pi * (f + 2.2) * t) * envelope(t, 0.002, 0.6)  # the shimmer
    # The last 0.3 s fade to nothing.
    fade = np.clip((t[-1] - t) / 0.3, 0, 1)
    return s * fade


def write(name, s):
    s = s / np.max(np.abs(s)) * 10 ** (-3 / 20)
    data = (s * 32767).astype("<i2").tobytes()
    with wave.open(os.path.join(OUT, name + ".wav"), "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(RATE)
        w.writeframes(data)


if __name__ == "__main__":
    os.makedirs(OUT, exist_ok=True)
    write("drum", drum())
    write("bell", bell())
    print("wrote", sorted(os.listdir(OUT)))
