// The natural voice (plan 2026-12-09-kokoro-speech-pack.md, task F3), on a 360 px phone, against a server with the
// fake speech engine and the fake Japanese speech pack (support/speech.ts; no model, every clip a 0.5 s sine).
// Server admin → Natural voice shows the engine it found, the Japanese voice installed and the switch on, and Packs lists
// it as installed under Available to install. In Settings → Sound and speaking the learner picks Male and plays a
// sample in it. A speaking card plays the model in the natural voice (one POST /api/speech, the clip fetched and
// played to its end), and Say it draws that clip as the model's wave, "Model · natural voice", without asking
// again. Offline the device voice speaks and Settings says why; switched off by the administrator, the learner's
// next load has the device voice only.

import AxeBuilder from "@axe-core/playwright";
import type { Page } from "@playwright/test";
import { sessionState, signInPage } from "../support/api";
import { ADMIN } from "../support/build";
import {
  expect,
  seedRandom,
  test as base,
  type Learner,
} from "../support/fixtures";
import { PHONE, expectNoSidewaysScroll } from "../support/layout";
import { msg } from "../support/messages";
import type { RunningServer } from "../support/server";
import {
  FAKE_CLIP_SECONDS,
  FAKE_SPEECH_ATTRIBUTION,
  FAKE_SPEECH_LICENCE,
  fakeRecorder,
  played,
  startSpeechServer,
  watchAudio,
  watchSpeech,
} from "../support/speech";
import { addCards } from "../support/study";
import { fakeVoice, spoken } from "../support/voice";

const test = base.extend<object, { server: RunningServer }>({
  server: [
    async ({}, use, workerInfo) => {
      const server = await startSpeechServer(
        workerInfo,
        `speech-w${workerInfo.workerIndex}`,
      );
      await use(server);
      await server.stop();
    },
    { scope: "worker", timeout: 60_000 },
  ],
});

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

/** The WCAG levels axe checks (as axe.spec.ts). */
const TAGS = [
  "wcag2a",
  "wcag2aa",
  "wcag21a",
  "wcag21aa",
  "wcag22a",
  "wcag22aa",
];

async function expectNoAxeViolations(page: Page, where: string): Promise<void> {
  await page.waitForLoadState("networkidle");
  await expect(page.locator('.skeleton[aria-busy="true"]')).toHaveCount(0);
  // As axe.spec.ts (its Ruling 5): bars fixed or sticky over the page sit in the flow for the check.
  await page.evaluate(() => {
    for (const el of document.querySelectorAll<HTMLElement>("body *")) {
      if (el.closest('dialog, [role="dialog"]')) continue;
      if (["fixed", "sticky"].includes(getComputedStyle(el).position))
        el.style.position = "static";
    }
  });
  const result = await new AxeBuilder({ page }).withTags(TAGS).analyze();
  const serious = result.violations
    .filter((v) => v.impact === "serious" || v.impact === "critical")
    .map(
      (v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(" | ")}`,
    );
  expect(serious, `serious or critical axe violations on ${where}`).toEqual([]);
}

const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

/** Every page of the context opens in the Japanese workspace. */
async function japanese(page: Page, learner: Learner): Promise<void> {
  await page.addInitScript(
    (id) => localStorage.setItem("qinqin.workspace", String(id)),
    learner.workspaces.ja,
  );
}

/** The naturalVoice setting the server holds for the Japanese workspace. */
async function naturalVoiceSetting(learner: Learner): Promise<unknown> {
  const list =
    await learner.api.get<
      { id: number; settings: Record<string, unknown> | null }[]
    >("/api/workspaces");
  return list.find((w) => w.id === learner.workspaces.ja)?.settings
    ?.naturalVoice;
}

/** A speaking card of 水 (みず), new, with Speaking switched on, and the session started on it. */
async function startSpeakingCard(
  page: Page,
  learner: Learner,
): Promise<ReturnType<Page["getByRole"]>> {
  await addCards(
    learner,
    "ja",
    [
      { kind: "vocab", written: "水", reviewedDaysAgo: 3 },
      { kind: "speaking", written: "水" },
    ],
    ["speaking"],
  );
  await seedRandom(page, 1136);
  await page.goto("/study");
  const modal = page.getByRole("dialog", { name: "Study" });
  await expect(modal.getByRole("switch", { name: /^Speaking/ })).toBeChecked();
  await modal.getByRole("button", { name: /^Start · / }).click();
  await expect(page).toHaveURL(/\/study\/session$/);
  const card = page.getByRole("article", { name: /^Say it card/ });
  await expect(card.getByText("水", { exact: true })).toBeVisible();
  return card;
}

test("Server admin → Natural voice shows the engine and the Japanese voice; Packs lists it as installed", async ({
  page,
  admin,
}) => {
  await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
  await page.goto("/settings?tab=admin&section=speech");
  await expect(
    page.getByRole("heading", {
      level: 1,
      name: msg("admin.home.tile.speech"),
    }),
  ).toBeVisible();
  await expect(
    page
      .getByRole("region", { name: msg("admin.speech.title") })
      .getByRole("heading", { level: 2, name: msg("admin.speech.title") }),
  ).toBeVisible();
  await expect(
    page.getByText(
      msg("admin.speech.engineFound", {
        protocol: 1,
        ort: "1.30.0",
        jpreprocess: "0.17.0",
      }),
    ),
  ).toBeVisible();
  await expect(
    page.getByRole("switch", {
      name: new RegExp(`^${escape(msg("admin.speech.offer"))}`),
    }),
  ).toHaveAttribute("aria-checked", "true");
  const languages = page.getByRole("list", {
    name: msg("admin.speech.languages"),
  });
  await expect(languages.getByRole("listitem")).toHaveCount(2);
  await expect(languages).toContainText(
    `${msg("admin.speech.lang.installed")} · ${msg("admin.speech.lang.engine")}`,
  );
  await expect(languages).toContainText(
    `${msg("admin.speech.lang.notInstalled")} · ${msg("admin.speech.lang.engine")}`,
  );
  await expectNoSidewaysScroll(
    page,
    "Server admin → Natural voice with the engine",
  );
  await expectNoAxeViolations(
    page,
    "Server admin → Natural voice with the engine",
  );

  // Listed, never fetched here: a fetch would leave this machine.
  await page.goto("/settings?tab=admin&section=packs");
  const available = page.getByRole("region", {
    name: msg("packs.available.title"),
  });
  await expect(
    available.getByText("Kokoro Japanese voice", { exact: true }),
  ).toBeVisible();
  await expect(
    available.getByText(msg("packs.available.isInstalled"), { exact: true }),
  ).toHaveCount(1);
  await expect(
    available.getByRole("button", {
      name: msg("packs.available.installNamed", {
        name: "Kokoro Chinese voice",
      }),
    }),
  ).toBeEnabled();
  await expect(
    available.getByRole("button", {
      name: msg("packs.available.installNamed", {
        name: "Kokoro Japanese voice",
      }),
    }),
  ).toHaveCount(0);
  await expectNoSidewaysScroll(
    page,
    "Server admin → Packs with Available to install",
  );
});

test("Settings → Sound and speaking: the learner picks Male and plays a sample in the natural voice", async ({
  page,
  learner,
}) => {
  await japanese(page, learner);
  await watchAudio(page);
  const traffic = watchSpeech(page);
  await page.goto("/settings?tab=sound");
  const section = page.getByRole("region", {
    name: msg("settings.audio.natural.title"),
  });
  const voices = section.getByRole("radiogroup", {
    name: msg("settings.audio.natural.title"),
  });
  await expect(
    voices.getByRole("radio", {
      name: msg("settings.audio.natural.female"),
      exact: true,
    }),
  ).toBeChecked();
  await expect(
    section.getByText(msg("settings.audio.natural.needsServer")),
  ).toBeVisible();
  await expect(
    section.getByText(
      msg("settings.audio.natural.credit", {
        attribution: FAKE_SPEECH_ATTRIBUTION,
        licence: FAKE_SPEECH_LICENCE,
      }),
    ),
  ).toBeVisible();
  await expect(
    section.getByRole("link", { name: msg("settings.audio.natural.sources") }),
  ).toHaveAttribute("href", "/sources#sources-speech");
  // Nothing is spoken on its own: opening Settings asks the status only.
  expect(traffic.posts).toEqual([]);

  await voices
    .getByRole("radio", {
      name: msg("settings.audio.natural.male"),
      exact: true,
    })
    .click();
  await expect(
    voices.getByRole("radio", {
      name: msg("settings.audio.natural.male"),
      exact: true,
    }),
  ).toBeChecked();
  await expect.poll(() => naturalVoiceSetting(learner)).toBe("male");

  await section
    .getByRole("button", { name: msg("settings.audio.natural.sample") })
    .click();
  await expect.poll(() => traffic.clips.length).toBe(1);
  expect(traffic.posts).toHaveLength(1);
  expect(traffic.posts[0]).toMatchObject({ lang: "ja", voice: "male" });
  await expect
    .poll(async () => (await played(page)).filter((p) => p.ended).length)
    .toBe(1);
  expect((await played(page))[0].src).toMatch(/^blob:/);
  await expect(
    section.getByText(msg("settings.audio.natural.sampleFailed")),
  ).toHaveCount(0);
  await expectNoSidewaysScroll(
    page,
    "Settings → Sound and speaking with the natural voice",
  );
  await expectNoAxeViolations(
    page,
    "Settings → Sound and speaking with the natural voice",
  );
});

test("a speaking card plays the model in the natural voice, and Say it draws its wave from the same clip", async ({
  page,
  learner,
}) => {
  await fakeVoice(page, false);
  await fakeRecorder(page);
  await watchAudio(page);
  await japanese(page, learner);
  const traffic = watchSpeech(page);
  const card = await startSpeakingCard(page, learner);

  // No device voice: the natural voice is the model.
  const playModel = card.getByRole("button", {
    name: msg("study.speaking.playModel"),
  });
  await expect(playModel).toBeEnabled();
  await expect(card.getByText(msg("study.speaking.noModel"))).toHaveCount(0);
  expect(traffic.posts).toEqual([]);
  await playModel.click();
  await expect
    .poll(async () => (await played(page)).filter((p) => p.ended).length)
    .toBe(1);
  expect((await played(page))[0].src).toMatch(/^blob:/);
  expect(traffic.posts).toHaveLength(1);
  expect(traffic.posts[0]).toMatchObject({ lang: "ja", voice: "female" });
  // The text the card's voices say (the device voice says みず for it, speaking.spec.ts).
  expect(["水", "みず"]).toContain(traffic.posts[0].text);
  expect(traffic.clips).toHaveLength(1);

  await card
    .getByRole("button", { name: msg("study.speaking.record"), exact: true })
    .click();
  await card.getByRole("button", { name: msg("study.speaking.stop") }).click();
  await expect(
    card.getByRole("img", { name: msg("study.speaking.slide.modelWave") }),
  ).toBeVisible();
  await expect(
    card.getByRole("slider", { name: msg("study.speaking.slide.position") }),
  ).toBeVisible();
  const compare = card.getByTestId("slide-compare");
  await expect(
    compare.getByText(msg("study.speaking.slide.modelNatural"), {
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    compare.getByText(
      msg("study.speaking.slide.durationLong", {
        seconds: String(FAKE_CLIP_SECONDS),
      }),
    ),
  ).toHaveCount(1);
  await expect(card.getByTestId("speak-privacy-natural")).toHaveText(
    msg("study.speaking.privacy.natural"),
  );
  await expect(card.getByTestId("speak-wave-note")).toHaveCount(0);

  // Play the model of the wave plays the clip it shows: still the one request, the one clip.
  await compare.getByTestId("slide-play-model").click();
  await expect(compare.getByTestId("slide-play-model")).toHaveAttribute(
    "aria-pressed",
    "false",
  );
  expect(traffic.posts).toHaveLength(1);
  expect(traffic.clips).toHaveLength(1);
  expect(await spoken(page)).toEqual([]);
  await expectNoSidewaysScroll(
    page,
    "the speaking card with the natural voice as the model",
  );
});

test("offline, the device voice speaks the model and Settings says why", async ({
  page,
  context,
  learner,
}) => {
  await fakeVoice(page, true);
  await japanese(page, learner);
  const traffic = watchSpeech(page);

  await page.goto("/settings?tab=sound");
  const section = page.getByRole("region", {
    name: msg("settings.audio.natural.title"),
  });
  const sample = section.getByRole("button", {
    name: msg("settings.audio.natural.sample"),
  });
  await expect(sample).toBeEnabled();
  await context.setOffline(true);
  await expect(
    section.getByText(msg("settings.audio.natural.offlineNow")),
  ).toBeVisible();
  await expect(sample).toBeDisabled();
  await context.setOffline(false);
  await expect(
    section.getByText(msg("settings.audio.natural.offlineNow")),
  ).toHaveCount(0);

  const card = await startSpeakingCard(page, learner);
  await context.setOffline(true);
  const asked = traffic.posts.length;
  const fetched = traffic.clips.length;
  await card
    .getByRole("button", { name: msg("study.speaking.playModel") })
    .click();
  await expect
    .poll(async () => (await spoken(page)).map((s) => s.text))
    .toEqual(["みず"]);
  expect(traffic.posts).toHaveLength(asked);
  expect(traffic.clips).toHaveLength(fetched);
});

test("switched off by the administrator, the learner’s next load has the device voice only", async ({
  browser,
  page,
  server,
  admin,
  learner,
}) => {
  const adminContext = await browser.newContext({
    viewport: PHONE,
    isMobile: true,
    hasTouch: true,
    storageState: await sessionState(
      server.url,
      ADMIN.username,
      ADMIN.password,
    ),
  });
  try {
    const adminPage = await adminContext.newPage();
    await adminPage.goto("/settings?tab=admin&section=speech");
    const offer = adminPage.getByRole("switch", {
      name: new RegExp(`^${escape(msg("admin.speech.offer"))}`),
    });
    await expect(offer).toHaveAttribute("aria-checked", "true");
    await offer.click();
    await expect(
      adminPage
        .getByRole("status")
        .filter({ hasText: msg("admin.speech.switchedOff") }),
    ).toBeVisible();
    await expect(offer).toHaveAttribute("aria-checked", "false");
    expect(
      (await learner.api.get<{ enabled: boolean }>("/api/speech")).enabled,
    ).toBe(false);

    await fakeVoice(page, true);
    await japanese(page, learner);
    const traffic = watchSpeech(page);
    await page.goto("/settings?tab=sound");
    await expect(
      page.getByRole("radiogroup", {
        name: msg("settings.speaking.strict.label"),
      }),
    ).toBeVisible();
    await expect(
      page.getByRole("region", { name: msg("settings.audio.natural.title") }),
    ).toHaveCount(0);

    const card = await startSpeakingCard(page, learner);
    await card
      .getByRole("button", { name: msg("study.speaking.playModel") })
      .click();
    await expect
      .poll(async () => (await spoken(page)).map((s) => s.text))
      .toEqual(["みず"]);
    expect(traffic.posts).toEqual([]);
  } finally {
    await adminContext.close();
    // The worker's later tests find the voice offered again.
    await admin.call("PUT", "/api/admin/speech", { enabled: true });
  }
});
