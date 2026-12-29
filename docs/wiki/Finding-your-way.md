# Finding your way

Every signed-in page sits in the same frame. On a screen 720 px wide or more it is a raised page under a top bar; below 720 px (a phone) it is a top bar with the places in a bar at the bottom or in a side menu. There is no footer.

## The five places

qinqin is organised in five places, the same on the desktop and on a phone:

1. **Study**: **Study all** (the study setup for every due card) and your study tools as tiles — **Decks**, **Practice**, **Grammar**, **Scripts**, **Courses** and **Journal**, the ones you have switched on (Scripts only in a workspace whose language has a writing system to practise, Practice only once a drill applies to its language) — and the **Mistake notebook**. Study shows while at least one of them is on. On any of their pages, Study is marked as the current place.
2. **Read**: the Reader's library and your books (unless you switched the Reader off).
3. **Dictionary**: search and entries, with the [lookup history](Searching-and-entries#lookup-history).
4. **Progress**: Stats and the study plan (unless you switched Stats off).
5. **Community**: four tabs. **Activity** shows the challenge that ends first, **Lately** (what people in your groups shared) and links to **Challenges**, **Assigned to me**, the **Shared journal** and **Announcements**; **Groups** lists your groups; **Friends** shows when your groups allow it ([Friends](Friends)); **Shared** holds shared decks, mnemonics, books and the shared journal. The tab is in the address (`/community?tab=friends`), and `/groups` and `/friends` open the place on their tab.

Until your settings have loaded, a feature you switched off (Stats included) never flashes in.

## The top bar

- **The logo**, on the left, is the link to the home page (its tooltip says "Home"). There is no separate Home icon or button.
- **On a screen 720 px or wider**, the places sit in the middle as icons. Hover or focus one to see its name; the current one is in the accent colour on a soft pill.
- **On the right**: **the bell** (your notifications; a small accent dot while something is new — for now the announcements you have not dismissed), the **flag** of the current workspace and **your avatar** (the account menu).

The top bar shows no page name: the page's own heading names the page.

While a task runs (a study session, a course lesson, a Practice round or a practice exam) neither the top bar nor the phone's bottom bar shows: the task has the whole window, with its own **×**, its progress and its main button. Leaving it with **×** brings the bars back.

## On a phone (under 720 px)

A phone shows the places either in a **bottom bar** (the default) or in a **side menu**; you choose under **Bottom bar** while you [edit the home page](#editing-the-home-page).

The **bottom bar** shows Study, Read, Dictionary, Progress and Community, each an icon with its name; the current one is in the accent colour on a soft pill. Under **Bottom bar** in the home page's edit mode you can pin other items, such as Decks or Home, before them: when more than five items would show, the bar shows four and **More**, which lists the rest and **Edit the bar**. If you had kept the old default bar (Home, Decks, Reader, Search), you now get the five places; a bar you arranged yourself stays as it was. Each place opens with its name as the page title (Study, Read, Dictionary, Progress, Community) and keeps its other pages in a list of rows (Dictionary's **More ways to search**, Community's list under Activity, the Progress overview's **Your week**, **Milestones** and **Your year in review**).

With the **side menu**, the top bar starts with the **menu button**. It opens a drawer:

- at the top, your workspaces as a row of flags in your order (tap one to switch) and **+** (**Add a language**, which opens Settings → Workspaces); the current workspace is named under the row,
- **Home** and the five places, then **Notifications**,
- at the bottom, you: your picture, your name and a **Settings** link.

The drawer closes when you follow a link or switch workspace, with Escape, by tapping outside it, by swiping it toward the edge, or when the window grows to the desktop width. While it is open, keyboard focus stays inside it (it starts on the current workspace's flag) and returns to the menu button afterwards.

## The workspace flag

On a phone the flag opens the **workspace sheet**: your workspaces in your order, each with its flag and name ("Current" on the one you are in), **Add a language** and, at the bottom, **Manage workspaces** (Settings → Workspaces). On the desktop it opens the same list as a menu, with a check on the current one. A single workspace without a name shows only its flag. See [Workspaces and languages](Workspaces-and-languages).

You choose the order in Settings → Workspaces: drag a workspace by its grip, or use its up and down arrow buttons. The order belongs to your account, so every device shows it; a new workspace goes last.

## The account menu

The avatar opens it. It names you and offers:

- **Your profile**, the page others see when they open your name,
- **Settings** ([Settings tour](Settings-tour)); administrators reach the admin pages from Settings → Server admin,
- **Theme** with the current theme's name, a quick switch between the themes of the light or dark mode you see now, with **Appearance settings…** at the end ([Appearance and themes](Appearance-and-themes)),
- **Keyboard shortcuts**, on a device with a keyboard (or once you have pressed a key): the list of shortcuts; **?** opens it too,
- **Sources**: credits and licences of all data and software in use,
- the server's **terms of use**, **privacy policy** and **imprint**, where the administrator has written them,
- in the Android app, **Change server**, which goes back to the app's first screen ([Android](Android)),
- **Sign out** (if reviews made offline have not been sent yet, qinqin asks first, see [Install and offline](Install-and-offline#several-people-on-one-device)).

Settings, Sources and the account pages are reached from here; they belong to no place.

## Offline

When the device is offline, or the server cannot be reached, a note at the top of the page says so and how many reviews wait on the device to be sent; once they are sent it says "Everything saved offline is sent." for a moment. See [Install and offline](Install-and-offline).

## The home page

The home page opens with your streak and the last four weeks as rings, the date with today's goal ("0 of 20 minutes of study today"; without a goal, the minutes you studied), **Study all** with the quick icons, your level and what you are studying. Under it comes one prompt line at a time: new [milestones](Milestones) first, then the level check offer, each with its link and **×**. Then your widgets, and at the end **Edit home page** ([below](#editing-the-home-page)). If none of your widgets fits the current workspace, the page says so and offers the edit mode.

Coming back to the home page shows what it showed last straight away, and the widgets refresh quietly behind it: there is no loading line on a return visit. After a reload, or in the Android app, the widget layout you chose shows at once too (it is kept on the device for your account and removed when you sign out). When a refresh fails, for example while you are offline, the page keeps what it shows and says "Could not refresh your study data. Showing what was loaded last." The decks page and the Reader's library work the same way.

## Editing the home page

**Edit home page**, at the end of the home page, switches it into edit mode where it is; **Done** leaves it. There is no Save button: every change is saved to your account as you make it, so every device and workspace gets it, and a removed widget comes with a short **Undo**. While you edit, the streak, the level and the offers at the top step aside.

- **On a wide screen** each widget keeps its content under a bar with a drag handle, the up and down arrows and **×** (remove). Drag a widget by its handle to another place in the grid. A panel beside the grid has two tabs: **Widgets** lists the widgets that are not on the home page, each with a line about it; drag one into the grid where it should go, or **Add** puts it at the end. **Bottom bar** holds the phone's navigation (below).
- **On a phone** each widget becomes a compact card with its name, a line about it, the buttons and the handle; press and hold a card (or drag the handle) to move it, or use the up and down arrows. **Add widget** opens a sheet of the widgets that are not shown; tap one to add it at the end. The **Bottom bar** section follows: **On a phone** (bottom bar or side menu), the bar's places with **In the bar** switches and their order, a preview of the bar and **Reset to default**.

Everything works without dragging: remove, the arrows and Add are buttons, focus stays on the button you used (or moves to the next widget after a removal, and to a widget you just added), and a screen reader hears each change. Nothing animates when your device asks for reduced motion. **Reset to default**, under the widgets, asks first and then restores the default layout (continue course, the study plan, then this week; **Continue course** shows only for a language with a [course](Courses), the study plan only with a target). The activity heatmap, the flashcards summary and the daily goal ring are not in it, because the top of the page already shows the streak, the four weeks and today's goal; add them with **Add widget** if you want them. A layout you arranged yourself is not changed.

The edit mode shows the widgets that can appear in the current workspace. One that does not fit its language keeps its place in your layout for the workspaces where it does; one whose feature is switched off returns when you switch the feature on again (the list of hidden widgets says so). On the **Activity** widget's card you choose its **Heatmap layout**: Garden grid (52 weeks), Month calendar or This week ([Stats and the heatmap](Stats-and-heatmap)); Stats keeps the garden grid.

The address `/?edit` opens the home page in edit mode and `/?edit=bar` at the bottom bar; **Edit the bar** in the bottom bar's **More** goes there too. The old Settings addresses (`/settings?tab=layout`, `/settings?tab=home`) lead to the same place: Settings → Home and navigation is gone, and your layout and bar stay as they were.

## Pages you can open without signing in

The **Sources** page (`/sources`) is open to everyone, so the licence and attribution credits can always be read. Signed out it shows a small bar with the logo and **Sign in**; signed in it has the usual frame. `/login` and `/register` are for signed-out visitors only; every other page asks you to sign in.

A session that must do one thing first (choose a new password an administrator asked for, or set up a required two-step sign-in) sees only that page; its account menu has Sources and Sign out only.

## Switched-off features

A page of a feature you switched off (Decks, Reader, Stats …) says it is switched off and that nothing was deleted, with **Turn it on in Settings** (Settings → Parts of the app). With Stats off, that is every page under `/stats`, and the links into Stats from elsewhere (the **This week** widget's **See the week**, the milestone card's **See all milestones**, the Reader's **What is the score?**, the mastery-map link in Advanced study settings) are gone.

## Keyboard and screen readers

- The first Tab stop on every page is **Skip to content**, which moves focus to the page itself.
- The logo is named "qinqin, home". Every icon-only control (places, bell, flag, avatar, menu button) has a name and a tooltip, and the current place is marked for screen readers. The bell's name says how many notifications are new ("Notifications, 2 new").
- The up and down arrow buttons in Settings → Workspaces keep focus on the button you used and say the workspace's new place.
- Menus open with Enter or Space and are moved through with the arrow keys; Escape closes them.
- Every page has its own title in the browser tab ("Characters · Stats · qinqin").

## Old addresses

Links from older versions keep working: `/p/flashcards` opens the Decks page, `/p/reader` the Reader, `/p/journal` the Journal, `/p/grammar` Grammar, `/study/map` opens Progress → Characters, and `/study` opened directly (a bookmark, a reminder) opens the study modal over the Study place. Any other `/p/…` address is gone.
