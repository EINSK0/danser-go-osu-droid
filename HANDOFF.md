# danser-go-osu-droid — HANDOFF

Цель: форк danser-go, который рендерит реплеи **osu!droid (.odr)** в качественное видео (как o!rdr для osu!).
Этот файл — единственный источник правды о прогрессе. Любой агент/человек: прочитай его, продолжай, обновляй в конце каждой сессии.

## Статус
- [x] Форк создан (EINSK0/danser-go-osu-droid), апстрим: github.com/Wieku/danser-go
- [x] Разобран формат .odr (см. ниже)
- [x] Чистая сборка danser на Linux (dist-linux.sh) — работает, `danser-cli -h` запускается под xvfb-run
- [ ] Тестовый рендер обычного .osr (нужна карта + реплей)
- [ ] Парсер .odr на Go (`app/rulesets/osu/droid/` или `app/utils/odr/`) — Java serialization stream
- [ ] Подключить .odr как источник реплея (рядом с .osr loader)
- [ ] Мультитач: несколько курсоров (danser умеет несколько курсоров — использовать)
- [ ] Судейство: брать результаты из .odr (objectData: result/accuracy/tickSet), а не пересчитывать
- [ ] Droid-моды (кастомная скорость, Precise, Small Circle, ReallyEasy...) → настройки danser
- [ ] GitHub Actions: сборка Linux бинаря

## Сборка (Debian trixie / Ubuntu 24.04+)
ВАЖНО: нужен glibc >= 2.38 (prebuilt-либы ссылаются на `__isoc23_sscanf`). На Debian bookworm линковка падает. Используется образ `golang:1.25-trixie`.
`tools/ffmpeg/ffmpeg.go` в dist-скрипте падает (`zip: not a valid zip file`) — не критично, ставим системный ffmpeg через apt. После распаковки zip: `chmod +x danser danser-cli`.
```
apt-get install -y xorg-dev libgl1-mesa-dev libgtk-3-dev xvfb ffmpeg
GOTOOLCHAIN=auto bash dist-linux.sh dev   # go.mod требует go 1.27
# результат: dist/artifacts/danser-dev-linux.zip
```
Headless запуск: `xvfb-run -s "-screen 0 1920x1080x24" ./danser-cli -md5 <md5> -replay x.osr -record`

## Формат .odr (источник: osudroid/osu-droid, src/ru/nsu/ccfit/zuev/osu/scoring/Replay.java)
- ZIP с одной записью `data` (а `.edr` = ZIP c `entry.json` + `*.odr`).
- `data` = Java ObjectOutputStream:
  1. `ReplayVersion` (сериализованный объект, поле `int version`, текущая = 9). Если первый объект String — версия 0.
  2. String beatmapsetName, String beatmapName, String md5 (md5 .osu файла)
  3. if version>=3: long time, int 300k(geki), 300, 100k(katu), 100, 50, misses;
     score: v>=9 long, v==8 int, иначе int; int maxCombo; v<6: float+boolean (мусор);
     String playerName; mods: v>=7 String (JSON), иначе EnumSet<GameMod> (+ v>=4 String extraMods)
  4. int fingers; для каждого пальца MoveArray:
     int size; затем size раз: int t (time = t>>2, touchType = t&3: 0 DOWN,1 MOVE,2 UP);
     если не UP: x,y — float (v>=5) или short (v<5). Координаты — в осу-пикселях плейфилда (проверить на реальном реплее; HR flip применяется при чтении).
  5. int objectCount; на каждый объект: short accuracy (смещение мс), byte len, len байт BitSet tickSet (для слайдеров), byte result (v>=1).
- Примитивы внутри ObjectOutputStream лежат в TC_BLOCKDATA/TC_BLOCKDATALONG блоках — парсер должен их склеивать.

## Окружение разработки (Zo Cloud)
Workspace wsp_RxIaSoixmNvDeTDZ, машина `danser-droid-dev` (образ golang:1.25-trixie), токен GitHub в connection `GitHub` (GH_TOKEN).
Если аккаунт Zo закончился — всё нужное в этом репо, продолжай где угодно (Codespaces, локально, другой агент).
