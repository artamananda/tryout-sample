// Characters that are easy to read out loud: no 0/O, 1/l/I.
const LOWER = "abcdefghijkmnpqrstuvwxyz";
const UPPER = "ABCDEFGHJKLMNPQRSTUVWXYZ";
const DIGITS = "23456789";
const ALL = LOWER + UPPER + DIGITS;

function randomIndex(max: number) {
  // Rejection sampling keeps every character equally likely.
  const limit = Math.floor(256 / max) * max;
  const byte = new Uint8Array(1);
  do crypto.getRandomValues(byte);
  while (byte[0] >= limit);
  return byte[0] % max;
}

/**
 * A strong password that is easy to dictate: 12 random characters in groups
 * of four, e.g. "kR7m-Pq4x-Zt9w" (always with a lower case letter, an upper
 * case letter and a digit).
 */
export function generatePassword(): string {
  const chars: string[] = [];
  do {
    chars.length = 0;
    for (let i = 0; i < 12; i++) chars.push(ALL[randomIndex(ALL.length)]);
  } while (
    !chars.some((c) => LOWER.includes(c)) ||
    !chars.some((c) => UPPER.includes(c)) ||
    !chars.some((c) => DIGITS.includes(c))
  );
  return [chars.slice(0, 4), chars.slice(4, 8), chars.slice(8)].map((group) => group.join("")).join("-");
}
