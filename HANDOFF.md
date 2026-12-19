# danser-go-osu-droid — HANDOFF

Цель: форк danser-go, который рендерит реплеи **osu!droid (.odr)** в качественное видео (как o!rdr для osu!).
Этот файл — единственный источник правды о прогрессе. Любой агент/человек: прочитай его, продолжай, обновляй в конце каждой сессии.

## Статус
- [✔] Форк создан (EINSK0/danser-go-osu-droid), апстрим: github.com/Wieku/danser-go
- [✔] Разобран формат .odr (см. ниже)
- [✔] Чистая сборка danser на Linux (dist-linux.sh), запуск под xvfb-run
- [✔] Парсер .odr на Go: `app/odr/` (javastream.go — мини-reader Java serialization, replay.go — Parse/.edr, convert.go — .odr → rplpa.Replay)
- [✔] .odr подключён как источник реплея: `rplpa.ParseReplay` заменён на `odr.ParseAny` (app/app.go, app/dance/rcontroller.go) → `danser-cli -replay x.odr` работает напрямую
- [✔] CLI-конвертер `tools/odr2osr` (.odr/.edr → .osr) + проверка `tools/odr2osr/check_osr.py`
- [✔] Первый рендер .odr (тест: Lost Umbrella [Edward's Extreme], игрок deth) — видео получилось
- [✔] Статы как в игре: результаты берутся из .odr (objectData: result/accuracy/tickSet), счёт и комбо — по формуле droid (см. раздел ниже). Тест: 300/100/50/miss, точность, ранг, макс. комбо 1223 — точно; счёт 14 606 744 против 14 606 651 в игре (разница 93 очка, вероятно порядок событий внутри одного кадра)
- [✔] Спиннеры: бонусные очки за вращение не считаются (в тесте спиннеров не было); множители модов сейчас как в osu! stable, а не droid
- [✔] Droid-моды (CS кастомная скорость, PR Precise, SC Small Circle, RE ReallyEasy, DA, и т.д.) → настройки danser
- [✔] Старые реплеи (version < 7, моды в EnumSet) — сейчас ошибка
- [✔] Мультитач: показывать каждый палец отдельным курсором (опционально)
- [ ] GitHub Actions: сборка Linux бинаря
- [ ] Пайплайн «закинул .odr → получил видео» (Function/Website)

## Как droid-пальцы превращаются в курсор osu!
В osu!droid нажатие засчитывается, если на объекте **нажимающий палец ИЛИ любой другой зажатый палец**
(`GameObject.isPressOnObject`). Поэтому многие играют «один палец целится (зажат и ведёт), другие тапают где угодно,
часто вне плейфилда». Пример тест-реплея: палец 1 ведёт по объектам, пальцы 0 и 2 тапают на x≈-200..-300.
Конвертер (`app/odr/convert.go`):
- курсор ведут только пальцы на плейфилде (±48 px); курсор = последний нажатый/двигавшийся такой палец; пока текущий зажат, чужие движения его не перехватывают;
- пальцы вне плейфилда только жмут клавиши;
- каждый зажатый палец держит K1/K2; третий палец забирает клавишу у самого старого НЕ-курсорного пальца (курсорный палец держит клавишу → слайдеры ведутся).
Проверка на тест-реплее (`python3 tools/odr2osr/check_osr.py replay.osr map.osu`): нажатия на круге 93.7%, медиана 16.8 px при радиусе 37.4
(старая наивная схема «курсор = последний палец» давала 0.5%).
Координаты в .odr — osu!px (512×384), могут выходить за поле. При HR droid хранит НЕотражённые координаты → конвертер делает y = 384 − y.

## Сборка (Debian trixie / Ubuntu 24.04+)
ВАЖНО: нужен glibc >= 2.38 (prebuilt-либы ссылаются на `__isoc23_sscanf`). На Debian bookworm линковка падает. Используется образ `golang:1.25-trixie`.
`tools/ffmpeg/ffmpeg.go` в dist-скрипте падает (`zip: not a valid zip file`) — не критично, ставим системный ffmpeg через apt.
```
apt-get install -y xorg-dev libgl1-mesa-dev libgtk-3-dev xvfb ffmpeg unzip
GOTOOLCHAIN=auto bash dist-linux.sh dev   # go.mod требует go 1.27; ~2 мин на 4 vCPU
# результат: dist/artifacts/danser-dev-linux.zip
unzip -o dist/artifacts/danser-dev-linux.zip 'danser' 'danser-cli' '*.so' -d ~/danser && chmod +x ~/danser/danser*
```

## Рендер
Карта: распаковать .osz в папку Songs (в settings/default.json `General.OsuSongsDir`). danser сам находит карту по md5 из реплея.
```
cd ~/danser
xvfb-run -a -s '-screen 0 1280x720x24' ./danser-cli -replay replay.odr -record -noupdatecheck -quickstart \
  -out myvideo -sPatch '{"Recording":{"FrameWidth":1280,"FrameHeight":720,"FPS":30,"MotionBlur":{"Enabled":false}}}'
# -start 30 -end 50 — только кусок (секунды); видео: videos/myvideo.mp4
```
Скорость на CPU (4 vCPU, программный OpenGL, без GPU): 720p30 ≈ 0.85× реального времени (3-мин карта ≈ 3.5 мин),
1080p60 ≈ 0.21× (3-мин карта ≈ 14 мин). Ошибка `Error connecting to osu!api` безвредна.
Запускать в фоне (`nohup ... &`), т.к. exec в Zo ограничен 120 с.

## Статы как в игре (как сделано)
- `app/odr/judgements.go`: при чтении .odr сохраняем objectData по имени игрока (`RecordedResult`, `RecordedObject`, `HasRecorded`, `ObjectData.TickHit`).
  tickSet = java.util.BitSet: бит i → байт i/8, бит i%8 (LSB first); бит i = (i+1)-й вложенный объект слайдера (тики/реверсы/хвост по времени, без головы), последний = хвост ведётся.
  Голова слайдера попадана, если |accuracy| ≤ meh = 250 − 10·(OD−5) мс (промах хранится как meh+13).
- `app/rulesets/osu/ruleset.go` `SendResult`: 300/100/50/miss и голова слайдера заменяются записанными.
- `app/rulesets/osu/slider.go`: для droid-реплея список тиков = `ScorePointsLazer` (как в droid), попадание тика/реверса/хвоста — из tickSet.
- `app/rulesets/osu/scoredroid.go`: счёт droid (StatisticV2): строим таймлайн событий как в игре и проигрываем:
  круг/конец слайдера 300/100/50 → amount + int(float32(amount·combo)·diffMod/25), комбо+1 (слайдер — только если хвост вёлся);
  голова/реверс +30, тик +10 без бонуса, комбо+1; промах круга/головы/тика/реверса → комбо 0, промах только хвоста комбо не рвёт.
  diffMod = 1 + min(OD,10)/10 + min(HP,10)/10 + (min(CS,17.62)−3)/4 (float32, GameScene.java). Итог = round(total·modMultiplier).
- Проверка: рендер 480p30 всей карты (~1.5× реалтайма, ~2 мин) → таблица в конце лога danser-cli; сравнить с entry.json из игры.

## Формат .odr (источник: osudroid/osu-droid, src/ru/nsu/ccfit/zuev/osu/scoring/Replay.java)
- ZIP с одной записью `data` (а `.edr` = ZIP c `entry.json` + `*.odr`).
- `data` = Java ObjectOutputStream:
  1. `ReplayVersion` (сериализованный объект, поле `int version`, текущая = 9). Если первый объект String — версия 0.
  2. String beatmapsetName, String beatmapName, String md5 (md5 .osu файла)
  3. if version>=3: long time, int 300k(geki), 300, 100k(katu), 100, 50, misses;
     score: v>=9 long, иначе int; int maxCombo; v<6: float+boolean (мусор);
     String playerName; mods: v>=7 String (JSON), иначе EnumSet<GameMod> (+ v>=4 String extraMods)
  4. int fingers; для каждого пальца MoveArray:
     int size; затем size раз: int t (time = t>>2, touchType = t&3: 0 DOWN,1 MOVE,2 UP);
     если не UP: x,y — float (v>=5) или short (v<5), в osu!px.
  5. int objectCount; на каждый объект: short accuracy (смещение мс), byte len, len байт BitSet tickSet (для слайдеров), byte result (4=300, 3=100, 2=50, 1=miss).
- Примитивы внутри ObjectOutputStream лежат в TC_BLOCKDATA/TC_BLOCKDATALONG блоках — парсер их склеивает.

## Окружение разработки (Zo Cloud)
Workspace wsp_RxIaSoixmNvDeTDZ, машина `danser-droid-dev` (образ golang:1.25-trixie, 4 vCPU/8 GB), токен GitHub в connection `GitHub` (GH_TOKEN).
На машине: ~/danser-go-osu-droid (репо), ~/danser (собранный danser + settings), ~/osu/Songs, ~/test (тестовые файлы).
Если аккаунт Zo закончился — всё нужное в этом репо, продолжай где угодно (Codespaces, локально, другой агент).

## Визуал попаданий как в droid (пункты 1-2 сделаны)
Проблема: статы берутся из реплея, но danser сам решает, было ли попадание (ПК-радиус круга, ПК-окна, один склеенный курсор) — поэтому на джампах 300 без анимации/хитсаунда. [проблема решена]
План:
1. Радиус круга как в droid: `droidScaleToStandardRadius(droidCSToDroidScale(CS))` (osu-droid `CircleSizeCalculator.kt`, offset 6.855634) + окна `DroidHitWindow` (300=75+5(5-OD), 100=150+10(5-OD), 50=250-10(OD-5)). [сделано]
2. Если в реплее у объекта не miss — форсить хит (анимация+хитсаунд) в момент start+accuracy, независимо от курсора. [сделано]
3. (опц.) Рисовать все пальцы отдельными курсорами. [сделано]

Сделано:
- `app/beatmap/difficulty/droid.go`: `difficulty.DroidMode` (ставится в `odr.ParseAny` для .odr). В `calculate()` радиус и окна считаются по droid-формулам (CS 3.8 -> радиус ~45.2 вместо 37.4). Старые версии реплеев (<7, другая формула размера) пока не учтены.
- `app/rulesets/osu/droidhit.go` + `circle.go`/`slider.go`: если в реплее есть данные об объекте, голова круга/слайдера засчитывается в start+accuracy с анимацией и хитсаундом, позиция курсора и ноутлок игнорируются.
- Тест: `/root/rb2.sh` (без сборки, клип 68-88 с). Сборка: `bash dist-linux.sh dev`, потом unzip в /root/danser.

## Старые реплеи и .edr
- Внутри .edr файл .odr бывает zip без central directory: `app/odr/localzip.go` читает первую локальную запись напрямую.
- Реплеи версии < 7 (EnumSet<GameMod>): `app/odr/legacymods.go` эвристически пропускает моды и достаёт их имена (MOD_RELAX -> RX и т.д.). Проверено на v6 RX-реплее.
- TODO: для версий < 7 в droid другая формула размера кругов (old* в CircleSizeCalculator.kt), сейчас всегда новая. Score в entry.json у RX может быть 2147483647 (переполнение в игре).
- Рендер без белой рамки поля: `"Gameplay":{"Boundaries":{"Enabled":false}}`.

## Session 2026-12 (cloud machine, CPU)

Done (built OK, **not yet verified on a test replay**):

- **Cursor per finger** (`app/odr/fingers.go`, `app/states/droidfingers.go`):
  every finger track of the .odr is kept (HR-flipped) and drawn as its own
  skin cursor while the finger is down (fades 120 ms after release, `Teleport`
  avoids trail streaks on a new touch). The merged cursor still drives the
  ruleset but is not drawn. Option `Cursor.DroidFingerCursors` (default on).
- **Old circle size (< v7)** (`app/beatmap/difficulty/droid.go`):
  `difficulty.DroidReplayVersion` is set from the .odr; for v < 7 radius =
  `droidScaleToStandardRadius(droidCSToOldDroidDifficultyScale(cs))` with HR/EZ
  as -/+0.125 screen px (ModReplayV6). Old stacking (v6) is NOT ported yet.
- **Score** (`app/rulesets/osu/scoredroid.go`, `app/odr/scoremult.go`):
  spinner spins come from the replay (`accuracy/4` = spins): first
  `floor(rps*duration)` spins 100 each, the rest 1000 (no combo),
  rps = 2 + 2*playableOD/10. Mod multiplier = osu!droid
  `ScoreMultiplierCalculator` (HR 1.04, EZ 0.8, DT/NC/HT/CS by rate, PR, DA,
  FL, HD, TC, WU/WD, RX/AP...), mod settings read from ScoreInfo JSON.

- **Score matches the game exactly** on the test replay (Lost Umbrella
  [Edward's Extreme], 14,606,651). The last 93 points were event ordering: when
  a later object's judgement is <=16 ms before an earlier object's one (next
  slider head 3 ms before the previous slider end), droid judges the earlier
  object first (same frame, list order). Emulated in `buildTimeline`.
- Debug: log line `osu!droid final score: ...` after the last event; env
  `DANSER_DROID_DUMP=/tmp/ev.txt` dumps the event timeline (id sub time kind amount combo).
- Test files on the machine: /root/test/{test.odr,map.osz,skin.osk};
  quick score check: `-start 153` (end of map), grep "droid final".

Next: dpp (port of `com/osudroid/difficulty`, ~5k lines Kotlin).

### Finger cursors outside the frame (session 3)
- Tap players tap far left of the playfield (test replay: tap fingers at x≈-300 osu!px, outside a 16:9 frame). Finger cursors are now clamped to the visible frame edge (12 osu!px margin, `clampEdge` in app/states/droidfingers.go) so taps stay visible.
- `Gameplay.Boundaries.Enabled` default is now false (no white playfield border).
- Test renders use the full skin: `Skin.UseColorsFromSkin`, `Skin.Cursor.UseSkinCursor`, `Audio.IgnoreBeatmapSamples` (skin hitsounds) = true.

### Mods (session 4)

How droid mods reach danser:
- `app/odr/droidmods.go` `danserMods()` maps the .odr mod JSON (v7+) or legacy bits + extra string (v<7) to
  `rplpa.ScoreInfo.Mods` (mods danser already has: NF SD PF RX AP TC V2 HR EZ HD FL MR DT NC HT, with their
  settings) plus `difficulty.DroidModConfig` (global `difficulty.DroidMods`) for droid-only rules.
- `app/beatmap/difficulty/droid.go` `droidValues()` applies droid difficulty in droid order: EZ, HR (CS x1.3),
  SC (+4 CS), RE (AR/CS/OD/HP), DA overrides. Before v7 (or RV6) EZ/RE/HR change CS as old screen-pixel steps,
  and a forced DA AR stays constant in game time. PR uses the Precise hit windows. Custom speed (`CS` mod
  rateMultiplier) sets `Speed`; pitch changes only with NC.
- Score: diff modifier from the beatmap's own OD/HP/CS, mod multiplier = droid ScoreMultiplierCalculator
  (`odr.ScoreMultiplier`, PR from `Difficulty.DroidPlayableOD()`). No-mod regression: 14606651 / combo 1223.
- Droid-only mods without a danser equivalent are shown as icons (assets/default-skin/selection-mod-*.png,
  copied from osu-droid assets) and in the mod string: RE PR CS(CustomSpeed) AD FR SY MU RD WU WD AT.
- Legacy (v<7) extra mod string (`x1.25|AR9|OD8|CS4|HP5|FLD0.24`): `parseExtraModString`. The TC_STRING
  finder in legacymods.go `trailingString` is a heuristic, NOT tested on a real old replay.

Gaps:
- WU/WD: no speed change at all during playback (plays at 1x, icon + score multiplier only).
- RD: object positions are not randomized -> RD replays will desync.
- AD, FR, SY, MU: icon only, no visual/audio effect.
- Old (v6) stacking not ported.
- Tested only with synthetic replays (no-mod play relabelled: /root/test/mods1.odr HR DT1.25 PR DA-AR9.5,
  mods2.odr MR HD CS0.8 RE WU SC). Need real modded replays to verify HR/MR/HD/FL.
