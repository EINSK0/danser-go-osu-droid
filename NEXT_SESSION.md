# Промпт для следующей сессии

Скопируй текст ниже в новый чат с агентом.

---

Продолжаем мой форк danser-go для osu!droid: https://github.com/EINSK0/danser-go-osu-droid (ветка master). Он рендерит реплеи osu!droid (.odr) в видео. Сначала прочитай в репо HANDOFF.md: там актуальное состояние и устройство проекта. Не считай что-то несделанным, не проверив по коду (`grep`, `ls app/odr`): в HANDOFF указано, что уже готово. ПК у меня нет, всё делаем в облаке (планируется GitHub Codespaces, 4 ядра, только CPU, программный OpenGL). Пиши мне по-русски и коротко. Тестируй короткими клипами 480p (`-start`/`-end`), полный рендер делай только когда попрошу. Почаще коммить и пушь. В конце сессии обнови HANDOFF.md (перенеси сделанное в «Готово», обнови «Журнал сессий») и этот файл.

Окружение: Debian trixie / Ubuntu 24.04+ (нужен glibc >= 2.38), Go (go.mod требует 1.27, `GOTOOLCHAIN=auto`), gcc, xvfb, ffmpeg, git, zip/unzip. Сборка: `bash dist-linux.sh dev`, потом `unzip -o dist/artifacts/danser-dev-linux.zip 'danser' 'danser-cli' '*.so' -d ~/danser`. Рендер: `xvfb-run -a -s '-screen 0 1280x720x24' ./danser-cli -replay X.odr -record -noupdatecheck -quickstart -out NAME -sPatch '{"Recording":{"FrameWidth":1280,"FrameHeight":720,"FPS":30}}'`. Карты (.osz) распаковывай в Songs, скины (.osk) в Skins (пути в settings/default.json). Исходники osu!droid для сверки формул: https://github.com/osudroid/osu-droid. Тестовые .osz/.odr/скин я загружу сам.

## Что уже сделано (кратко, подробности в HANDOFF.md)
Парсер .odr/.edr, рендер через CLI, курсор на каждый палец, попадания и статы по реплею, счёт droid (совпадает с игрой точно, включая спиннеры и множители модов), droid-размер кругов и окна (в том числе для реплеев < v7), droid-моды (CS, DA, SC, RE, PR и др.), иконки модов. Не переделывай это.

## Задачи по порядку

1. **Интерфейс для droid (launcher).** Сейчас всё только через CLI. Лаунчер `launcher/` (ImGui) уже умеет конфиги, настройки, выбор карты и запуск рендера, но не знает про .odr:
   - `launcher/launcher.go` `selectReplay()`: диалог фильтрует только `*.osr`, добавить `.odr` и `.edr`;
   - `loadReplay()`: убрать проверку `.osr` и заменить `rplpa.ParseReplay` на `odr.ParseAny`;
   - показывать droid-моды (CS, PR, SC, RE и др.) и игрока/счёт из .odr в лаунчере;
   - цель: управлять всеми настройками и рендером из интерфейса danser, включая `Cursor.DroidFingerCursors`.
2. **Devcontainer для Codespaces.** `.devcontainer/devcontainer.json` пока заготовка (образ ubuntu-24.04 + порт 6080). Добавить feature `desktop-lite` (noVNC), Go, apt-зависимости (`xorg-dev libgl1-mesa-dev libgtk-3-dev xvfb ffmpeg`), postCreate-сборку, чтобы лаунчер открывался в браузере и рендерил. Проверить, что программный OpenGL подходит для лаунчера.
3. **dpp (PP по формулам osu!droid).** Порт пакета `com.osudroid.difficulty` / `com.rian.osu.difficulty` и `performance` из osu-droid в Go (~5k строк Kotlin), рядом с `app/rulesets/osu/performance/`. В настройках выбор: dpp (droid) или pp (osu!). Учесть droid-моды из ScoreInfo.
4. **GitHub Actions.** `.github/workflows/release.yml` это неизменённый файл апстрима (Windows + Linux amd64, draft release). Проверить на форке, при необходимости упростить до Linux-сборки, чтобы не нужна была своя машина для сборки.
5. **Пробелы по модам и реплеям** (список в HANDOFF.md): WU/WD (скорость во время игры), RD (рандом позиций), AD/FR/SY/MU (эффекты), старый стэкинг v6, проверка на настоящих реплеях с модами (HR/MR/HD/FL) и на реальном старом реплее с extra-модами. Убрать ложное предупреждение «replay was probably timewarped» для .odr (`app/dance/rcontroller.go`).

## Идеи на потом (спроси меня, что делать)
- HUD в стиле osu!droid: расположение score / acc / combo, droid-шрифты и элементы скина из skin.json.
- Hit error bar и UR по записанной точности из .odr (данные есть в `ObjectData.Accuracy`; сначала проверить, как штатный hit error meter danser ведёт себя с `droidhit.go`).
- Автоскачивание карты по MD5 из реплея (зеркала вроде osu.direct / catboy.best), чтобы хватало одного .odr.
- Пресеты качества (480p / 720p / 1080p, 60 fps, motion blur) одной опцией.
- Простой сайт или бот: кидаешь .odr (и скин), получаешь видео.
