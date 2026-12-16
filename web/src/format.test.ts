import { expect, test } from "vitest";
import { formatChange, formatDate, formatDollars, formatPercent, formatPoints, formatShortDollars } from "./format";

test("money", () => {
  expect(formatDollars(-254465.4)).toBe("−$254,465");
  expect(formatDollars(-0.2)).toBe("$0");
  expect(formatShortDollars(1_500_000)).toBe("$1.5M");
  expect(formatChange(1657700)).toBe("+$1,657,700");
  expect(formatChange(0)).toBe("$0");
});

test("prices and dates", () => {
  expect(formatPoints(12.3)).toBe("12.30");
  expect(formatDate("2025-08-22")).toBe("22 August 2025");
});

test("percentages", () => {
  expect(formatPercent(0.0123)).toBe("+1.23%");
  expect(formatPercent(-0.05)).toBe("\u22125.00%");
  expect(formatPercent(0.00001)).toBe("0.00%");
  expect(formatPercent(null)).toBe("\u2013");
});
