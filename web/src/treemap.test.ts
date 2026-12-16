import { expect, test } from "vitest";
import { treemap } from "./treemap";

test("boxes fill the space in proportion to their sizes", () => {
  const sizes = [60, 30, 20, 5, 3, 1, 1];
  const boxes = treemap(sizes, { x: 10, y: 20, width: 300, height: 200 });
  boxes.forEach((box, i) => {
    expect(box.width * box.height).toBeCloseTo((sizes[i]! / 120) * 60_000, 6);
    expect(box.x).toBeGreaterThanOrEqual(10);
    expect(box.y).toBeGreaterThanOrEqual(20);
    expect(box.x + box.width).toBeLessThanOrEqual(310 + 1e-9);
    expect(box.y + box.height).toBeLessThanOrEqual(220 + 1e-9);
  });
});

test("boxes do not overlap, and are not thin slivers", () => {
  const boxes = treemap(Array.from({ length: 50 }, (_, i) => 1 / (i + 5)), { x: 0, y: 0, width: 400, height: 300 });
  boxes.forEach((a, i) => {
    expect(Math.max(a.width / a.height, a.height / a.width)).toBeLessThan(4);
    for (const b of boxes.slice(i + 1)) {
      const apart = a.x + a.width <= b.x + 1e-9 || b.x + b.width <= a.x + 1e-9
        || a.y + a.height <= b.y + 1e-9 || b.y + b.height <= a.y + 1e-9;
      expect(apart).toBe(true);
    }
  });
});

test("nothing to show", () => {
  expect(treemap([], { x: 0, y: 0, width: 10, height: 10 })).toEqual([]);
  expect(treemap([0, 0], { x: 0, y: 0, width: 10, height: 10 })).toHaveLength(2);
});
