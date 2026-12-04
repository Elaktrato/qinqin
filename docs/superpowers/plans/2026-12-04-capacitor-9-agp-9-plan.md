# Android toolchain upgrade plan: Capacitor 9, Android Gradle Plugin 9, Gradle 9 (2026-12-04)

**When:** after v0.11.0 is released, as a Maintenance item. Not during the redesign: it changes the Android shell
under every screen PR, and the redesign's Android checks should run against one known toolchain.

**Why:** Dependabot's Gradle 9 PR (#384) fails because Android Gradle Plugin (AGP) 8.13.0 uses a Gradle internal
API removed in Gradle 9.6. Gradle 9 needs AGP 9, and AGP 9 is what Capacitor 9 moves to. Capacitor 9 was released
on 2026-11-30, so the clean path is to upgrade Capacitor, AGP and Gradle together, not Gradle alone.

## Where we start (develop, 2026-12-04)

| Piece | Version | Where |
|---|---|---|
| `@capacitor/core`, `@capacitor/android`, `@capacitor/cli` | 8.6.2 | `apps/android/package.json` |
| `@capacitor/app` | 8.1.2 | `apps/android/package.json` |
| Android Gradle Plugin | 8.13.0 | `apps/android/android/build.gradle` |
| Gradle wrapper | 8.14.3 | `apps/android/android/gradle/wrapper/gradle-wrapper.properties` |
| compileSdk / targetSdk / minSdk | 36 / 36 / 24 | `apps/android/android/variables.gradle` |
| Java | 21 | `app/capacitor.build.gradle`, `.github/workflows/android-emulator.yml` |
| Our native code | 18 Java files (`FilesPlugin`, `NotificationsPlugin`, `ReminderReceiver`, `BootReceiver`, …) | `apps/android/android/app/src/main/java/` |
| Cordova module | included, no Cordova plugins used | `settings.gradle`, `app/build.gradle` |
| Gradle dependency locks | in use | `.github/gradle/dependency-locks.init.gradle` |

## What is known about Capacitor 9 (to verify against the official guide)

These come from search results on 2026-12-04; the official page could not be fetched from the planning session.
**The executing agent reads <https://capacitorjs.com/docs/updating/9-0> first and follows it where it differs.**

- Capacitor 9 moves Android to AGP 9.x (reported as 9.4.1 in the official guide; an older third-party article said
  9.2.1) and a Gradle 9.x wrapper (reported 9.5.1), targets Android 17 (API 37), and needs a recent Android Studio
  (reported 2026.1.4+). A third-party article lists Node 24+; the project uses Node 26, so that is met.
- The Cordova runtime moved out of `capacitor-android` into a separate `capacitor-cordova-android` module. If no
  Cordova plugin is installed, the old Cordova lines in `settings.gradle` and `app/build.gradle` break the build and
  must be removed. qinqin uses no Cordova plugins.
- AGP 9 has built-in Kotlin; plugins that apply the old Kotlin Gradle plugin fail to build. qinqin's own code is Java;
  check `@capacitor/app` 9.x.
- Capacitor 9 keeps working with plugins built for 8 unless they use removed APIs; our two in-app plugins
  (`FilesPlugin`, `NotificationsPlugin`) must be checked against the plugin breaking-changes page
  (<https://capacitorjs.com/docs/updating/plugins/9-0>).
- There is a `cap migrate` command that applies most of the project changes.

Sources: [Capacitor: Updating to 9.0](https://capacitorjs.com/docs/updating/9-0),
[Capacitor: plugin breaking changes in 9.0](https://capacitorjs.com/docs/next/updating/plugins/9-0),
[Capawesome: November 2026 update](https://capawesome.io/blog/2026-november-update/),
[Capawesome: fixing plugin build errors with AGP 9](https://capawesome.io/blog/how-to-fix-capacitor-plugin-build-errors-with-agp-9/),
[Capgo: preparing for Capacitor 9](https://capgo.app/blog/preparing-for-capacitor-9/).

## Steps

One branch (`chore/capacitor-9`) from develop, one PR, merge commit. Each step ends with the Android checks
(`npm run check`, `npm test`, `./gradlew testDebugUnitTest assembleDebug` in `apps/android`) green before the next.

1. **Read and record.** Read the official 9.0 app and plugin guides. Write the exact target versions (Capacitor,
   `@capacitor/app`, AGP, Gradle wrapper, Kotlin if any, compileSdk/targetSdk, AndroidX versions in
   `variables.gradle`, JDK, Android Studio) into the PR description. Where the guide and this plan differ, the guide
   wins; note the difference.
2. **Capacitor packages.** Bump `@capacitor/core`, `@capacitor/android`, `@capacitor/cli` to 9.x and
   `@capacitor/app` to its 9.x, exact versions as the repo pins them, on Node 26. Regenerate
   `apps/android/package-lock.json`. If `apps/web` also depends on any `@capacitor/*` package, bump it in the same PR.
3. **Migrate.** Run `npx cap migrate` in `apps/android`, then review every change it made by hand. Apply whatever the
   guide lists that `migrate` did not: AGP in `android/build.gradle`, the Gradle wrapper
   (`./gradlew wrapper --gradle-version <v>`, keeping the `-all` distribution and adding `distributionSha256Sum`),
   `variables.gradle`, `gradle.properties` flags.
4. **Cordova module.** Remove the `capacitor-cordova-android-plugins` include from `settings.gradle` and its
   `implementation project(...)` and `libs` dir from `app/build.gradle`, as the guide says for apps without Cordova
   plugins. Confirm `npx cap sync android` does not put them back.
5. **SDK levels.** compileSdk and targetSdk to what Capacitor 9 sets (reported 37). Read the Android 17 behaviour
   changes for apps targeting it, and check our native code against them: exact alarms and reminders
   (`ReminderReceiver`, `ReminderSpec`), `BootReceiver`, notification permission and taps
   (`NotificationsPlugin`, `NotificationTapActivity`), share intents (`IncomingText`, `IncomingStore`), file access
   (`FilesPlugin`), edge-to-edge and insets (the redesign's frame). minSdk stays 24 unless Capacitor 9 raises it;
   if it does, say so in the release notes.
6. **Our plugins.** Check `FilesPlugin` and `NotificationsPlugin` against the plugin breaking-changes page; fix
   removed or renamed APIs. Keep the Java unit tests passing; add one where a behaviour changed.
7. **Dependency locks and scans.** Refresh the Gradle dependency locks the way
   `.github/gradle/dependency-locks.init.gradle` documents. Check `.github/vulnerability-exceptions.json` (scope
   gradle) still applies; drop entries the upgrade fixed.
8. **CI.** Update JDK, Android SDK platform and build-tools versions in `.github/workflows/android-emulator.yml` (and
   any other workflow that builds the APK) to what the guide requires. Bump the emulator `api-level` only if needed;
   keep one run on an older API level if the matrix allows it, since minSdk is 24.
9. **Tests.** Run the full Android set: `npm run check`, `npm test`, `./gradlew testDebugUnitTest assembleDebug`, and
   the emulator workflow (`workflow_dispatch`) on the branch, plus the web checks if step 2 touched `apps/web`. Never
   skip or disable a test.
10. **On a real phone (the owner).** Install the debug APK and run this check (the agent also adds it to
    `docs/wiki/Android.md` as a "Checking a new build" list, so later upgrades reuse it): first-run server entry, sign-in, a study session, a reminder firing at its time and after a reboot, a notification
    tap, sharing text into the app, saving and opening a file, the back gesture, light and dark. The PR is merged only
    after this.
11. **Close the loop.** Close #384 as superseded by this PR; if Dependabot opens a Gradle PR again for versions this
    PR already has, close it too. Update `docs/wiki/Android.md` (versions, Android Studio requirement, build steps)
    and add a line to `docs/releases/NEXT.md`.

## What needs the owner's machine

- The release APK is built and signed on the owner's machine (`apps/android/scripts/release-local.sh`); after the merge, build one
  release with the new toolchain and install it over the current release to check the upgrade path keeps data and
  sign-in.
- Android Studio at the version the guide requires, for that build.
- Step 10, on a real phone.

Everything else (steps 1–9 and 11) an agent can do in a cloud session, provided `capacitorjs.com`, Google's Maven
repository and the Gradle distribution host are reachable from it.

## Done when

- #384's goal is met: Gradle 9.x, AGP 9.x, Capacitor 9.x on develop, all Android checks and the emulator workflow
  green.
- The owner's phone check passed and a signed release built with the new toolchain upgrades cleanly over the old one.
- `docs/wiki/Android.md` and the release notes are current.
