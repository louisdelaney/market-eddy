import { expect, test } from "vitest";
import { axisTicks, linear, monthStarts } from "./scale";

test("axis ticks are round numbers that cover the range", () => {
  expect(axisTicks(-254_000, 1_800_000, 5)).toEqual([-500_000, 0, 500_000, 1_000_000, 1_500_000, 2_000_000]);
  expect(axisTicks(4363, 5210, 5)).toEqual([4200, 4400, 4600, 4800, 5000, 5200, 5400]);
  expect(axisTicks(5, 5, 4)).toEqual([5]);
});

test("linear maps both ends and the middle", () => {
  const y = linear([0, 10], [200, 0]);
  expect([y(0), y(5), y(10)]).toEqual([200, 100, 0]);
  expect(linear([3, 3], [0, 100])(3)).toBe(50);
});

test("month starts skip the first, partial month", () => {
  expect(monthStarts(["2025-01-30", "2025-01-31", "2025-02-03", "2025-02-04", "2025-03-03"])).toEqual([2, 4]);
});
