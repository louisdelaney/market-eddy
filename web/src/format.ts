const wholeDollars = new Intl.NumberFormat("en-US", { style: "currency", currency: "USD", maximumFractionDigits: 0 });
const shortDollars = new Intl.NumberFormat("en-US", {
  style: "currency", currency: "USD", notation: "compact", maximumFractionDigits: 1,
});
const points = new Intl.NumberFormat("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const percent = new Intl.NumberFormat("en-US", { style: "percent", minimumFractionDigits: 2, maximumFractionDigits: 2 });
const whole = new Intl.NumberFormat("en-US", { maximumFractionDigits: 0 });
const longDate = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });
const month = new Intl.DateTimeFormat("en-GB", { month: "short", timeZone: "UTC" });

// A true minus sign is as wide as a plus, so numbers line up.
const withMinus = (text: string) => text.replace("-", "−");

export const formatDollars = (value: number) => withMinus(wholeDollars.format(Math.round(value) || 0));
export const formatShortDollars = (value: number) => withMinus(shortDollars.format(value));
export const formatChange = (value: number) => (Math.round(value) > 0 ? "+" : "") + formatDollars(value);
export const formatPoints = (value: number) => withMinus(points.format(value));
export const formatWhole = (value: number) => withMinus(whole.format(value));
/** A change such as 0.0123, as +1.23%. Some days have none. */
export function formatPercent(value: number | null): string {
  if (value === null) return "\u2013";
  const text = percent.format(value);
  return (value > 0 && /[1-9]/.test(text) ? "+" : "") + withMinus(text);
}
export const formatDate = (date: string) => longDate.format(new Date(date));
export const formatMonth = (date: string) => month.format(new Date(date));
