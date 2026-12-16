# Spanish glossary (qinqin, es)

Neutral international Spanish (`es`), readable in Spain and in Latin America: no voseo, no vosotros, no regionalisms
where a neutral word exists (ordenador/computadora → dispositivo; móvil/celular → teléfono; coger → tomar, elegir).
Address the learner as **tú** everywhere, the mails included (never usted). Buttons and menu items use the
infinitive (Guardar, Añadir tarjeta); instructions use the tú imperative (Elige…, Escribe…). Sentence case in titles
and buttons (Ajustes de la cuenta, not Ajustes De La Cuenta). Gender-neutral where it costs nothing (Debe quedar al
menos una persona con permisos de administración, not “un administrador”).

FSRS, Anki, PWA, qinqin, XP, HSK, JLPT, TOCFL, OCR, CSV, URL, API, SMTP, OIDC and every dictionary, pack, font and
licence name stay as they are.

## Typography

- Opening marks: ¿…? and ¡…! always.
- Quotes: angular quotes «…» for a feature, button, screen or setting quoted in running text (pulsa «Guardar»);
  nested “…” inside «…».
- Settings paths in running text: one pair of quotes with arrows, «Ajustes → Cuenta» ("Settings → AI" = «Ajustes → IA»).
- Ellipsis: one `…` character as in the English (Cargando…, Guardando…).
- Dash: a spaced en dash ` – ` where the English uses a spaced em dash; ranges unspaced (1–5).
- `{label}: {value}` stays with a colon and a space; the ` · ` separator of stats rows stays ` · `.
- Numbers and dates arrive already formatted; never add a decimal point or comma to an argument.
- `{percent} %` takes a space only if the English has one (the argument is already formatted).

## Plurals

Spanish has three CLDR categories: `one`, `many`, `other` (`many` is for one million and its multiples: “1 millón
de tarjetas”). Every plural must have all three: `{count, plural, one {# tarjeta} many {# de tarjetas} other {#
tarjetas}}`. When the noun follows `#` directly, write `many` as `# de <plural>`; otherwise copy `other`.

## General rules

- "Could not X." → No se pudo X. (No se pudo guardar.) · "Try again." → Inténtalo de nuevo. · Retry (button) →
  Reintentar.
- "Loading…" → Cargando… · "Saving…" → Guardando… · "Saved." → Guardado. · "Sending…" → Enviando… · "Checking…" →
  Comprobando…
- "That did not work." → No ha funcionado. · "Not now" → Ahora no · Cancel → Cancelar · Close → Cerrar · Back →
  Volver · Next → Siguiente · Done → Listo · OK → Aceptar.
- Delete → Eliminar · Remove (from a list) → Quitar · Clear → Borrar · Edit → Editar · Rename → Cambiar nombre.
- Turn on / off → Activar / Desactivar · On / Off (state) → Activado / Desactivado.
- Tap/click in prose → pulsar (works for touch and mouse); type (keyboard) → escribir.
- Prefer the present perfect only where Spain and Latin America agree; the preterite (se guardó) reads fine
  everywhere, but status lines use the participle (Guardado.).

## Terms

| English | Spanish | Note |
|---|---|---|
| deck | el mazo | as Anki ES |
| card / flashcard | la tarjeta | |
| note (Anki note) | la nota | as Anki ES |
| review (noun / verb, flashcards) | el repaso / repasar | |
| review (journal: the AI's feedback) | la revisión / revisar | keeps it apart from flashcard repaso |
| due / overdue | pendiente / atrasada | “3 pendientes”, “tarjetas pendientes” |
| new / learning / young / mature / mastered | nueva / en aprendizaje / joven / madura / dominada | Anki ES; stats labels Nuevas, Aprendizaje, Jóvenes, Maduras |
| lapse | el olvido | “olvidada 3 veces” |
| Again / Hard / Good / Easy | Otra vez / Difícil / Bien / Fácil | Anki ES grade buttons |
| suspend / unsuspend | suspender / reactivar | |
| bury / buried | posponer / pospuesta (hasta mañana) | |
| leech | la tarjeta problemática | not Anki's “sanguijuela” |
| review ahead / cram | Adelantar repasos / Repaso intensivo | |
| schedule (due dates) | el calendario de repasos | |
| streak / day streak | la racha / días seguidos | |
| goal / daily goal | la meta / la meta diaria | |
| level (XP) | el nivel | |
| level (HSK, JLPT, course) | el nivel | “HSK 3”, “nivel N5” |
| placement test / level check | la prueba de nivel / la comprobación de nivel | |
| workspace | el espacio de trabajo | |
| study language / interface language | el idioma de estudio / el idioma de la interfaz | |
| explanation language | el idioma de las explicaciones | |
| reader (feature) | el Lector | |
| lookup / look up | la consulta / consultar, buscar | lookup history = historial de consultas |
| popup | la ventana emergente | |
| entry / headword | la entrada / el lema | |
| reading (of a word) | la lectura | on/kun: lectura on / lectura kun; Chinese: pronunciación where clearer |
| gloss / meaning / sense | la traducción / el significado / la acepción | |
| example sentence | la oración de ejemplo | |
| cloze | completar huecos / tarjeta de huecos | card type label: Huecos |
| reverse card | la tarjeta inversa | |
| Listening / Dictation / Speaking (card types and tasks) | Escucha / Dictado / Habla | {kind} card = tarjeta de {kind} |
| Word Salad | Ensalada de palabras | |
| Build the sentence | Ordena la oración | |
| drill | el ejercicio | |
| practice (area / verb) | Práctica / practicar | |
| course / unit / lesson / section exam | el curso / la unidad / la lección / el examen de sección | |
| graded reader | la lectura graduada | |
| mistake notebook | el cuaderno de errores | |
| journal | el diario | |
| follow-up question | la pregunta de seguimiento | |
| conversation partner (AI) | el compañero de conversación | |
| study buddy (mascot) | el compañero de estudio | |
| pack / data pack | el paquete / el paquete de datos | |
| package (server-built download) | el paquete de descarga | |
| dictionary / frequency list / sources | el diccionario / la lista de frecuencia / las fuentes | |
| backup / restore | la copia de seguridad / restaurar, la restauración | |
| account / administrator / admin | la cuenta / el administrador / admin | gender-neutral in prose: la administración |
| sign in / sign out / sign up | iniciar sesión / cerrar sesión / registrarse | |
| two-step sign-in | la verificación en dos pasos | the code: el código de verificación; recovery code = código de recuperación |
| passkey | la llave de acceso | as Google and Apple ES |
| access token | el token de acceso | |
| disable / disabled / enable (an account) | bloquear / bloqueada / desbloquear | never “desactivar” for accounts |
| session (study) / sign-in session | la sesión de estudio / la sesión | |
| offline / sync | sin conexión / sincronizar, la sincronización | |
| settings / appearance / theme | los Ajustes / la Apariencia / el tema | |
| romanisation | la romanización | |
| tone / tone sandhi / tone pair | el tono / el sandhi tonal / el par de tonos | |
| stroke order / stroke / radical | el orden de trazos / el trazo / el radical | |
| writing pad | el panel de escritura | |
| measure word / counter | el clasificador | |
| conjugation | la conjugación | |
| mastery map | el mapa de dominio | |
| heatmap | el mapa de calor | |
| activity / stats / milestone | la actividad / las estadísticas / el hito | |
| study plan / exam target | el plan de estudio / el objetivo de examen | |
| add-on (browser) | el complemento | |
| widget | el widget | |
| library | la biblioteca | |
| upload / download | subir / descargar | |
| AI / API key / provider | IA / la clave de API / el proveedor | |
| notification / reminder / quiet hours | la notificación / el recordatorio / las horas de silencio | |
| tag | la etiqueta | |
| highlight / bookmark | el resaltado, resaltar / el marcador | |
| licence / attribution / public domain | la licencia / la atribución / dominio público | |
| instance (self-hosted server) | la instancia | |
| vacation | las vacaciones | |
| hint | la pista | |
| I know this (button) | Ya lo sé | |

Terms drafters add while translating go under a new heading at the end, with the chunk that settled them.

## Settled after chunks 01–05

| English | Spanish | Note |
|---|---|---|
| Available to install (packs.available.title) | Disponibles para instalar | ASSUMED in admin.speech.whereToInstall |
| Check for new releases | Buscar nuevas versiones | quoted in admin.update.apply.blocked.checkDisabled |
| Continue with … (auth.oidc.continueWith) | Continuar con … | ASSUMED in admin.signin.field.nameHint |
| Home (nav.home) | Inicio | used in common.errorPage.text |
| Offline reading (OCR without AI) | el OCR local | "Read it offline instead" = "Léela con el OCR local"; check against journal.photo.* in other chunks |
| Report (button) | Denunciar | check against other chunks' moderation strings |
| Settings → Account / Features / Reading aids | «Ajustes → Cuenta» / «Ajustes → Funciones» / «Ajustes → Ayudas de lectura» | settings.screens.* names, chosen here |
| Setup (first-run) | la configuración | |
| Sound and speaking (settings.screens.sound) | Sonido y habla | ASSUMED in admin.speech.offerSub; align with the draft of that key |
| Starter mode | el modo Inicial | unsure; must match whoever translates the #214 feature name |
| activity log | el registro de actividad | |
| announcement | el aviso | announcements.*; banner = el banner |
| approve / deny, decline | aprobar / rechazar | |
| assignment (group) | la tarea | |
| audit log | el registro de auditoría | |
| authenticator app | la app de autenticación | |
| branding (server) | la imagen del servidor | admin |
| bucket / endpoint | bucket / endpoint | S3 terms left in English |
| budget (AI) / call / tokens | el presupuesto / la llamada / tokens | |
| build (server) | la compilación | |
| catch-up lesson | Refuerzo {n} | avoids repaso (flashcards) |
| challenge (group) | el reto | |
| client ID / client secret | ID de cliente / secreto de cliente | OAuth |
| counter (Japanese) and measure word (Chinese) | el clasificador | both map to clasificador per glossary; activity labels identical |
| dashboard (admin) | el panel | |
| disable an account (status) | Cuenta de {name} bloqueada | per glossary bloquear |
| dismiss (banner/notice) | descartar | |
| download package build | compilar / volver a compilar | |
| dry run (inactivity) | la simulación / la vista previa | |
| email codes (two-step) | los códigos por correo | |
| exempt / exemption | exento, eximir / la exención | inactive-account policy |
| friend (social) | la amistad | "100 amistades", gender-neutral |
| group admin | quien administra el grupo / la administración del grupo | gender-neutral, like the glossary's "la administración" |
| group admins | quienes administran el grupo | gender-neutral |
| health (admin checks) | el estado | Health heading/section = Estado |
| home page / Home layout | la página de inicio / el diseño de inicio | |
| host agent | el agente del host | |
| imprint (legal page) | Aviso legal | |
| inactive account policy | la política de cuentas inactivas | |
| invite / invite link | la invitación / el enlace de invitación | |
| issuer / claim / scopes | el emisor / el claim / los scopes | OIDC terms; claim and scopes kept |
| item (study item) | el elemento | |
| keys: Shift / Enter / Backspace / Space | Mayús / Intro / Retroceso / Espacio | Spanish keyboard labels |
| linked account / link / unlink | la cuenta vinculada / vincular / desvincular | |
| logo | el logotipo | |
| look-alike characters | los caracteres parecidos | drill label |
| maintenance mode | el modo de mantenimiento | |
| member (role) | miembro | |
| mnemonic | la mnemotecnia | |
| natural voice (server Kokoro TTS) | la voz natural | |
| natural voice / clip / clip cache | la voz natural / el clip / la caché de clips | |
| off-site backup | la copia de seguridad externa | |
| off-site backup / passphrase | la copia de seguridad externa / la frase de contraseña | |
| orphaned files | los archivos huérfanos | |
| own sentence | la oración propia | |
| part of speech | la categoría gramatical | |
| participant | el participante | |
| passphrase | la frase de contraseña | |
| passphrase (backup) | la frase de contraseña | |
| placement (course) / Find your place | Prueba de nivel | per glossary placement test |
| quota | la cuota | |
| redeploy / stack / image | volver a desplegar / el stack / la imagen | Docker/Portainer |
| registration / sign-up (request) | el registro / la solicitud de registro | admin section "Sign-up" = Registro |
| release / latest release / release notes / pre-release | la versión / la última versión / las notas de la versión / la versión preliminar | |
| report (moderation) | la denuncia | audit filter |
| reset link | el enlace de restablecimiento | |
| restore test | la prueba de restauración | |
| reverse proxy / post-quantum | el proxy inverso / poscuántico | |
| seed (qinqin seed) | el seed | command name kept |
| server admin | la administración del servidor | |
| server admin (person) | admin del servidor; prose: la administración / quienes administran | |
| shared AI endpoint | el endpoint de IA compartido | |
| sign-in service (OIDC) | el servicio de inicio de sesión | |
| sign-in service / provider | el servicio de inicio de sesión / el proveedor | section: Proveedores de inicio de sesión |
| sign-up (pending account) | el registro | "registros pendientes de aprobación" |
| sign-up (pending registration) | el registro | |
| speech engine | el motor de voz | |
| spent (AI usage) | el consumo | |
| stage (New…Mastered) | la etapa | |
| storage | el almacenamiento | |
| study event | el evento de estudio | backup counts |
| suggestion / withdraw (corrections) | la sugerencia / retirar | |
| target (challenge) | el objetivo | "Tu objetivo" |
| terms of use | las condiciones de uso | |
| terms of use / legal pages | las condiciones de uso / las páginas legales | |
| tile (word tile) | la ficha | |
| two-factor authentication | la verificación en dos pasos | same as two-step sign-in |
| unit test (course) | el test de la unidad | section exam = examen de sección |
| update log | el historial de actualizaciones | |
| upload (noun) | la subida | |
| web push | las notificaciones push web | |
| word edit | la edición de palabra | backup counts |
| word tile | la ficha (de palabra) | |
| words met (course) | palabras vistas | |
| write-ahead log / checkpoint | el registro de escritura anticipada (WAL) / checkpoint | checkpoint left in English |

## Settled after chunks 06–15 (binding where drafts disagreed)

- Card types and session tasks use the tú imperative: «Lee la oración», «Ordena la oración», «Reconoce», «Recuerda»,
  «Completa el hueco», «Escribe». The Scripts feature (kana/hangul/Cyrillic trainer) is «Escrituras»; script practice
  = la práctica de escrituras; Simplified/Traditional script = la escritura simplificada/tradicional.
- Starter mode = el modo Inicial; starter deck = el mazo inicial; starter words = las palabras iniciales.
- level scheme = el sistema de niveles; study tier (0–2) = la fase (keeps «nivel» for HSK/JLPT levels).
- log loss = la pérdida logarítmica (log loss); weakest / weak spots = los puntos débiles («Practicar puntos débiles»).
- correction guidance (journal) = las pautas de corrección. Shadowing stays «Shadowing».
- Due as a column/sort with dates = «Próximo repaso»; due as a state/count = pendiente(s).
- fonts = las fuentes tipográficas (Sources page = «Fuentes»). video = video (no accent).
- Moderation report = la denuncia / «Denunciar»; reporting a content error (wrong picture, AI example) = «Informar de un
  error», noun el aviso; «Informar de un problema» for bug reports. Announcement = el aviso (banner).
- friend = la amistad (counts: «100 amistades»); nudge = el toque; cheer = los ánimos.
- Screen names as drafted (quote them exactly): Inicio, Progreso, Más, Estudio, Ajustes, «Ajustes → Cuenta»,
  «Ajustes → Funciones», «Ajustes → Ayudas de lectura», Ayudas visuales, Lectura más fácil, Descansos, Programación.

| English | Spanish | Note |
|---|---|---|
| "down" (Mature or better) | afianzados | stats.map.head |
| About and licences | Acerca de y licencias | matches «Acerca de» used in chunk 0x |
| Allow / Deny (permission select) | Permitir / Denegar | |
| A–B loop / loop a line | el bucle A–B / repetir la línea | |
| Busiest (day) | Día con más | label; unsure, short |
| Cheer (profile nudge) / Cheered | Animar / Ánimo enviado | |
| Due (column, sort, filter with dates) | Próximo repaso / Fecha de repaso | state and tab stay Pendiente(s) |
| Easier reading / Visual aids / Reading aids | Lectura más fácil / Ayudas visuales / Ayudas de lectura | settings.screens.* |
| Feedback (haptics section) | Respuesta | |
| Forecast (Progress tab) | la previsión | |
| Free libraries | Bibliotecas gratuitas | |
| Graded (reader tile) | Graduadas | short for lecturas graduadas |
| Hint (button) | «Pista» | quoted in settings.hints.intro, settings.aids.picturesNote |
| How strict (speaking): Easy / Normal / Strict | Exigencia: Suave / Normal / Estricta | |
| I know it / Not sure (placement, level check) | Lo sé / No lo tengo claro | gender-neutral; levelCheck.how quotes both |
| Import / Add your own text | Importar / Añadir tu propio texto | |
| Interface language → Browser default | Como el navegador ({language}) | |
| Make active (AI provider) | Usar / Usar {name} | short button |
| More (nav.more, quoted) | «Más» | |
| New: (starter card progression) | Novedad: | |
| Normal speed (dictation) | «Velocidad normal» | quoted in settings.dictation.slowNote; align with flashcards.dictation.normalSpeed (chunk 06) |
| Not quite | Casi | |
| Not quite. | No exactamente. | practice feedback |
| Not today (bury) | Hoy no | sub: Posponer hasta mañana |
| Offline (photo reading engine) | OCR local | per settled "el OCR local" |
| Overview (Progress tab) | Resumen | |
| Practise weak spots | Practicar puntos débiles | |
| Progress (nav / area) | «Progreso» | stats.backToProgress; match nav.progress |
| Progress → Goals | «Progreso → Metas» | settings.goal.moved; align with nav.progress / stats.tabs.goals |
| Ready-made decks / Ready | Mazos listos para usar | check against Decks → Ready tab label in chunk 06 |
| Recall, last 30 days | Retención, últimos 30 días | must match the Stats key with the same English |
| Report a problem | Informar de un problema | not "Denunciar" (that is moderation) |
| Right. | Correcto. | practice feedback |
| Scheduling and leeches (screen) | Calendario y tarjetas problemáticas | |
| Scheduling: {label} | Programación: {label} | |
| Scripts (trainer) / writing system / script practice | Escrituras / el sistema de escritura / la práctica de escrituras | |
| Settings → Keyboard / Stats → Week | «Ajustes → Teclado» / «Estadísticas → Semana» | assumed tab names |
| Starter deck | el mazo Inicial | matches «modo Inicial» |
| Starter words | las palabras iniciales | follows "modo Inicial" from chunks 01–05 |
| Study (nav section) | Estudio | settings.appearance.koi.sub, «Ajustes > Estudio > Ayudas visuales» |
| Take a photo | Hacer una foto | |
| Time off (settings screen) | Descansos | unsure: chosen for the screen name; vacation itself = vacaciones |
| Type / Write (script modes) | Teclear / Escribir | Teclear keeps keyboard typing apart from handwriting |
| Visual aids | Ayudas visuales | settings.aids.title |
| Vocab (card type) | Vocabulario | |
| accent (theme colour) | el acento | theme editor |
| active (day) | con actividad / sin actividad | Days active = Días con actividad |
| applaud / applause | aplaudir / el aplauso | |
| assignment due / overdue | Fecha límite, Para el {date} / Atrasada | |
| block (a person) / unblock | bloquear / desbloquear | same verb as disabling an account (glossary); see unsure |
| bottom bar / side menu | la barra inferior / el menú lateral | phone navigation |
| box (photo crop) | el recuadro | |
| bundled / ship with | se incluye(n) | |
| character map | el mapa de caracteres | mastery map = mapa de dominio |
| cheers (social nudges) | los ánimos | |
| comment (noun / button) | el comentario / Comentar | |
| companion cards | las tarjetas complementarias | unsure of meaning |
| components of a character (parts) | los componentes | origin roles: componente / sonido / significado |
| comprehension check | Comprobar si lo he entendido | |
| conjugation forms | causativa, pasiva, potencial, volitiva, cortés, negativa simple, pasado simple, forma て, condicional con ば / たら | practice.conjugation.* |
| contrast check / pair | la comprobación de contraste / el par | |
| core widgets | los widgets básicos | |
| correction guidance (journal) | las pautas de corrección | |
| cram (bulk action) | Repaso intensivo | per glossary |
| custom endpoint | el endpoint personalizado | |
| deck author | la autoría | "{name} (autoría)", "la autoría quitó" – unsure, maybe "autor/a" preferred |
| default (value) | predeterminado / el valor predeterminado | |
| default parameters | los parámetros predeterminados | |
| defaults (for new members/accounts) | los valores predeterminados | Server default = Valor predeterminado del servidor |
| digest (email) | el resumen | |
| dismiss / reopen (correction) | Descartar, Descartada / Reabrir | |
| expire / expiry | caducar / la caducidad | |
| focus session | la sesión focalizada | card tag: Enfoque |
| fonts (Sources page) | las fuentes tipográficas | avoids clash with «Fuentes» (= Sources page) |
| fonts (pack type) | Fuentes tipográficas | avoids clash with Sources = Fuentes |
| forecast | la previsión | |
| friend request | la solicitud (de amistad) | friends = amistades per settled term |
| friend request / Add friend / Remove friend | la solicitud de amistad / Enviar solicitud de amistad / Eliminar amistad | follows "friend = la amistad" |
| grade (Again/Hard/Good/Easy) | la calificación | |
| grade (school grade, kyōiku / HK primary) | el grado escolar / Grado {n} | unsure: Spain says "curso", but curso = course |
| grade (verb/noun, flashcards) | calificar / la calificación | as app.shortcuts.action.grade; key lines "1–4 califican" |
| grade buttons (theme) | Botones de respuesta | token "Grade: Again" = «Respuesta: Otra vez» |
| grammar point / pattern | el punto gramatical / la estructura | |
| grammar topic (filter) | el tema | |
| hide / show again (moderation) | ocultar / volver a mostrar | |
| hover lookup | la consulta al pasar el ratón | |
| import (noun, shared deck) | la importación | |
| interval / stability / difficulty | el intervalo / la estabilidad / la dificultad | FSRS card panel |
| journal buttons Review / Ideas / Read with AI | «Revisar» / «Ideas» / «Leer con IA» | quoted in settings.ai.note; align with journal.editor.review, journal.ideas.title, journal.photo.readAi (chunk 08) |
| keep (dictionary on device) / kept | guardar en este dispositivo / guardado | |
| known (declared) / declaration | conocida / la declaración | settings.known.* |
| leaving locked | Salida bloqueada | |
| leech (settings heading/label) | Tarjetas problemáticas / problemática | "Leech settings" = ajustes de tarjetas problemáticas; the literal tag “leech” stays untranslated |
| leeches (filter, saved view) | Tarjetas problemáticas | per glossary leech |
| lemmatizer rules | las reglas de lematización | |
| letter (kana, hangul, Cyrillic in script trainer) | el carácter | "Latin letter" stays letra latina |
| level deck | el mazo de nivel | |
| level list | la lista de niveles | |
| level list (study plan) | la lista de niveles | |
| level scheme / scheme | el sistema de niveles / Sistema | |
| line spacing / letter spacing / word spacing | interlineado / espacio entre letras / espacio entre palabras | |
| log loss / fitting / optimise | la pérdida logarítmica / el ajuste / optimizar | RMSE kept |
| mark done | marcar como hecho | |
| memory score | la puntuación de memoria | |
| milestones feed / activity feed | Hitos / Novedades (tab) / Novedades de actividad (permission) | |
| model (pronunciation to imitate) | el modelo | Say it recorder |
| moderator (hid this) | la moderación | gender-neutral: "La moderación ocultó…" |
| moderator (hidden by) | la moderación | gender-neutral: "Ocultada por la moderación" |
| mora | la mora | |
| notice (shared journal) | la novedad | "# novedades"; keeps it apart from announcement = el aviso |
| nudge (friends) | el toque / dar toques | like Facebook's "poke" in ES; mute = silenciar |
| nudge / cheer | el toque / los ánimos | friends.* not yet drafted; align |
| offline data / On this device | los datos sin conexión / En este dispositivo | |
| optimizer / weight (FSRS) | el optimizador / el peso | |
| outbox items (card change) | el cambio de tarjeta | |
| pace | el ritmo | |
| package (packs.list.package) | Paquete de descarga | per glossary package |
| part (find by parts) | el componente | By parts = Por componentes |
| partner (conversation) | el compañero (de conversación) | per glossary |
| pitch accent | el acento tonal | packs.type.pitch |
| pitch accent / pitch | el acento tonal / el tono | "Show pitch" = Mostrar tono |
| point at (hover a word) | señalar | |
| range (forecast 7/30/90 days) | el periodo | |
| rating / rate (shared decks) | la valoración / valorar | Best rated = Mejor valorados |
| read aloud | leer en voz alta / la lectura en voz alta | |
| reading ruler | la regla de lectura | |
| ready-made decks | los mazos listos para usar | |
| recall (retention stat) | la retención | stats.summary.recall |
| replay (dictation) | la repetición | |
| report (content error: AI example, picture) | Informar de un error / Informar sobre la imagen; noun el aviso | not «Denunciar» (moderation) |
| reset (card schedule) | restablecer / el restablecimiento | |
| revoke (token) | revocar / la revocación | |
| ruby (furigana) | el ruby | |
| saved sets (FSRS parameters) | los conjuntos guardados | |
| scheduling (settings) | la programación | study.sched.title; Settings → Scheduling = «Ajustes → Programación» (assumed) |
| script (simplified/traditional) | la escritura | Simplificado / Tradicional |
| sentence roles | sujeto, predicado, objeto, complemento, circunstancial (adverbial), modificador, auxiliar, conector, partícula, tema (topic), otro | |
| session task names (Recognise, Recall, Fill the gap, Write…) | imperative: Reconoce, Recuerda, Completa el hueco, Escribe, Lee la oración | matches glossary "Ordena la oración"; Listen/Say it = Escucha/Habla, Listen and type = Dictado (card-type names, per note) |
| shadowing | Shadowing | kept as the established term |
| shared goal (friends) | la meta compartida | |
| shortcut (keyboard) | el atajo | |
| six categories (六書) | Pictograma, Ideograma, Compuesto ideográfico, Compuesto fonosemántico, Préstamo fonético, Derivado cognado | |
| sound wave | la onda sonora / la onda | |
| speech front end (misaki) | el preprocesador | sources.speech.* |
| speech pack | el paquete de voz | |
| stability (FSRS) | la estabilidad | |
| starter deck (flashcards.starter.*) | el mazo inicial | distinct from Starter mode = modo Inicial |
| stroke data / stroke pack | datos de trazos / paquete de trazos | |
| students / teachers (group) | estudiantes, el alumnado / el profesorado | |
| study setup | la configuración de estudio | |
| subtitle / subtitle line | el subtítulo / la línea | |
| switcher (workspace) | el selector | |
| take / recording (learner's) | la grabación | "You" row label = Tú |
| target (study plan) | el objetivo | as glossary exam target |
| text recognition (server OCR) | el reconocimiento de texto | |
| theme pack / colour theme | el paquete de temas / el tema de color | |
| tone contour | el contorno del tono | |
| tone pad | el recuadro | tone drill |
| translation drill / model translations | Traducción / traducciones modelo | |
| trigger key (add-on) | la tecla de activación | |
| upstream (datasets, files) | original(es) | |
| upvote / upvotes | Votar / el voto | notes.shared.* |
| upvotes | los votos | |
| user {id} (credit) | persona {id} | gender-neutral |
| video | video | without accent, as earlier drafts |
| warn / warning (moderation) | advertir / la advertencia | |
| weak / weakest characters | caracteres débiles / más débiles | |
| what-if (reviews settle) | se estabilizan en torno a | |
| writing direction | la dirección de escritura | |

## Rules from the first review (chunks 01–08)

- Settings paths: one pair of quotes with arrows, «Ajustes → Cuenta»; the admin screen is «Ajustes → Admin del
  servidor → Correo electrónico». Where the English writes "Settings, Account" with a comma, «Ajustes», «Cuenta».
- Admin roles: «Admin» / «Admin del servidor» / «Admin del grupo» as labels; in running text «quienes administran el
  grupo», «la administración». Never «Administrador».
- "Not quite" (label) = «Casi»; "Not quite." (feedback) = «No exactamente.» "Say it" = «Dilo».
- `one` branches: drop the `#` where «1» reads badly («Su tarjeta», «El paquete incluido está instalado»).
- No gender on an argument that names a thing or person of unknown gender: «Tu cuenta de {provider} …»,
  «Guardado: {page}.», «Elementos añadidos: {count}».
- People as objects: «Se añadió a {name} a {group}» / «Se quitó a {name} de {group}».
- Literal four-digit numbers without a separator: 2000. video = video everywhere (also the reader).
- Branding = la imagen del servidor. Web push = las notificaciones push web. Fonts = fuentes tipográficas.
- Deck author: «{name} (creó el mazo)»; never «la autoría». Friends: «Ahora {name} está entre tus amistades»,
  «Te envió una solicitud de amistad».
- Pass mark: «se aprueba con {percent} %» (states the requirement). Passphrase hints use «frase», not «oración».
- A quoted label is the full control text. A select's empty option takes the infinitive («Elegir…»).
- Offline in the server restore steps = «con el servidor detenido»; offline photo reading = «el OCR local».
