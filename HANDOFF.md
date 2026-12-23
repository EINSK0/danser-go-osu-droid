# danser-go-osu-droid — HANDOFF

Цель: форк danser-go, который рендерит реплеи **osu!droid (.odr)** в качественное видео (как o!rdr для osu!).
Репозиторий: github.com/EINSK0/danser-go-osu-droid (ветка master), апстрим: github.com/Wieku/danser-go.

Этот файл — единственный источник правды о состоянии проекта. Любой агент или человек: прочитай его целиком, продолжай, а в конце сессии обнови.

## Правила обновления (чтобы документ не устаревал)
- Прежде чем написать «не сделано» или «сделано», проверь по коду (`grep`, `ls app/odr`). Здесь уже были ошибки в обе стороны.
- Закончил фичу: перенеси её из «Не сделано / пробелы» в «Готово» и укажи файлы. Не оставляй старый план рядом с готовым результатом.
- Помечай, что проверено на настоящем реплее, а что только собрано или проверено на синтетическом реплее.
- В конце сессии обнови раздел «Журнал сессий» и `NEXT_SESSION.md`.

## Статус

### Готово
- **Парсер .odr/.edr** на Go: `app/odr/` (`javastream.go` читает Java serialization, `replay.go` Parse/.edr, `localzip.go` zip без central directory, `convert.go` .odr → rplpa.Replay, `odr.ParseAny`).
- **.odr как источник реплея в CLI**: `rplpa.ParseReplay` заменён на `odr.ParseAny` (`app/app.go`, `app/dance/rcontroller.go`). `danser-cli -replay x.odr` работает напрямую, `.edr` тоже.
- **Конвертер** `tools/odr2osr` (.odr/.edr → .osr) и проверка `tools/odr2osr/check_osr.py`.
- **Курсор из пальцев** (ведущий палец, тапы вне плейфилда): `app/odr/convert.go`, подробности ниже.
- **Курсор на каждый палец** (проверено на тест-реплее): `app/odr/fingers.go`, `app/states/droidfingers.go`. Настройка `Cursor.DroidFingerCursors` (по умолчанию включена). Пальцы вне кадра прижимаются к краю (`clampEdge`), тапы слева видны.
- **Попадания и анимации по реплею**: `app/rulesets/osu/droidhit.go`, `circle.go`, `slider.go`. Результаты 300/100/50/miss, голова слайдера и тики берутся из objectData .odr, курсор и ноутлок игнорируются.
- **Размер кругов и окна попадания как в droid**: `app/beatmap/difficulty/droid.go` (`DroidMode`). Для реплеев версии < 7 используется старая формула (`oldDroidRadius`, `droidOld()`).
- **Счёт как в игре** (`app/rulesets/osu/scoredroid.go`, `app/odr/scoremult.go`): на тест-реплее совпадает точно, 14 606 651, макс. комбо 1223. Учтены спиннеры (бонус за вращение из `accuracy/4` в реплее), множители droid-модов (`ScoreMultiplierCalculator`), порядок событий внутри одного кадра.
- **Droid-моды** (`app/odr/droidmods.go`): NF SD PF RX AP TC V2 HR EZ HD FL MR DT NC HT маппятся на моды danser. CS (Custom Speed), DA, SC, RE, PR реализованы через `difficulty.DroidModConfig`. Моды без аналога в danser показываются иконками (`assets/default-skin/selection-mod-*.png`) и в строке модов.
- **Старые реплеи (< v7)**: моды из EnumSet (`legacymods.go`), строка extra-модов (`parseExtraModString`: `x1.25|AR9|OD8|CS4|HP5|FLD0.24`).
- **Лаунчер (`launcher/`) для `.odr`/`.edr`** (собрано и проверено юнит-тестами `app/odr`, визуально в ImGui на реальном `.odr` ещё не проверялось):
  - `app/odr/replay.go`: `IsReplayFile` (`.osr`/`.odr`/`.edr`, без учёта регистра);
  - `app/odr/convert.go`: `ParseAnyReadOnly` (парсит без изменения глобального состояния `difficulty.DroidMode`, `judgements`, `fingerTracks`, `replayMods`);
  - `app/odr/droidmods.go`: `FormatMods` (строка droid-модов включая `CS`, `DA`, `WU`/`WD`, `PR`, `SC`, `RE`, `HD(AC)`, `MR:V`/`MR:HV`);
  - `launcher/launcher.go`: автопоиск в папке Replays, диалоги выбора (`selectReplay`, `newKnockout`), `loadReplay` через `ParseAnyReadOnly`, отображение версии osu!droid, 64-битного счёта, комбо, точности и droid-модов, сортировка по 64-битному счёту;
  - `launcher/commandbuilder.go`, `launcher/knockoutmanager.go`: метаданные droid (`displayScore`, `displayMods`, `displayAccuracy`) и колонки таблицы Knockout;
  - `Cursor.DroidFingerCursors` уже имеет `label`-тег в `app/settings/cursor.go`, поэтому доступен в редакторе настроек лаунчера.
- **Поиск `.odr`/`.edr` и отключение ложного timewarp-предупреждения в `rcontroller.go`**: `organizeReplays()` (через `ParseAnyReadOnly`) и `getCandidates()` ищут `.osr`/`.odr`/`.edr` (`searchReplayFiles`), `loadFrames()` не пишет `replay was probably timewarped` для droid-реплеев.
- **Без белой рамки поля** по умолчанию (`Gameplay.Boundaries.Enabled = false`).
- **Сборка и рендер на Linux** без ПК: `dist-linux.sh`, запуск под `xvfb-run`, программный OpenGL.

### Частично
- **GitHub Actions**: `.github/workflows/release.yml` это неизменённый файл апстрима (Windows + Linux amd64, workflow_dispatch, draft release, подпись Azure выключена по умолчанию). На форке не проверялся и не адаптирован.
- **Devcontainer для Codespaces**: `.devcontainer/devcontainer.json` пока заготовка: образ `mcr.microsoft.com/devcontainers/base:ubuntu-24.04` и проброс порта 6080 (visibility private). Нет feature `desktop-lite` (noVNC, на который рассчитан порт 6080), нет Go, нет apt-зависимостей, нет postCreate-сборки. Сейчас в нём ничего не соберётся и не запустится само.
- **Моды**: проверены только на синтетических реплеях, подробнее в «Пробелах».

### Не сделано
- **dpp** (PP по формулам osu!droid): нет. В `app/rulesets/osu/performance/` лежит только pp osu! (`pp251020`, `pp260706`). Для порта: Kotlin-пакет `com.osudroid.difficulty` / `com.rian.osu.difficulty` и `performance` в репо osu-droid, ~5k строк. Нужна настройка выбора dpp / pp.
- **HUD в стиле osu!droid** (положение score/acc/combo, droid-шрифты, элементы скина).
- **Hit error bar / UR по записанной точности**: данные есть (`ObjectData.Accuracy`), `droidhit.go` уже регистрирует попадание в `start+accuracy`. Работает ли штатный hit error meter danser корректно с этим, не проверено.
- **Автоскачивание карты по MD5** из реплея (зеркала osu.direct / catboy.best и т.п.): нет, карту нужно распаковать в Songs вручную.
- **Пресеты качества** (480p / 720p / 1080p, 60 fps, motion blur одной опцией): нет (`Preset` в `app/settings/recording.go` это пресет энкодера).
- **Пайплайн «закинул .odr → получил видео»** (сайт или бот): нет.

## Известные пробелы в модах и реплеях
- WU/WD (WindUp/WindDown): мод читается, показывается иконка и учитывается множитель счёта, но скорость во время воспроизведения не меняется (играет на 1x).
- RD (Random): позиции объектов не рандомизируются, RD-реплеи рассинхронятся.
- AD, FR, SY, MU: только иконка, без визуального и звукового эффекта.
- Старый стэкинг (v6) не портирован.
- `trailingString` в `legacymods.go` (поиск extra-строки в версиях < 7) эвристический и не проверен на настоящем старом реплее с extra-модами (проверен только v6 RX-реплей).
- HR/MR/HD/FL и прочие моды проверены только на синтетических реплеях (обычная игра, переименованная в моды). Нужны настоящие реплеи с модами.
- Score в `entry.json` у RX-реплеев может быть 2147483647 (переполнение в игре).

## Как droid-пальцы превращаются в курсор osu!
В osu!droid нажатие засчитывается, если на объекте **нажимающий палец ИЛИ любой другой зажатый палец** (`GameObject.isPressOnObject`). Поэтому многие играют так: один палец целится (зажат и ведёт), другие тапают где угодно, часто вне плейфилда. Пример тест-реплея: палец 1 ведёт по объектам, пальцы 0 и 2 тапают на x≈-200..-300.

Конвертер (`app/odr/convert.go`):
- курсор ведут только пальцы на плейфилде (±48 px); курсор = последний нажатый/двигавшийся такой палец; пока текущий зажат, чужие движения его не перехватывают;
- пальцы вне плейфилда только жмут клавиши;
- каждый зажатый палец держит K1/K2; третий палец забирает клавишу у самого старого НЕ-курсорного пальца (курсорный палец держит клавишу, поэтому слайдеры ведутся).

Проверка на тест-реплее (`python3 tools/odr2osr/check_osr.py replay.osr map.osu`): нажатия на круге 93.7%, медиана 16.8 px при радиусе 37.4 (старая схема «курсор = последний палец» давала 0.5%).

Координаты в .odr это osu!px (512×384), могут выходить за поле. При HR droid хранит НЕотражённые координаты, конвертер делает y = 384 − y.

Отрисовка: объединённый курсор управляет рулсетом, но не рисуется. Вместо него каждый палец .odr (с HR-отражением) рисуется своим курсором скина, пока палец прижат (затухание 120 мс после отпускания, `Teleport` убирает полосу при новом касании).

## Попадания и статы как в игре
- `app/odr/judgements.go`: при чтении .odr сохраняем objectData по имени игрока (`RecordedResult`, `RecordedObject`, `HasRecorded`, `ObjectData.TickHit`).
  tickSet это java.util.BitSet: бит i → байт i/8, бит i%8 (LSB first); бит i = (i+1)-й вложенный объект слайдера (тики/реверсы/хвост по времени, без головы), последний = хвост ведётся.
  Голова слайдера попадана, если |accuracy| ≤ meh = 250 − 10·(OD−5) мс (промах хранится как meh+13).
- `app/rulesets/osu/ruleset.go` `SendResult`: 300/100/50/miss и голова слайдера заменяются записанными.
- `app/rulesets/osu/slider.go`: для droid-реплея список тиков = `ScorePointsLazer` (как в droid), попадание тика/реверса/хвоста берётся из tickSet.
- `app/rulesets/osu/droidhit.go` (`droidHead`): если в реплее есть данные об объекте и это не промах, голова круга/слайдера засчитывается в момент `start+accuracy` с анимацией и хитсаундом. Позиция курсора и ноутлок игнорируются. Если данных нет, решает danser.

## Счёт droid
`app/rulesets/osu/scoredroid.go` (StatisticV2): строится таймлайн событий как в игре и проигрывается.
- круг / конец слайдера 300/100/50: `amount + int(float32(amount·combo)·diffMod/25)`, комбо+1 (слайдер: только если хвост вёлся);
- голова / реверс +30, тик +10 без бонуса, комбо+1;
- промах круга/головы/тика/реверса → комбо 0; промах только хвоста комбо не рвёт;
- спиннеры: вращения из реплея (`accuracy/4` = spins). Первые `floor(rps·duration)` вращений по 100, остальные по 1000 (без комбо). `rps = 2 + 2·playableOD/10`;
- `diffMod = 1 + min(OD,10)/10 + min(HP,10)/10 + (min(CS,17.62)−3)/4` (float32, GameScene.java);
- итог = round(total · modMultiplier), множитель из `odr.ScoreMultiplier` (HR 1.04, EZ 0.8, DT/NC/HT/CS по скорости, PR, DA, FL, HD, TC, WU/WD, RX/AP...), настройки модов читаются из JSON ScoreInfo;
- порядок событий: если суждение более позднего объекта ≤16 мс перед суждением более раннего (голова следующего слайдера за 3 мс до конца предыдущего), droid судит сначала более ранний (тот же кадр, порядок списка). Это эмулируется в `buildTimeline`;
- отладка: строка лога `osu!droid final score: ...` после последнего события; `DANSER_DROID_DUMP=/tmp/ev.txt` выводит таймлайн событий (id sub time kind amount combo).

Проверка: рендер 480p30 всей карты (~1.5× реалтайма) → таблица в конце лога `danser-cli`; сравнить с `entry.json` из игры. Быстрая проверка счёта: `-start 153` (конец тестовой карты), `grep "droid final"`.

## Как droid-моды попадают в danser
- `app/odr/droidmods.go` `danserMods()` отображает JSON модов .odr (v7+) или legacy-биты + extra-строку (v<7) в `rplpa.ScoreInfo.Mods` (моды danser вместе с их настройками) и в `difficulty.DroidModConfig` (глобальная `difficulty.DroidMods`) для правил, которых у danser нет.
- `app/beatmap/difficulty/droid.go` `droidValues()` применяет сложность в порядке droid: EZ, HR (CS ×1.3), SC (+4 CS), RE (AR/CS/OD/HP), DA как переопределения. До v7 (или с RV6) EZ/RE/HR меняют CS старыми шагами в экранных пикселях, а принудительный DA AR остаётся постоянным в игровом времени.
- PR использует Precise-окна. Custom speed (`CS`, `rateMultiplier`) задаёт `Speed`; pitch меняется только с NC.
- Размер круга и окна (`DroidMode`): радиус = `droidScaleToStandardRadius(droidCSToDroidScale(CS))` (osu-droid `CircleSizeCalculator.kt`, offset 6.855634); окна `DroidHitWindow`: 300 = 75+5(5−OD), 100 = 150+10(5−OD), 50 = 250−10(OD−5). Для CS 3.8 радиус ≈ 45.2 вместо 37.4.

## Формат .odr (источник: osudroid/osu-droid, `src/ru/nsu/ccfit/zuev/osu/scoring/Replay.java`)
- ZIP с одной записью `data` (а `.edr` = ZIP с `entry.json` + `*.odr`; внутри .edr .odr бывает zip без central directory, его читает `localzip.go`).
- `data` = Java ObjectOutputStream:
  1. `ReplayVersion` (сериализованный объект, поле `int version`, текущая = 9). Если первый объект String, версия 0.
  2. String beatmapsetName, String beatmapName, String md5 (md5 .osu файла).
  3. if version>=3: long time, int 300k(geki), 300, 100k(katu), 100, 50, misses; score: v>=9 long, иначе int; int maxCombo; v<6: float+boolean (мусор); String playerName; моды: v>=7 String (JSON), иначе EnumSet<GameMod> (+ v>=4 String extraMods).
  4. int fingers; для каждого пальца MoveArray: int size; затем size раз: int t (time = t>>2, touchType = t&3: 0 DOWN, 1 MOVE, 2 UP); если не UP: x, y — float (v>=5) или short (v<5), в osu!px.
  5. int objectCount; на каждый объект: short accuracy (смещение мс), byte len, len байт BitSet tickSet (для слайдеров), byte result (4=300, 3=100, 2=50, 1=miss).
- Примитивы внутри ObjectOutputStream лежат в TC_BLOCKDATA/TC_BLOCKDATALONG блоках, парсер их склеивает.

## Сборка (Debian trixie / Ubuntu 24.04+)
ВАЖНО: нужен glibc >= 2.38 (prebuilt-либы ссылаются на `__isoc23_sscanf`). На Debian bookworm линковка падает. Использовался образ `golang:1.25-trixie`; `go.mod` требует go 1.27.0 (toolchain go1.27.2), поэтому `GOTOOLCHAIN=auto`.
```
apt-get install -y xorg-dev libgl1-mesa-dev libgtk-3-dev xvfb ffmpeg unzip
GOTOOLCHAIN=auto bash dist-linux.sh dev   # ~2 мин на 4 vCPU
# результат: dist/artifacts/danser-dev-linux.zip
unzip -o dist/artifacts/danser-dev-linux.zip 'danser' 'danser-cli' '*.so' -d ~/danser && chmod +x ~/danser/danser*
```
`tools/ffmpeg/ffmpeg.go` в dist-скрипте падает (`zip: not a valid zip file`). Это не критично, ставим системный ffmpeg через apt.

## Рендер
Карту (.osz) распаковать в папку Songs (`settings/default.json`, `General.OsuSongsDir`); danser находит карту по md5 из реплея. Скины (.osk) в Skins.
```
cd ~/danser
xvfb-run -a -s '-screen 0 1280x720x24' ./danser-cli -replay replay.odr -record -noupdatecheck -quickstart \
  -out myvideo -sPatch '{"Recording":{"FrameWidth":1280,"FPS":30,"FrameHeight":720,"MotionBlur":{"Enabled":false}}}'
# -start 30 -end 50: только кусок (секунды); видео: videos/myvideo.mp4
```
Ошибка `Error connecting to osu!api` безвредна.

Полезные настройки для тестов с полным скином: `Skin.UseColorsFromSkin`, `Skin.Cursor.UseSkinCursor`, `Audio.IgnoreBeatmapSamples` (хитсаунды скина) = true.

Скорость на CPU (4 vCPU, программный OpenGL, без GPU): 720p30 ≈ 0.85× реального времени (3-минутная карта ≈ 3.5 мин), 1080p60 ≈ 0.21× (≈ 14 мин). Долгие рендеры запускать в фоне (`nohup ... &`).

## Окружение разработки
- **Раньше**: облачная машина Zo Cloud (workspace `wsp_RxIaSoixmNvDeTDZ`, машина `danser-droid-dev`, образ golang:1.25-trixie, 4 vCPU / 8 GB, токен GitHub в connection `GitHub`). Баланс ограничен, exec там до 120 с. Эта информация может быть устаревшей.
- **Сейчас**: у владельца нет ПК, разработка идёт без него. Планируется GitHub Codespaces на 4 ядрах. В репо добавлен `.devcontainer/` (пока заготовка, см. «Частично»). Для лаунчера (ImGui) нужен виртуальный экран и noVNC (feature `desktop-lite`, порт 6080); `danser-cli` под `xvfb-run` работает и без этого.
- Всё нужное лежит в репо; продолжать можно где угодно (Codespaces, локально, другой агент).

## Тестовые данные
Тест-реплей: Lost Umbrella [Edward's Extreme], игрок deth, счёт 14 606 651, макс. комбо 1223. Файлы (`test.odr`, `map.osz`, `skin.osk`, синтетические `mods1.odr` HR DT1.25 PR DA-AR9.5 и `mods2.odr` MR HD CS0.8 RE WU SC) лежали на старой облачной машине (`/root/test/`), в репо их нет. Новые тестовые файлы владелец загружает сам.

## Журнал сессий
- **1**: форк, формат .odr, парсер, CLI-конвертер, первый рендер, сборка на Linux.
- **2**: статы из реплея (300/100/50/miss, tickSet), счёт droid, спиннеры, droid-радиус и окна, форс попаданий по реплею, старые реплеи, курсор на каждый палец.
- **3**: пальцы вне кадра (`clampEdge`), рамка поля выключена по умолчанию, точный счёт (порядок событий в кадре).
- **4**: droid-моды (`droidmods.go`, `scoremult.go`), иконки модов, старая формула размера кругов (< v7).
- **5 (синхронизация документации)**: сверка HANDOFF/NEXT_SESSION с кодом, исправлены устаревшие записи (счёт/спиннеры/моды/старый размер кругов/курсоры теперь в «Готово»), описано состояние лаунчера (нет .odr), release.yml (апстримный), devcontainer (заготовка). Добавлен `.devcontainer/`.
- **6 (лаунчер + `rcontroller.go`)**: добавлены `odr.IsReplayFile`, `odr.ParseAnyReadOnly` (без мутации глобального состояния), `odr.FormatMods` и юнит-тесты `app/odr/launcher_test.go`. В `launcher/` (`launcher.go`, `commandbuilder.go`, `knockoutmanager.go`) поддержаны `.odr`/`.edr`, показ версии osu!droid/счёта/комбо/точности/droid-модов и сортировка по 64-битному счёту. В `app/dance/rcontroller.go` поддержан поиск `.odr`/`.edr` (`searchReplayFiles`, `organizeReplays` через `ParseAnyReadOnly`) и отключено ложное timewarp-предупреждение для droid-реплеев. Проверено `go vet ./app/odr/... ./app/dance/...`, `go test ./app/odr/...` и `go build` (включая релизные теги); визуально в ImGui и на реальном `.odr` ещё не проверено.
