# danser-go-osu-droid

[English](README.md) | **Русский**

Форк [Wieku/danser-go](https://www.google.com/search?q=https%3A%2F%2Fgithub.com%2FWieku%2Fdanser-go) с поддержкой реплеев из **osu!droid** (`.odr` / `.edr`): парсинг тач-пальцев, отображение droid-модов, 64-битные счета и безопасный разбор метаданных.

---

## Рендер в Google Colab (без ПК)

Самый быстрый способ отрендерить реплей — бесплатно на **Tesla T4 GPU** (7-минутная карта в `1080p60` рендерится быстрее реального времени — ~4.7 мин).

| Язык | Открыть в Colab |
| :--- | :--- |
| **Русский** | <a href="https://colab.research.google.com/github/EINSK0/danser-go-osu-droid/blob/master/danser_osu_droid_colab_ru.ipynb"><img src="https://colab.research.google.com/assets/colab-badge.svg" alt="Open In Colab"></a> |
| **English** | <a href="https://colab.research.google.com/github/EINSK0/danser-go-osu-droid/blob/master/danser_osu_droid_colab_en.ipynb"><img src="https://colab.research.google.com/assets/colab-badge.svg" alt="Open In Colab"></a> |

**Что умеет ноутбук:**
- Автоматически скачивает карту по MD5 из `.odr` / `.edr` / `.osr`.
- Поддерживает скины `.osk` и `.osk.zip`.
- Кэширует собранный `danser` и готовые `.mp4` на Google Диск (собирается один раз).
- Сворачиваемые разделы настроек (геймплей, скин, курсор, объекты, фон, видео + `h264_nvenc`).

---

## Установка и сборка на ПК (Linux)

### Требования
- Go `1.27+`, `gcc` / `g++` (`CGO_ENABLED=1`)
- Системные библиотеки: `xorg-dev`, `libgl1-mesa-dev`, `libgtk-3-dev`, `libasound2-dev`, `ffmpeg`, `unzip`

### Сборка
```bash
git clone https://github.com/EINSK0/danser-go-osu-droid.git
cd danser-go-osu-droid
bash dist-linux.sh dev
```
Готовый архив появится в `dist/artifacts/`. Распакуйте его и выдайте права на запуск:
```bash
chmod +x danser danser-cli
```

### Пример запуска из консоли
```bash
./danser-cli -quickstart -replay /path/to/replay.odr -skin "SkinName" -out "render"
```

---

## Linux без GPU (headless / сервер)

Если нет видеокарты или аудиоустройства:
1. Создайте `~/.asoundrc` с заглушкой ALSA (чтобы не падал BASS):
   ```text
   pcm.!default { type null }
   ctl.!default { type null }
   ```
2. Запускайте через программный OpenGL:
   ```bash
   MESA_GL_VERSION_OVERRIDE=3.3 SDL_VIDEO_FORCE_EGL=1 LIBGL_ALWAYS_SOFTWARE=1 ./danser-cli -quickstart -replay replay.odr
   ```

---

## Другие платформы
- **Windows:** используйте стандартные инструкции сборки из апстрима [Wieku/danser-go](https://www.google.com/search?q=https%3A%2F%2Fgithub.com%2FWieku%2Fdanser-go).
- **Android / iOS (без ПК):** используйте Google Colab выше (в Chrome на Android удобно подогнать страницу через `⋮ → Масштаб`).
