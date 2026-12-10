/**
 * Deliberate horizontal scrollers.
 *
 * The sweep fails on any element whose `scrollWidth` exceeds its `clientWidth`,
 * which is exactly what an intentionally scrollable table wrapper does. Only
 * containers that are *meant* to scroll sideways belong here — never a page
 * root, a card, or a toolbar. Every entry needs a reason so the next reader can
 * tell a design decision from a regression that was silenced.
 */
export interface KnownOverflow {
  /** CSS selector matched with `closest()` against the offending element. */
  selector: string;
  reason: string;
}

export const KNOWN_OVERFLOWS: KnownOverflow[] = [
  {
    selector: ".overflow-x-auto",
    reason:
      "Table and wide-content wrappers: the project convention is to scroll tables " +
      "horizontally inside a bounded container instead of letting them widen the page.",
  },
];

export const knownOverflowSelectors: string[] = KNOWN_OVERFLOWS.map((entry) => entry.selector);
