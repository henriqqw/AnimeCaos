import { describe, expect, it } from "vitest";
import { baseVersion, compareVersions, releaseNotesURL, releases, releasesFor } from "./whatsNew";

describe("conteúdo das novidades", () => {
  it("compara versões pela base, sem o sufixo de ensaio", () => {
    expect(baseVersion("v3.2.0-rc1")).toBe("3.2.0");
    expect(compareVersions("3.10.0", "3.9.9")).toBeGreaterThan(0);
    expect(compareVersions("3.2.0-rc1", "3.2.0")).toBe(0);
    expect(compareVersions("3.1.1", "3.2.0")).toBeLessThan(0);
  });

  it("um ensaio usa a entrada da versão e leva às notas do próprio ensaio", () => {
    expect(releasesFor("3.1.1-rc1").current?.version).toBe("3.1.1");
    expect(releaseNotesURL("3.1.1-rc1")).toBe("https://github.com/henriqqw/AnimeCaos/releases/tag/v3.1.1-rc1");
  });

  // The dialog is meant to be read at a glance: three or four highlights of
  // one short sentence each.
  it("cada versão tem três ou quatro destaques de uma frase", () => {
    for (const release of releases) {
      expect(release.date, release.version).toMatch(/^\d{4}-\d{2}-\d{2}$/);
      expect(release.items.length, release.version).toBeGreaterThanOrEqual(3);
      expect(release.items.length, release.version).toBeLessThanOrEqual(4);
      for (const item of release.items) expect(item.text.length, item.title).toBeLessThanOrEqual(110);
    }
    expect(new Set(releases.map((release) => release.version)).size).toBe(releases.length);
  });
});
