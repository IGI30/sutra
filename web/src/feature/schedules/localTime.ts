/** ISO time -> value for <input type="datetime-local"> (local time). */
export function toLocalInput(iso?: string): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}
export function fromLocalInput(v: string, original?: string): string | undefined {
  if (!v) return undefined;
  if (original) {
    // A repeated wall time has no UTC offset, and browsers may omit zero seconds.
    const displayed = toLocalInput(original);
    if (v === displayed || `${v}:00` === displayed) return original;
  }
  const d = new Date(v);
  return Number.isNaN(d.getTime()) ? undefined : d.toISOString();
}
