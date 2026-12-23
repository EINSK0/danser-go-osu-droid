# danser-go-osu-droid

**English** | [Русский](README.ru.md)

A fork of [Wieku/danser-go](https://www.google.com/search?q=https%3A%2F%2Fgithub.com%2FWieku%2Fdanser-go) with support for **osu!droid** replays (`.odr` / `.edr`): touch-finger conversion, droid mod display, 64-bit scores, and safe metadata parsing.

---

## Render in Google Colab (no PC required)

The fastest way to render a replay is for free on a **Tesla T4 GPU** (a 7-minute `1080p60` map renders faster than real time — ~4.7 min).

| Language | Open in Colab |
| :--- | :--- |
| **Русский** | <a href="https://colab.research.google.com/github/EINSK0/danser-go-osu-droid/blob/master/danser_osu_droid_colab_ru.ipynb"><img src="https://colab.research.google.com/assets/colab-badge.svg" alt="Open In Colab"></a> |
| **English** | <a href="https://colab.research.google.com/github/EINSK0/danser-go-osu-droid/blob/master/danser_osu_droid_colab_en.ipynb"><img src="https://colab.research.google.com/assets/colab-badge.svg" alt="Open In Colab"></a> |

**Features:**
- Automatically downloads beatmaps by MD5 from `.odr` / `.edr` / `.osr`.
- Supports `.osk` and `.osk.zip` skins.
- Caches the compiled `danser` binary and rendered `.mp4` files on Google Drive (one-time build).
- Collapsible settings panels (gameplay, skin, cursor, objects, background, video + `h264_nvenc`).

---

## Install & Build on PC (Linux)

### Requirements
- Go `1.27+`, `gcc` / `g++` (`CGO_ENABLED=1`)
- System packages: `xorg-dev`, `libgl1-mesa-dev`, `libgtk-3-dev`, `libasound2-dev`, `ffmpeg`, `unzip`

### Build
```bash
git clone https://github.com/EINSK0/danser-go-osu-droid.git
cd danser-go-osu-droid
bash dist-linux.sh dev
```
The archive will be created in `dist/artifacts/`. Extract it and make binaries executable:
```bash
chmod +x danser danser-cli
```

### CLI render example
```bash
./danser-cli -quickstart -replay /path/to/replay.odr -skin "SkinName" -out "render"
```

---

## Linux without GPU (headless / server)

If there is no GPU or audio device:
1. Create `~/.asoundrc` with a null ALSA device (prevents BASS from crashing):
   ```text
   pcm.!default { type null }
   ctl.!default { type null }
   ```
2. Run with software OpenGL:
   ```bash
   MESA_GL_VERSION_OVERRIDE=3.3 SDL_VIDEO_FORCE_EGL=1 LIBGL_ALWAYS_SOFTWARE=1 ./danser-cli -quickstart -replay replay.odr
   ```

---

## Other platforms
- **Windows:** follow the upstream build instructions at [Wieku/danser-go](https://www.google.com/search?q=https%3A%2F%2Fgithub.com%2FWieku%2Fdanser-go).
- **Android / iOS (no PC):** use the Google Colab notebooks above (in Android Chrome, adjust scaling via `⋮ → Zoom`).
