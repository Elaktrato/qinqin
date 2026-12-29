# Russian glossary (qinqin, ru)

Standard Russian (литературная норма) as good Russian software writes it: Google, Yandex, Apple, Mozilla and Duolingo in
Russian. The typical reader is a Russian speaker who learns Chinese, Japanese, Korean, German or another language,
often on a phone, or a learner of Russian who wants the interface in Russian. Tone: friendly, plain, short sentences,
no bureaucratese ("осуществить", "данный", "в целях"), no needless anglicisms where a settled Russian software term
exists (Настройки, Войти, Выйти, Загрузить, Скачать, Удалить); established loans stay (аккаунт, сервер, браузер, виджет,
кэш, токен, тег, офлайн).

## Address and verb forms

- The learner is **вы**, always lowercase in running text, mails included: "Ваши карточки" only at the start of a
  sentence, otherwise "ваши карточки", "Хотите продолжить?". Never capital «Вы» mid-sentence, never "ты".
- **Buttons, menu items, tabs and actions**: the **infinitive** or a **noun**, as Google, Yandex and Apple do:
  Сохранить, Отмена, Удалить, Добавить карточку, Начать занятие, Продолжить, Закрыть, Войти, Поделиться.
  Dialog cancel is the noun «Отмена»; cancelling a concrete thing is the infinitive («Отменить приглашение»).
- **Instructions in prose**: the вы imperative: Выберите колоду. Введите пароль. Попробуйте ещё раз. Нажмите
  «Сохранить». No "пожалуйста" on buttons; at most once in a polite message.
- **Status**: short passive participle (neuter when there is no subject) or a noun for a running process:
  Сохранено. Удалено. Пароль изменён. Карточка добавлена. Загрузка… Сохранение… Отправка… Проверка…
- **Past tense with вы** is plural and gender-free: "Вы добавили 5 карточек". Use it freely.
- **Sentence case** everywhere: only the first word and proper names take a capital (Настройки аккаунта, not
  Настройки Аккаунта). Language names, months and weekdays are lowercase in Russian.

## ё

**Write ё always** (всё, ещё, её, приём, изменён, отложено, зачёт, счётное слово). Learners read the interface, and
"все/всё" changes the meaning ("Показать все" = all items, "Показать всё" = everything). Never strip it in sorting
labels or short forms.

## Plurals (important)

Russian has four ICU plural categories. **Every plural must have exactly these four branches: `one`, `few`, `many`,
`other`** (the app's check refuses any other set; `=0` and other `=N` branches the English has stay in addition):

| Category | Numbers | Form | карточка | слово | день | минута |
|---|---|---|---|---|---|---|
| `one` | 1, 21, 31, 101 … (not 11) | nom. sg. | # карточка | # слово | # день | # минута |
| `few` | 2–4, 22–24, 32–34 … (not 12–14) | gen. sg. | # карточки | # слова | # дня | # минуты |
| `many` | 0, 5–20, 25–30, 11–14 … | gen. pl. | # карточек | # слов | # дней | # минут |
| `other` | fractions (1,5; 2,25) | gen. sg. | # карточки | # слова | # дня | # минуты |

`{count, plural, one {# карточка} few {# карточки} many {# карточек} other {# карточки}}`

- **Every `one` branch needs `#`**: `one` also covers 21, 31, 101, so "Добавлена одна карточка" or "Добавлена карточка"
  is wrong for 21. If the English `one` branch says "a card" / "One card", write `# карточка` anyway.
- Agreement happens inside each branch. Adjectives: `one {# новая карточка} few {# новые карточки} many {# новых
  карточек} other {# новой карточки}`. Verbs before the number: `one {Добавлена # карточка} few {Добавлено #
  карточки} many {Добавлено # карточек} other {Добавлено # карточки}` (few/many/other take the neuter singular
  verb: Осталось, Добавлено, Удалено, Найдено).
- `other` is rarely shown (counts are mostly whole numbers) but must still be correct: genitive singular.
- `few` with masculine/neuter adjectives: "2 новых слова" (genitive plural adjective), feminine "2 новые карточки".
- Short labels may avoid the plural with an abbreviation and no inflection: "{count} мин", "{count} ч", "{count} дн.",
  "Карточек: {count}" (the colon pattern needs no plural at all and is often the cleanest choice in a tight label).
- `{count}` outside a plural ("{count} / {total}") stays as is.

## Arguments, cases and gender

Arguments arrive in the **nominative** and **cannot be declined**. Never put a case ending on a placeholder and never
write a construction that needs another case of it.

- **Apposition**: put a declinable noun before the argument and decline the noun: "колода «{deck}»", "в колоду
  «{deck}»", "из колоды «{deck}»", "в группе «{group}»", "книга «{title}»", "пользователю {name}", "от пользователя
  {name}". Titles of decks, books, groups, courses go in «…»; person names do not.
- **Colon**: "Язык: {language}", "Колода: {deck}", "Отправитель: {name}", "Ошибка: {error}".
- **`{language}`** arrives as a lowercase adjective-like name in the nominative ("японский", "китайский"). Write
  "язык: {language}", "Изучаемый язык: {language}", "Выбран язык: {language}". Avoid "{language} язык" even where it
  looks nominative: the word order reads oddly and it breaks as soon as the sentence needs another case. For "{language} words" write "слова (язык: {language})" or
  rephrase ("Слова на изучаемом языке"). Never "на {language}", "по-{language}", "{language}ого".
- **Gender of `{name}`**: a person can be of any gender, and Russian past tense agrees with it («{name} присоединился /
  присоединилась»). Never put a past-tense verb or a short participle/adjective directly after `{name}`. Patterns:
  - present tense: "{name} приглашает вас в группу «{group}»", "{name} хочет добавить вас в друзья";
  - a noun subject that carries the agreement: "Пользователь {name} присоединился к группе" (agrees with
    "пользователь"), "Участник {name} покинул группу";
  - colon or noun phrase: "{name}: новый ответ", "Новый участник: {name}", "Приглашение от пользователя {name}",
    "Запрос в друзья от пользователя {name}";
  - the action as a noun: "{name} — серия 30 дней" rather than "{name} достиг(ла)…".
- Generic masculine for roles is normal Russian (участник, администратор, пользователь, друг); do not write
  "участник(ца)" or slashes.

## Terms (use these every time)

**Study and cards.** card карточка · flashcards карточки · deck колода · note (card's source record) запись · learner's
own note заметка · review (SRS) повторение, to review повторять · due к повторению ("5 карточек к повторению"; tab
«К повторению») · overdue просроченная · new / learning / young / mature / mastered новая / изучаемая / молодая /
зрелая / освоенная (stage names: Новые, Изучение, Молодые, Зрелые, Освоенные) · stage этап · lapse забывание (Lapses
«Забывания») · leech «пиявка» (Leeches «Пиявки»; the literal tag value `leech` stays) · interval интервал · ease
лёгкость · stability стабильность · retention / recall запоминание · answer grades «Снова» / «Трудно» / «Хорошо» /
«Легко» · suspend / unsuspend приостановить / возобновить (suspended приостановлена) · bury отложить до завтра (buried
отложена) · cram интенсивное повторение (button «Интенсив») · study session занятие (Start a session «Начать
занятие»; Focus session «фокус-занятие») · card types: Vocab «Слова», Reverse «Обратная», Cloze «Пропуск», Listening
«Аудирование», Dictation «Диктант», Speaking «Говорение», Read the sentence «Прочитать предложение», Build the
sentence «Собрать предложение» · tile (sentence building) плитка · Starter words / Starter mode / starter deck
стартовые слова / стартовый режим / стартовая колода · theme deck тематическая колода · level deck колода уровня ·
shared deck общая колода · tag тег · scheduling планирование · Word Salad stays in English.

**Progress.** streak серия (дней подряд) · goal цель · XP XP · achievement достижение · level уровень · milestone веха ·
challenge испытание · stats статистика · heatmap тепловая карта (активности) · mastery map карта освоения · progress
прогресс · weekly report итоги недели · time off перерыв · widget виджет · Home «Главная».

**Languages and content.** workspace рабочая область · study language изучаемый язык · interface language язык
интерфейса · meaning language язык значений · dictionary словарь · entry словарная статья (short: статья) · word слово ·
character (CJK) иероглиф (kanji кандзи, hanzi иероглиф, kana кана, hangul хангыль) · character (text length, any script)
символ · reading (Japanese reading of a word) чтение; pronunciation произношение; pinyin пиньинь · stroke / stroke
order черта / порядок черт · radical ключ · sentence предложение · example пример · grammar грамматика · grammar point
грамматическая конструкция · topic тема · conjugation спряжение · aspect (Russian) вид, perfective / imperfective
совершенный / несовершенный · pitch accent музыкальное ударение · tone тон · measure word (Chinese) счётное слово ·
counter (Japanese) счётный суффикс · word family однокоренные слова · sayings пословицы и поговорки (short: Поговорки)
· phrasebook разговорник · collocations сочетаемость (a collocation: сочетание) · memory hook / mnemonic мнемоническая
подсказка · lesson урок · course курс · unit блок · section раздел · placement test тест на определение уровня ·
mistake notebook тетрадь ошибок · tutor (AI) репетитор.

**Reading, writing, practice.** Reader (feature) «Читалка» (in prose: в читалке) · book книга · chapter глава · library
библиотека · feed лента (RSS-лента) · graded readers адаптированные тексты · highlight выделение · bookmark закладка ·
journal дневник · journal entry запись в дневнике · AI review (journal) проверка ИИ (never повторение) · AI ИИ (in long
help once: искусственный интеллект) · practice (area) «Практика»; Practise (button) «Практиковаться» · drill
упражнение · dictation диктант · translation перевод · quiz тест · exam экзамен · practice exam пробный экзамен.

**Social.** group группа · friend друг (# друг / друга / друзей) · member участник · invite пригласить, invitation
приглашение · revoke an invite отозвать приглашение · share поделиться · shared общий · report (button) «Пожаловаться»,
a report жалоба, problem report сообщение о проблеме · block / unblock заблокировать / разблокировать · nudge
напомнить (a nudge: дружеское напоминание) · announcement объявление · inbox входящие · assignment (group) задание.

**Account and server.** settings настройки · account аккаунт · profile профиль · password пароль · passkey ключ
доступа · two-step sign-in двухэтапный вход · recovery code резервный код · authenticator app приложение-аутентификатор
· sign in / sign out / sign up войти / выйти / зарегистрироваться (sign-in as a noun: вход; registration регистрация) ·
Continue with {provider} «Продолжить через {provider}» · user пользователь · admin администратор · server сервер ·
access token токен доступа · tokens (AI usage) токены · provider (AI, sign-in) провайдер · session (signed-in device)
сеанс (study session is занятие) · revoke (token, key) отозвать · cache кэш · Setup (first run) первоначальная
настройка · study setup настройки занятия · maintenance обслуживание · dashboard панель управления · health
(server) состояние · release (software) выпуск; update обновление, to version X «до версии X» · data pack пакет
данных · endpoint конечная точка · off-site backup внешняя резервная копия · passphrase кодовая фраза · audit log
журнал аудита · reset сбросить; Reset to defaults «Сбросить настройки».

**Actions.** import / export импортировать / экспортировать (noun импорт / экспорт) · backup резервная копия · restore
восстановить · upload загрузить · download скачать · delete удалить (gone for good) · remove убрать (from a list, deck or
bar; the thing stays) · clear очистить · edit изменить (button), редактировать (prose, editing mode) · save сохранить ·
cancel отмена / отменить · undo отменить · copy копировать · link ссылка · search поиск / найти · filter фильтр · sort
сортировать · dismiss скрыть · close закрыть · open открыть · add добавить · install / uninstall установить / удалить ·
enable / disable включить / выключить · approve / decline одобрить / отклонить.

**Devices.** email эл. почта (address: адрес эл. почты; "email" alone as a noun: письмо) · notification уведомление ·
push notifications push-уведомления · reminder напоминание · theme тема (оформления) · font шрифт · audio звук ·
voice голос · microphone микрофон · offline офлайн (prose: без подключения к интернету) · sync синхронизировать /
синхронизация · browser браузер · add-on (browser) расширение · app приложение · keyboard shortcut сочетание клавиш.

**Settings screens** (use exactly, also in paths): Account «Аккаунт» · Study «Занятия» · More study options
«Дополнительно о занятиях» · Scheduling and leeches «Планирование и пиявки» · Features «Функции» · Reading aids «Помощь
в чтении» · Visual aids «Наглядные подсказки» · Easier reading «Удобное чтение» · Appearance and layout «Вид и
расположение» · Sound and speaking «Звук и речь» · Keyboard and lookup «Клавиатура и поиск» · Dictionaries and packs
«Словари и пакеты» · Your data «Ваши данные» · Your files «Ваши файлы» · Notifications «Уведомления» · Privacy and
blocked people «Конфиденциальность и блокировки» · Ways to sign in «Способы входа» · Two-step sign-in «Двухэтапный
вход» · Access tokens «Токены доступа» · Workspaces «Рабочие области» · What you already know «Что вы уже знаете» · Time
off «Перерыв» · Server admin «Администрирование сервера» · About and licences «О приложении и лицензии» · Report a
problem «Сообщить о проблеме».

**Language names.** Lowercase adjectives in prose ("японский язык", "учить японский"), capitalised only at the start
of a label or list item: Китайский, Японский, Корейский, Немецкий, Испанский, Португальский, Русский, Литовский,
Малайский, Английский, Итальянский, Французский, Хорватский. Prose: "на японском", "с японского на русский". Never
"яп." or other abbreviations in prose.

## Brand and technical names (keep exactly)

qinqin (lowercase, not declined, no quotes: "в qinqin", "сервер qinqin"), FSRS, Anki, PWA, XP, HSK, JLPT, TOCFL, TOPIK,
OCR, CSV, JSON, URL, API, SMTP, OIDC, S3, WebAuthn, Android, and every dictionary, pack, font and licence name (CC BY-SA
4.0, CC-CEDICT, JMdict, Aozora Bunko, Project Gutenberg). A Latin-script abbreviation joins a Russian noun with a hyphen
when it acts as a modifier: CSV-файл, URL-адрес, JSON-файл, push-уведомление.

## Typography

- **Quotes**: «ёлочки» for UI names, titles and quoted words in running text: нажмите «Сохранить»; nested „лапки“:
  «Колода „Глаголы N5“ удалена». Never "straight" quotes.
- **Settings paths**: «Настройки → Аккаунт → Двухэтапный вход».
- **Ellipsis**: one `…` character, as in the English (Загрузка…). No space before it.
- **Dashes**: a spaced em dash — in prose (Колода удалена — карточки остались); an en dash without spaces in ranges
  (2–4, 10:00–12:00) only if the English has a range; a hyphen only inside words (кто-то, CSV-файл).
- **Spacing**: no space before `. , : ; ! ?`; a space after them. `%` follows the English placeholder (`{percent}%`).
  A no-break space U+00A0 is welcome between a number and a short unit you write yourself ("5 мин"), never required.
- **Numbers** arrive pre-formatted (decimal comma, thousands spaces); never add separators to an argument.
- **Abbreviations** with a period: г., мин (no period), ч (no period), сек (no period), эл. почта, т. е., и т. д. —
  but prefer the full word in prose.
- **Keyboard keys** stay as printed: Shift, Enter, Esc, Tab, Backspace, Ctrl; Space is «пробел» in prose.

## Keep exactly

Every placeholder (`{name}`, `{count}` …); every ICU construct (translate only the text inside branches; never the
keywords `plural`/`select`/`one`/`few`/`many`/`other`/`=0` or `select` values); `#`; HTML-like tags (`<b>…</b>`,
`<a>…</a>`, `<link>…</link>`) around the matching Russian words; Markdown and backticks (`` `qinqin seed` ``); `\n`;
URLs. A `select` keeps all its branches, including `other`.

## General phrases

| English | Russian |
|---|---|
| Loading… / Saving… / Sending… / Checking… / Deleting… | Загрузка… / Сохранение… / Отправка… / Проверка… / Удаление… |
| Saved. / Deleted. / Copied. | Сохранено. / Удалено. / Скопировано. |
| Could not save. / Could not load … | Не удалось сохранить. / Не удалось загрузить … |
| That did not work. | Не получилось. |
| Something went wrong. | Что-то пошло не так. |
| Try again (prose) / Retry (button) | Попробуйте ещё раз. / Повторить |
| Are you sure? | Вы уверены? |
| Optional / Required | необязательно / обязательно |
| On / Off (status) | Вкл. / Выкл. (longer: Включено / Выключено) |
| Yes / No | Да / Нет |
| Learn more | Подробнее |
| See all | Показать все (everything, not items: Показать всё) |
| Not now / Later | Не сейчас / Позже |
| Done / OK | Готово / ОК |
| Back / Next / Previous / Skip | Назад / Далее / Назад (or Предыдущая) / Пропустить |
| Close / Cancel | Закрыть / Отмена |
| Continue / Start | Продолжить / Начать |
| Today / Yesterday / Tomorrow | Сегодня / Вчера / Завтра |
| No cards yet. (empty states) | Карточек пока нет. |

## Short labels

The phone tab bar, chips and buttons have little room: prefer the shortest natural form. Nouns over phrases (Главная,
Занятия, Словарь, Читалка, Прогресс, Ещё); one infinitive over two words (Изменить, not Внести
изменения); colon counts over full sentences ("Новые: {count}"); the abbreviations above for units. Do not shorten
words with a period in a button ("Настр." is never used); find a shorter word instead.

## Settled during drafting

Terms settled by the translators and reviewers go here.

| English | Russian | Reason |
|---|---|---|
| Practice drill titles (Look-alike characters, Counter readings, Separable verbs, Verb forms) | «Похожие иероглифы», «Чтения счётных суффиксов», «Глаголы с отделяемой приставкой», «Формы глаголов» | Practice titles and activity source labels are the same English; one Russian each (character = иероглиф; readings plural; the grammatical term) |
| Activity log / audit log (admin) | журнал аудита (section «Журнал аудита») | Glossary term; the admin section and every mention agree |
| reader key (problem reports) | ключ для чтения | Never «ключ чтения» or «ключ читалки» (Читалка is the Reader) |
| face (passkey prompt) | распознавание лица | The device asks for face recognition, not «лицо» |
| General (default deck) | «Основная», in prose колода «Основная» (never declined) | «Общая» clashes with общая колода = shared deck |
| Romanisation | латинизация («Латинизация») | Settings title; «латиница» only for the Latin script (fonts, spacing) |
| Listen hands-free | «Слушать на ходу» | One label for the page and the button |
| AI key / API key | «ключ ИИ» where the English says AI key; «API-ключ» for the provider's API key field and where the English says API key | Follows the English, which keeps both |
| Colon counts | genitive plural before the colon: «Ошибок: {count}», «Уроков: {amount} из {target}», «Аплодисментов: {n}» | Count label pattern; stage names as category labels («Новые: {count}») stay |
| Section names quoted in text | exactly the label: «Резервные копии», «Доступно для установки», «Администрирование сервера → …» | Paths and quotes match the real screen labels |
| download (server/app fetching files) | скачивать / скачивание | upload = загружать; «Загрузка…» only for loading or uploads |
| typing the answer | «Введите …» / «ввести» | Never «напечатайте» |
| Saved per workspace. | «Настройки сохраняются отдельно для каждой рабочей области.» | The bare «Сохраняется…» has no subject |
| Read with AI (journal photo) / Offline reading (OCR) | «Распознать с ИИ» / «офлайн-распознавание», «Распознать офлайн» | Photos are recognised, not read |
| cheer (social) | «Подбодрить», noun подбадривание | «поддержка» is taken by upvotes |
| Review ahead / cram | «Повторение заранее» / «Интенсив» | Never «опережающее повторение» |
| I'm not sure (self-assessment answer) | «Сомневаюсь» | «Не уверен» is gendered |
| Reset to default | «Сбросить настройки», «вернуть … по умолчанию», «восстановлены настройки по умолчанию» | «до умолчания» is colloquial |
| instance (server) | сервер, на своём сервере | «экземпляр» is unclear to users |
| Tones (card type) | «Тоны» | Card type name as in the study session |
| daily goal | дневная цель | Never «цель дня» |
| online / offline in prose | «когда появится (будет) подключение к интернету» | Not «когда вы будете онлайн», «откройте онлайн» |
