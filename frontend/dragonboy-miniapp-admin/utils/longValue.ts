export interface LongValue {
  low: number;
  high: number;
  unsigned: boolean;
}

const TWO_PWR_32 = 4294967296;

// grpc-js serializes proto int64/uint64 fields as { low, high, unsigned }
// (the Long.js wire shape) instead of a plain number. Mirrors Long#toNumber().
export function longToNumber(value: number | LongValue | null | undefined): number {
  if (value == null) return 0;
  if (typeof value === 'number') return value;
  const { low, high, unsigned } = value;
  return unsigned ? (high >>> 0) * TWO_PWR_32 + (low >>> 0) : high * TWO_PWR_32 + (low >>> 0);
}
