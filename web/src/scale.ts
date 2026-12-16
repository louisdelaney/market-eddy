/** Round values that cover a range, for the marks on an axis. */
export function axisTicks(low: number, high: number, about: number): number[] {
  if (low === high) return [low];
  const rough = (high - low) / about;
  const power = 10 ** Math.floor(Math.log10(rough));
  const step = [1, 2, 2.5, 5, 10].map(n => n * power).find(size => size >= rough) ?? 10 * power;
  const ticks: number[] = [];
  for (let i = Math.floor(low / step); i <= Math.ceil(high / step); i++) ticks.push(i * step);
  return ticks;
}

/** A function that maps one range onto another in a straight line. */
export function linear(from: [number, number], to: [number, number]): (value: number) => number {
  const span = from[1] - from[0];
  return value => (span === 0 ? (to[0] + to[1]) / 2 : to[0] + ((value - from[0]) / span) * (to[1] - to[0]));
}

/** The positions where each new month starts, given dates in order. */
export function monthStarts(dates: string[]): number[] {
  return dates.flatMap((date, i) => (i > 0 && date.slice(0, 7) !== dates[i - 1]?.slice(0, 7) ? [i] : []));
}
