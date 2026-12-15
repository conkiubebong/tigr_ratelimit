// Generates golden vectors for tigr_ratelimit from the governor crate (GCRA).
// Run: cargo run --quiet   (Cargo.toml: governor = "0.10.4")
use governor::clock::{Clock, FakeRelativeClock};
use governor::{Quota, RateLimiter};
use std::num::NonZeroU32;
use std::time::Duration;

const P: u64 = 1_000_000_007;

struct Lcg(u64);
impl Lcg {
    fn next(&mut self) -> u64 {
        self.0 = (self.0 * 1103515245 + 12345) % 2147483648;
        self.0 >> 8
    }
    fn wide(&mut self, m: u64) -> u64 {
        let a = self.next();
        let b = self.next();
        ((a << 23) | b) % m
    }
}

// Schedule: gap and request weight (the Tigr tests rebuild the same schedule).
fn step(r: &mut Lcg, maxgap: u64, maxn: u64) -> (u64, u32) {
    let a = r.next();
    let gap = if a % 5 == 0 { 0 } else if a % 97 == 0 { r.wide(maxgap * 40) } else { r.wide(maxgap) };
    let n = if maxn <= 1 || r.next() % 4 != 0 { 1 } else { 1 + (r.next() % (maxn + 2)) as u32 };
    (gap, n)
}

fn fold(h: u64, v: i64) -> u64 { (h * 31 + ((v + 1) as u64 % P)) % P }

fn main() {
    // (period_ns, burst, steps, seed, maxgap, maxn, keys)
    let cases: Vec<(u64, u32, u32, u64, u64, u64, u64)> = vec![
        (1_000_000_000, 1, 2000, 1, 1_500_000_000, 1, 0),
        (100_000_000, 5, 5000, 2, 150_000_000, 1, 0),
        (3_333_333, 20, 20000, 3, 6_000_000, 3, 0),
        (1_000, 1000, 50000, 4, 2_000, 8, 0),
        (7_000_000_000, 3, 3000, 5, 9_000_000_000, 4, 0),
        (1, 1, 3000, 6, 3, 2, 0),
        (250_000_000, 4, 20000, 7, 400_000_000, 3, 8),
        (10_000_000, 10, 30000, 8, 12_000_000, 6, 50),
    ];
    for (period, burst, steps, seed, maxgap, maxn, keys) in cases {
        let q = Quota::with_period(Duration::from_nanos(period)).unwrap().allow_burst(NonZeroU32::new(burst).unwrap());
        let clock = FakeRelativeClock::default();
        let mut r = Lcg(seed);
        let mut h = 0u64;
        let mut allowed = 0u64;
        let direct = RateLimiter::direct_with_clock(q, clock.clone());
        let keyed = RateLimiter::hashmap_with_clock(q, clock.clone());
        for _ in 0..steps {
            let (gap, n) = step(&mut r, maxgap, maxn);
            let key = if keys > 0 { r.next() % keys } else { 0 };
            clock.advance(Duration::from_nanos(gap));
            let nn = NonZeroU32::new(n).unwrap();
            let res = if keys > 0 { keyed.check_key_n(&key, nn) } else { direct.check_n(nn) };
            let v: i64 = match res {
                Err(_) => -1,
                Ok(Ok(())) => { allowed += 1; 0 }
                Ok(Err(nu)) => nu.wait_time_from(clock.now()).as_nanos() as i64,
            };
            h = fold(h, v);
        }
        println!("    [{}, {}, {}, {}, {}, {}, {}, {}, {}],", period, burst, steps, seed, maxgap, maxn, keys, h, allowed);
    }
}

