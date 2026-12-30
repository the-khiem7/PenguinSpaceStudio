// Pure helpers in src/model.ts, run with `bun test` (no browser, no backend).
import { describe, expect, test } from "bun:test";
import {
  cacheScanAnnouncement,
  cacheScanCounts,
  cachesOnThisPC,
  formatBytes,
  formatMeasurement,
  type CacheCandidate,
} from "../src/model";

const KB = 1024;
const MB = 1024 * KB;
const GB = 1024 * MB;

describe("formatBytes", () => {
  test("never says bytes: anything under 1 KB is 1 KB, zero is 0 KB", () => {
    expect(formatBytes(0)).toBe("0 KB");
    expect(formatBytes(1)).toBe("1 KB");
    expect(formatBytes(228)).toBe("1 KB");
    expect(formatBytes(1023)).toBe("1 KB");
    expect(formatBytes(1024)).toBe("1 KB");
  });

  test("KB, MB, GB and TB with at most three significant digits", () => {
    expect(formatBytes(1536)).toBe("1.5 KB");
    expect(formatBytes(MB)).toBe("1 MB");
    expect(formatBytes(9.1 * MB)).toBe("9.1 MB");
    expect(formatBytes(430 * MB)).toBe("430 MB");
    expect(formatBytes(1.71 * GB)).toBe("1.71 GB");
    expect(formatBytes(35.7 * GB)).toBe("35.7 GB");
    expect(formatBytes(2 * 1024 * GB)).toBe("2 TB");
  });

  test("an unknown size is a dash, never 0", () => {
    expect(formatBytes(-1)).toBe("—");
    expect(formatBytes(Number.NaN)).toBe("—");
    expect(formatBytes(10, "unavailable")).toBe("—");
    expect(formatMeasurement(null)).toBe("—");
    expect(formatMeasurement({ bytes: 228, kind: "measured-logical" })).toBe("1 KB");
  });

  test("no size cell can contain the word bytes", () => {
    for (const value of [0, 1, 2, 100, 228, 512, 1000, 1023, 1024, 1025, 4095, 10 * KB, 999 * KB, MB - 1, MB]) {
      expect(formatBytes(value)).not.toContain("bytes");
    }
  });
});

function candidate(id: string, patch: Partial<CacheCandidate>): CacheCandidate {
  return {
    providerId: id,
    name: id,
    status: "available",
    message: "",
    locations: [],
    observed: { bytes: 100 * MB, kind: "measured-logical" },
    estimated: { bytes: 100 * MB, kind: "estimated-logical" },
    sizeOnly: false,
    selectable: true,
    inUse: { blocked: false, warning: false } as CacheCandidate["inUse"],
    ...patch,
  };
}

describe("cache counts", () => {
  const candidates: CacheCandidate[] = [
    candidate("a", {}),
    candidate("b", {}),
    candidate("in-use", { inUse: { blocked: true, warning: false } as CacheCandidate["inUse"] }),
    candidate("size-only", { sizeOnly: true, selectable: false }),
    candidate("unmeasured", { observed: { bytes: 0, kind: "unavailable" } }),
    candidate("missing", { status: "unavailable", selectable: false, observed: { bytes: 0, kind: "unavailable" } }),
    candidate("not-used", { status: "not-applicable", selectable: false, observed: { bytes: 5 * GB, kind: "measured-logical" } }),
  ];

  test("the header, the status and Home count the caches on this PC only", () => {
    expect(cacheScanCounts(candidates)).toEqual({ onThisPC: 5, selectable: 3, notOnThisPC: 2, bytes: 400 * MB });
  });

  test("the status names the same set as the header", () => {
    const counts = cacheScanCounts(candidates);
    expect(cacheScanAnnouncement(candidates)).toBe("Scan finished. 5 caches on this PC, 3 can be selected. Nothing is selected.");
    expect(cacheScanAnnouncement(candidates)).toContain(cachesOnThisPC(counts.onThisPC));
  });

  test("empty and single results", () => {
    expect(cacheScanCounts(null)).toEqual({ onThisPC: 0, selectable: 0, notOnThisPC: 0, bytes: 0 });
    expect(cachesOnThisPC(1)).toBe("1 cache on this PC");
    expect(cacheScanAnnouncement([])).toBe("Scan finished. 0 caches on this PC, 0 can be selected. Nothing is selected.");
  });
});
