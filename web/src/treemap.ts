export interface Box {
  x: number;
  y: number;
  width: number;
  height: number;
}

/**
 * Splits a box into one box for each size, with areas in proportion and shapes as square as
 * possible. This is the "squarified" method of Bruls, Huizing and van Wijk. It works best
 * with the largest sizes first.
 */
export function treemap(sizes: number[], box: Box): Box[] {
  const total = sizes.reduce((sum, size) => sum + size, 0);
  const scale = total > 0 ? (box.width * box.height) / total : 0;
  const areas = sizes.map(size => size * scale);
  const boxes: Box[] = [];
  let { x, y, width, height } = box;

  for (let start = 0; start < areas.length; ) {
    // Fill a strip along the shorter side for as long as that makes its boxes squarer.
    const side = Math.min(width, height);
    let end = start + 1;
    let strip = areas[start]!;
    while (end < areas.length) {
      const longer = strip + areas[end]!;
      if (worstShape(areas, start, end + 1, longer, side) > worstShape(areas, start, end, strip, side)) break;
      strip = longer;
      end++;
    }

    const thickness = side > 0 ? strip / side : 0;
    let along = 0;
    for (; start < end; start++) {
      const length = thickness > 0 ? areas[start]! / thickness : 0;
      boxes.push(width >= height
        ? { x, y: y + along, width: thickness, height: length }
        : { x: x + along, y, width: length, height: thickness });
      along += length;
    }
    if (width >= height) {
      x += thickness;
      width -= thickness;
    } else {
      y += thickness;
      height -= thickness;
    }
  }
  return boxes;
}

/** How far the least square box in a strip is from a square. A square is 1. */
function worstShape(areas: number[], start: number, end: number, strip: number, side: number): number {
  let largest = 0;
  let smallest = Infinity;
  for (let i = start; i < end; i++) {
    largest = Math.max(largest, areas[i]!);
    smallest = Math.min(smallest, areas[i]!);
  }
  return Math.max((side * side * largest) / (strip * strip), (strip * strip) / (side * side * smallest));
}
