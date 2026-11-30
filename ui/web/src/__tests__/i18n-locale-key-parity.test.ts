/**
 * Locale key parity ratchet.
 *
 * Every namespace in `locales/en` defines the keys the UI asks for. A locale
 * that lacks one of those keys silently falls back to English at runtime, so
 * the gap only shows up as an untranslated screen. This test pins the gaps that
 * exist today in `src/i18n/parity-baseline.json` and fails when a namespace
 * loses a key it used to have — the failure mode of a hand-merged locale file.
 *
 * Translate the reported keys, or deliberately record them with:
 *
 *   UPDATE_I18N_BASELINE=1 pnpm test -- i18n-locale-key-parity
 *
 * Keys a locale defines but English does not are ignored: they are dead
 * strings, not a runtime fallback.
 */
import { describe, it, expect } from "vitest";
import { existsSync, readFileSync, readdirSync, writeFileSync } from "fs";
import { resolve, dirname } from "path";
import { fileURLToPath } from "url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const LOCALES_DIR = resolve(__dirname, "../i18n/locales");
const BASELINE_PATH = resolve(__dirname, "../i18n/parity-baseline.json");
const REFERENCE_LOCALE = "en";
const LOCALES = ["en", "vi", "zh", "ko", "ru"];

/** Marker for a namespace file a locale does not ship at all. */
const WHOLE_NAMESPACE = "*";

type Json = { [key: string]: string | Json };

function readJson(absPath: string): Json {
  return JSON.parse(readFileSync(absPath, "utf-8")) as Json;
}

function collectLeafPaths(obj: Json, prefix = ""): string[] {
  const paths: string[] = [];
  for (const [key, value] of Object.entries(obj)) {
    const path = prefix ? `${prefix}.${key}` : key;
    if (typeof value === "string") {
      paths.push(path);
    } else if (value !== null && typeof value === "object") {
      paths.push(...collectLeafPaths(value, path));
    }
  }
  return paths;
}

function namespaces(locale: string): string[] {
  return readdirSync(resolve(LOCALES_DIR, locale))
    .filter((name) => name.endsWith(".json"))
    .sort();
}

/** Keys English defines in `namespace` that `locale` does not. */
function missingKeys(locale: string, namespace: string, reference: Set<string>): string[] {
  const absPath = resolve(LOCALES_DIR, locale, namespace);
  if (!existsSync(absPath)) {
    // A locale that ships no file for this namespace has no keys at all.
    return [WHOLE_NAMESPACE];
  }
  // A file that exists but does not parse is a broken translation, not a
  // missing namespace: let it throw so the run fails loudly.
  const present = new Set(collectLeafPaths(readJson(absPath)));
  return [...reference].filter((key) => !present.has(key)).sort();
}

function computeGaps(): Record<string, Record<string, string[]>> {
  const gaps: Record<string, Record<string, string[]>> = {};
  const references = namespaces(REFERENCE_LOCALE).map(
    (namespace): [string, Set<string>] => [
      namespace,
      new Set(collectLeafPaths(readJson(resolve(LOCALES_DIR, REFERENCE_LOCALE, namespace)))),
    ],
  );

  for (const locale of LOCALES) {
    if (locale === REFERENCE_LOCALE) continue;
    const perNamespace: Record<string, string[]> = {};
    for (const [namespace, reference] of references) {
      const missing = missingKeys(locale, namespace, reference);
      if (missing.length > 0) perNamespace[namespace] = missing;
    }
    if (Object.keys(perNamespace).length > 0) gaps[locale] = perNamespace;
  }
  return gaps;
}

function loadBaseline(): Record<string, Record<string, string[]>> {
  return JSON.parse(readFileSync(BASELINE_PATH, "utf-8")) as Record<string, Record<string, string[]>>;
}

function summarize(locale: string, namespace: string, keys: string[]): string {
  const listed = keys.slice(0, 8).join(", ");
  return `${locale}/${namespace}: ${listed}${keys.length > 8 ? `, ... (${keys.length} total)` : ""}`;
}

describe("i18n locale key parity", () => {
  const gaps = computeGaps();

  if (process.env.UPDATE_I18N_BASELINE === "1") {
    it("regenerates the baseline", () => {
      writeFileSync(BASELINE_PATH, `${JSON.stringify(gaps, null, 2)}\n`, "utf-8");
      expect(true).toBe(true);
    });
    return;
  }

  const baseline = loadBaseline();

  it("defines no key gap that the baseline does not record", () => {
    const regressions: string[] = [];
    for (const [locale, perNamespace] of Object.entries(gaps)) {
      for (const [namespace, missing] of Object.entries(perNamespace)) {
        const known = new Set(baseline[locale]?.[namespace] ?? []);
        const fresh = missing.filter((key) => !known.has(key));
        if (fresh.length > 0) {
          regressions.push(summarize(locale, namespace, fresh));
        }
      }
    }
    expect(
      regressions,
      "keys present in en but missing from a locale, with no baseline entry — translate them or regenerate the baseline with UPDATE_I18N_BASELINE=1",
    ).toEqual([]);
  });

  it("records no gap that is already translated", () => {
    const stale: string[] = [];
    for (const [locale, perNamespace] of Object.entries(baseline)) {
      for (const [namespace, known] of Object.entries(perNamespace)) {
        const missing = new Set(gaps[locale]?.[namespace] ?? []);
        const fixed = known.filter((key) => !missing.has(key));
        if (fixed.length > 0) {
          stale.push(summarize(locale, namespace, fixed));
        }
      }
    }
    expect(
      stale,
      "the baseline lists keys a locale now defines — drop them by regenerating it with UPDATE_I18N_BASELINE=1",
    ).toEqual([]);
  });
});
