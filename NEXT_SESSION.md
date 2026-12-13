# Промпт для следующей сессии

Скопируй текст ниже в новый чат с агентом.

---

Продолжаем мой форк danser-go для osu!droid: https://github.com/EINSK0/danser-go-osu-droid (ветка master). Он рендерит реплеи osu!droid (.odr) в видео. Сначала прочитай в репо HANDOFF.md и NEXT_SESSION.md: там всё, что уже сделано и как это устроено. ПК у меня нет, всё делаем на облачной машине. Баланс ограничен, так что экономь: машина только CPU (4 vCPU / 8 GiB), останавливай её после работы, тестируй короткими клипами 480p (-start/-end), полный рендер делай только когда попрошу. Пиши мне по-русски и коротко. Почаще коммить и пушь, обновляй HANDOFF.md.

Окружение: образ Debian trixie (нужен glibc >= 2.38), Go, gcc, xvfb, ffmpeg, git, zip/unzip. GitHub подключи через connection с токеном (сам токен в чат не пиши). Сборка: `bash dist-linux.sh dev`, потом `unzip -o dist/artifacts/danser-dev-linux.zip 'danser' 'danser-cli' '*.so' -d ~/danser`. Рендер: `xvfb-run -a -s '-screen 0 1280x720x24' ./danser-cli -replay X.odr -record -noupdatecheck -quickstart -out NAME -sPatch '{"Skin":{"CurrentSkin":"..."},"Recording":{"FrameWidth":1280,"FrameHeight":720,"FPS":30}}'`. Карты (.osz) распаковывай в Songs, скины (.osk) в Skins (пути смотри в settings/default.json). Исходники osu!droid для сверки формул: https://github.com/osudroid/osu-droid. Тестовые .osz/.odr/скин я загружу сам.

Задачи по порядку:
1. Курсор на каждый палец: в .odr есть данные по всем пальцам, сейчас они склеены в один курсор (app/odr/convert.go). Нужно рисовать каждый палец отдельным курсором или тапом, как в droid. Попадания уже берутся из реплея (app/rulesets/osu/droidhit.go), это не трогай.
2. PP-счётчик по формулам osu!droid (dpp; пакет com.rian.osu.difficulty / performance в репо osu-droid). В настройках сделай выбор: dpp (droid) или pp (обычный osu!). Учти droid-моды из ScoreInfo.
3. Счёт: бонус за спиннеры и множители droid-модов в app/rulesets/osu/scoredroid.go, чтобы score совпадал с игрой до единицы. Сейчас на тесте 14,606,744 против 14,606,651 в игре.
4. Размер кругов для старых версий реплеев (< 7): в CircleSizeCalculator.kt есть old-формулы, а сейчас всегда используется новая (app/beatmap/difficulty/droid.go).

Идеи на потом (спроси меня, что делать):
- HUD в стиле osu!droid: расположение score / acc / combo, droid-шрифты и элементы скина из skin.json.
- Hit error bar и UR по записанной точности из .odr (данные уже есть: ObjectData.Accuracy).
- Убрать ложное предупреждение «replay was probably timewarped» для .odr.
- Поддержать droid-моды: Precise (окна), Small Circle, ReallyEasy, Custom Speed, Force AR/CS/OD, Traceable и т.д.
- Автоскачивание карты по MD5 из реплея (зеркала вроде osu.direct / catboy.best), чтобы хватало одного .odr.
- GitHub Actions: собирать релиз автоматически, чтобы не нужна была своя машина для сборки.
- Простой сайт или бот: кидаешь .odr (и скин), получаешь видео.
- Пресеты качества (480p / 720p / 1080p, 60 fps, motion blur) одной опцией.

Контекст: статы (300/100/50/miss, acc, ранг, max combo) уже совпадают с игрой. Попадания, анимации и хитсаунды идут по данным реплея, круги и окна попадания как в droid.
