import { CircuitState, type IBreaker } from 'cockatiel';

interface Options {
  /** Share of failed calls, from 0 to 1, that opens the circuit. */
  rate: number;
  minCalls: number;
  windowMs: number;
}

interface Bucket {
  startedAt: number;
  calls: number;
  failures: number;
}

const BUCKETS = 10;

/** Opens on the failure rate of a sliding time window, like the Go client's breaker. */
export class RateBreaker implements IBreaker {
  state: unknown = undefined;
  private buckets: Bucket[] = [];
  private readonly options: Options;

  constructor(options: Options) {
    this.options = options;
  }

  success(state: CircuitState) {
    if (state === CircuitState.HalfOpen) this.buckets = [];
    this.record(0);
  }

  failure(state: CircuitState) {
    this.record(1);
    if (state === CircuitState.HalfOpen) return true;
    const calls = this.buckets.reduce((sum, b) => sum + b.calls, 0);
    const failures = this.buckets.reduce((sum, b) => sum + b.failures, 0);
    return calls >= this.options.minCalls && failures / calls >= this.options.rate;
  }

  private record(failures: number) {
    const now = Date.now();
    this.buckets = this.buckets.filter((b) => now - b.startedAt < this.options.windowMs);
    let current = this.buckets.at(-1);
    if (!current || now - current.startedAt >= this.options.windowMs / BUCKETS) {
      current = { startedAt: now, calls: 0, failures: 0 };
      this.buckets.push(current);
    }
    current.calls += 1;
    current.failures += failures;
  }
}
