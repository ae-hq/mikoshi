// A word, and its first letter with its accents. "O'Brien" is one word, and the mark
// that starts "ʻAulani" is not a letter to show.
const WORD = /((?!\p{Lm})[\p{L}\p{N}]\p{M}*)[\p{L}\p{N}\p{M}'‘’]*/gu;

/** The first letters of the first and last words: "Ada King Lovelace" gives "AL". */
export function initials(name: string): string {
  const letters = Array.from(name.normalize("NFC").matchAll(WORD), ([, letter = ""]) => letter);
  return [letters[0], letters.length > 1 && letters.at(-1)].filter(Boolean).join("").toUpperCase();
}
